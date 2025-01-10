package main

import (
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"errors"
	"fmt"
	"sync"
)

func main() {
	// This is a comment
	fmt.Println("HiDns server!")

	defer logger.Sync()
	
	logger.Debug("zap_logger_demo6 constructed a logger")
	logger.Info("zap_logger_demo6 hi boys!")
	logger.Warn("zap_logger_demo6 constructed a logger")
	logger.ErrorMsg("zap_logger_demo6 constructed a logger")
	logger.Error("zap_logger_demo6 err:", errors.New("something wrong"))

	wg := sync.WaitGroup{}
	wg.Add(1)

	dnsServer := &services.DnsServer{BindAddr: ":53"}
	dnsServer.StartServer()

	wg.Wait()
}
