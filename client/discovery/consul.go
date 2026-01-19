package discovery

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/hashicorp/consul/api"
)

type ServiceInstance struct {
	Addr string
	Port int
}

type ConsulDiscovery struct {
	client      *api.Client
	serviceName string

	mu        sync.RWMutex
	instances []ServiceInstance
}

func NewConsulDiscovery(consulAddr, serviceName string) (*ConsulDiscovery, error) {
	cfg := api.DefaultConfig()
	cfg.Address = consulAddr

	client, err := api.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	return &ConsulDiscovery{
		client:      client,
		serviceName: serviceName,
	}, nil
}

// 对外只暴露这个
func (d *ConsulDiscovery) GetInstances() []ServiceInstance {
	d.mu.RLock()
	defer d.mu.RUnlock()

	cp := make([]ServiceInstance, len(d.instances))
	copy(cp, d.instances)
	return cp
}

// 核心：阻塞 Watch
func (d *ConsulDiscovery) Watch() {
	var lastIndex uint64

	for {
		entries, meta, err := d.client.Health().Service(
			d.serviceName,
			"",
			true,
			&api.QueryOptions{
				WaitIndex: lastIndex,
				WaitTime:  10 * time.Second,
			},
		)

		if err != nil {
			log.Println("consul watch error:", err)
			time.Sleep(time.Second)
			continue
		}

		if meta.LastIndex == lastIndex {
			continue
		}
		lastIndex = meta.LastIndex

		// 🔥 关键：去重
		uniq := make(map[string]ServiceInstance)

		for _, e := range entries {
			key := fmt.Sprintf("%s:%d",
				e.Service.Address,
				e.Service.Port,
			)
			uniq[key] = ServiceInstance{
				Addr: e.Service.Address,
				Port: e.Service.Port,
			}
		}

		var instances []ServiceInstance
		for _, v := range uniq {
			instances = append(instances, v)
		}

		d.mu.Lock()
		d.instances = instances
		d.mu.Unlock()

		log.Printf("service updated: %+v\n", instances)
	}
}
