package main

import (
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"fmt"
	"sync"
)

func main() {

	fmt.Println("-----------------------")
	fmt.Println(logger.BrightGreen.Format("HiDnsLog	v1.0.5"))
	fmt.Println(logger.BrightBlack.Format("[By HiCode0101]"))
	fmt.Println("-----------------------")

	defer logger.Sync()

	logger.Debug("HiDnsLog starting ...")

	wg := sync.WaitGroup{}
	wg.Add(1)

	dnsServer := &services.DnsServer{BindAddr: ":53"}
	dnsServer.StartServer()

	logger.Debug("HiDnsLog started!")

	wg.Wait()
}
