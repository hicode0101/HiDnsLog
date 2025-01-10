package services

import (
	"HiDnsServer/logger"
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

	_self.WGroup = new(sync.WaitGroup)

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

	logger.Debug("TCP Server on port: ", _self.BindAddr)

	packConn, err = net.ListenPacket("udp", _self.BindAddr)
	if err != nil {
		fmt.Errorf("ListenPacket: %v", err)
		return
	}

	logger.Debug("UDP Server on port: ", _self.BindAddr)

	//
	errChan := make(chan error, 1)
	stopChan := make(chan bool, 1)
	_self.WGroup.Add(2)

	go func() {
		defer func() {
			_self.WGroup.Done()
		}()
		errChan <- _self.startTcpServer(listener)
	}()

	go func() {
		defer func() {
			_self.WGroup.Done()
		}()
		errChan <- _self.startUdpServer(packConn)
	}()

	go func() {
		for {
			select {
			case errc := <-errChan:
				if errc != nil {
					fmt.Errorf("DNS server error：%v", errc)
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

func (_self *DnsServer) startTcpServer(listener net.Listener) error {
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
			_self.ProcessDnsMsg("TCP", ctx, w, r)
		})}

	return _self.TcpServer.ActivateAndServe()
}

func (_self *DnsServer) startUdpServer(packConn net.PacketConn) error {
	_self.UdpServer = &dns.Server{PacketConn: packConn, Net: "udp", Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		ctx := context.WithValue(context.Background(), LoopKey{}, 0)
		_self.ProcessDnsMsg("UDP", ctx, w, r)
	}), TsigSecret: make(map[string]string)}

	return _self.UdpServer.ActivateAndServe()
}

func (_self *DnsServer) ProcessDnsMsg(portType string, ctx context.Context, w dns.ResponseWriter, rMsg *dns.Msg) {

	fmt.Println("-------------------")
	fmt.Println(portType)
	fmt.Println(rMsg.String())
	fmt.Println(rMsg.Question[0].Name)

	if rMsg.Question[0].Name == "www.baidu.com." {
		rMsg.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: rMsg.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 0}, A: net.ParseIP("222.1.1.2")}}
		w.WriteMsg(rMsg)
		fmt.Println("Answered!")
		return
	} else {
		aMsg := new(dns.Msg)
		aMsg.SetRcode(rMsg, dns.RcodeNameError)
		//aMsg.SetRcode(rMsg, dns.RcodeRefused)
		//aMsg.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: dMsg.Question[0].Name, Rrtype: dns.TypeNone, Class: dns.ClassNONE, Ttl: 0}, A: net.ParseIP("1.1.1.1")}}
		w.WriteMsg(aMsg)
		fmt.Println("Other answered!")
	}

}
