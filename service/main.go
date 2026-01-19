package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/google/uuid"
	"github.com/hashicorp/consul/api"
)

func main() {
	serviceName := os.Getenv("SERVICE_NAME")
	servicePort := os.Getenv("SERVICE_PORT")
	consulAddr := os.Getenv("CONSUL_ADDR")

	if serviceName == "" {
		serviceName = "user-service"
	}
	if servicePort == "" {
		servicePort = "8080"
	}
	if consulAddr == "" {
		consulAddr = "127.0.0.1:8500"
	}

	port := mustAtoi(servicePort)
	serviceID := serviceName + "-" + uuid.NewString()

	ip := localIP()

	// HTTP server
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})

	go func() {
		log.Printf("service %s listen on %s:%d\n", serviceID, ip, port)
		log.Fatal(http.ListenAndServe(":"+servicePort, nil))
	}()

	// Consul
	cfg := api.DefaultConfig()
	cfg.Address = consulAddr

	client, err := api.NewClient(cfg)
	if err != nil {
		log.Fatal(err)
	}

	reg := &api.AgentServiceRegistration{
		ID:      serviceID,
		Name:    serviceName,
		Address: ip,
		Port:    port,
		Check: &api.AgentServiceCheck{
			HTTP:                           fmt.Sprintf("http://%s:%d/health", ip, port),
			Interval:                       "5s",
			Timeout:                        "2s",
			DeregisterCriticalServiceAfter: "10s",
		},
	}

	if err := client.Agent().ServiceRegister(reg); err != nil {
		log.Fatal(err)
	}

	log.Println("registered to consul:", serviceID)

	select {} // block
}

func mustAtoi(s string) int {
	var n int
	fmt.Sscanf(s, "%d", &n)
	return n
}

func localIP() string {
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok &&
			!ipnet.IP.IsLoopback() &&
			ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}
	return "127.0.0.1"
}
