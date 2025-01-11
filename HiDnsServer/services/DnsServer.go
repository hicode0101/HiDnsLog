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
	DnsClient *dns.Client
}

func (_self *DnsServer) StartServer() {

	//
	_self.DnsForwardReady()

	//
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

	logger.Debug("TCP Server on port [", _self.BindAddr, "]")

	packConn, err = net.ListenPacket("udp", _self.BindAddr)
	if err != nil {
		fmt.Errorf("ListenPacket: %v", err)
		return
	}

	logger.Debug("UDP Server on port [", _self.BindAddr, "]")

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

	if rMsg == nil || len(rMsg.Question) == 0 {
		aMsg := new(dns.Msg)
		aMsg.SetRcode(rMsg, dns.RcodeFormatError)
		w.WriteMsg(aMsg)
		return
	}

	rAddr := w.RemoteAddr()

	for _, q := range rMsg.Question {
		logger.Debug("Query Entrance: ", portType, " Remote：", rAddr.String(), " Question ", q.String())
	}

	if rMsg.Question[0].Name == "www.baidu.com." {
		aMsg := new(dns.Msg)
		//执行 SetRcode，会在 SetReply 中会自动复制 Question，
		aMsg.SetRcode(rMsg, dns.RcodeSuccess)
		aMsg.Authoritative = true
		aMsg.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: rMsg.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 0}, A: net.ParseIP("222.1.1.2")}}
		w.WriteMsg(aMsg)
		logger.Debug("Answered!")
		return
	} else {

		aMsg, err := _self.DnsForwardQuery(rMsg)
		if err != nil {
			//logger.Error("DnsForwardQuery error", err)
			errMsg := new(dns.Msg)
			//执行 SetRcode，会在 SetReply 中会自动复制 Question，
			errMsg.SetRcode(rMsg, dns.RcodeNameError)
			//errMsg.SetRcode(rMsg, dns.RcodeRefused)
			w.WriteMsg(errMsg)
			logger.Debug("Other answered!")
			return
		} else {
			w.WriteMsg(aMsg)
			logger.Debug("Forward answered!")
		}

	}

}

func (_self *DnsServer) DnsForwardReady() {
	_self.DnsClient = new(dns.Client)
}

func (_self *DnsServer) DnsForwardQuery(rMsg *dns.Msg) (*dns.Msg, error) {

	aMsg, rTT, err := _self.DnsClient.Exchange(rMsg, net.JoinHostPort("8.8.8.8", "53"))
	if err != nil {
		logger.Error("DnsForwardQuery error", err)
		return nil, err
	}

	logger.Debug("Forward Query Rcode: ", aMsg.Rcode, " rTT: ", rTT)

	//
	for _, answer := range aMsg.Answer {
		logger.Debug("Forward Answer: ", answer.String())
	}

	return aMsg, nil
}
