package main

import (
	"HiDnsServer/services"
	"fmt"
	"sync"
)

func main() {
	// This is a comment
	fmt.Println("HiDns server!")

	wg := sync.WaitGroup{}
	wg.Add(1)

	dnsServer := &services.DnsServer{BindAddr: ":53"}
	dnsServer.StartServer()

	wg.Wait()
}
