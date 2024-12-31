package services

import (
	"context"
	"fmt"
	"github.com/miekg/dns"
	"net"
	"sync"
	"time"
)

type DnsServer struct {
	UdpServer *dns.Server
	TcpServer *dns.Server
	WGroup    *sync.WaitGroup
	BindAddr  string
}

func (_self *DnsServer) StartServer() {
	var (
		listener net.Listener
		packConn net.PacketConn
		err      error
	)

	listener, err = net.Listen("tcp", _self.BindAddr)
	if err != nil {
		fmt.Errorf("Listen: %v", err)
		return
	}

	packConn, err = net.ListenPacket("udp", _self.BindAddr)
	if err != nil {
		fmt.Errorf("ListenPacket: %v", err)
		return
	}

	//
	errChan := make(chan error, 1)
	stopChan := make(chan bool, 1)

	go func() {
		defer func() {
			_self.WGroup.Done()
		}()
		errChan <- _self.StartTcpServer(listener)
	}()

	go func() {
		defer func() {
			_self.WGroup.Done()
		}()
		errChan <- _self.StartUdpServer(packConn)
	}()

	go func() {
		for {
			select {
			case errc := <-errChan:
				if errc != nil {
					fmt.Errorf("DNS server error：", errc)
				}
			case <-stopChan:
				return
			}
		}
	}()

	go func() {
		_self.WGroup.Wait()
		stopChan <- true
	}()

}

func (_self *DnsServer) StartTcpServer(listener net.Listener) error {
	tcpMaxQueries := -1

	_self.TcpServer = &dns.Server{Listener: listener,
		Net:           "tcp",
		TsigSecret:    make(map[string]string),
		MaxTCPQueries: tcpMaxQueries,
		ReadTimeout:   3 * time.Second,
		WriteTimeout:  5 * time.Second,
		IdleTimeout: func() time.Duration {
			return 10 * time.Second
		},
		Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
			ctx := context.WithValue(context.Background(), LoopKey{}, 0)
			_self.ProcessDnsMsg(ctx, w, r)
		})}

	return _self.TcpServer.ActivateAndServe()
}

func (_self *DnsServer) StartUdpServer(packConn net.PacketConn) error {
	_self.UdpServer = &dns.Server{PacketConn: packConn, Net: "udp", Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		ctx := context.WithValue(context.Background(), LoopKey{}, 0)
		_self.ProcessDnsMsg(ctx, w, r)
	}), TsigSecret: make(map[string]string)}

	return _self.UdpServer.ActivateAndServe()
}

func (_self *DnsServer) ProcessDnsMsg(ctx context.Context, w dns.ResponseWriter, r *dns.Msg) {

}
