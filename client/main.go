package main

import (
	"fmt"
	"time"

	"user-client/discovery"
)

func main() {
	d, err := discovery.NewConsulDiscovery(
		"127.0.0.1:8500",
		"user-service",
	)
	if err != nil {
		panic(err)
	}

	// 后台 Watch
	go d.Watch()

	// 模拟业务使用
	for {
		instances := d.GetInstances()
		fmt.Println("current instances:", instances)
		time.Sleep(3 * time.Second)
	}
}
