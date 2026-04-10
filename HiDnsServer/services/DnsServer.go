package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/miekg/dns"
)

type DnsServer struct {
	UdpServer        *dns.Server
	TcpServer        *dns.Server
	WGroup           *sync.WaitGroup
	BindAddr         string
	DnsClient        *dns.Client
	FServerIdx       int
	MemDomainDns     map[string]*models.DomainDnsCache
	MemWildDomainDns map[string]*models.DomainDnsCache
}

func (_self *DnsServer) CheckDomainDnsNameEnd(subDomainName string) string {

	return utils.Sys.If(utils.String.EndsWith(subDomainName, "."), subDomainName, subDomainName+".").(string)
}

func (_self *DnsServer) CheckDomainDnsNameBegin(subDomainName string) string {

	return utils.Sys.If(utils.String.StartsWith(subDomainName, "."), subDomainName, "."+subDomainName).(string)
}

func (_self *DnsServer) GetDomainDnsKeyName(subDomainName string) string {
	subDomainName = _self.CheckDomainDnsNameEnd(subDomainName)
	//return fmt.Sprint(subDomainName, "-", dnsType)
	return subDomainName
}

func (_self *DnsServer) GetWildDomainDnsKeyName(subDomainName string) string {
	subDomainName = _self.CheckDomainDnsNameBegin(subDomainName)
	subDomainName = _self.CheckDomainDnsNameEnd(subDomainName)
	return subDomainName
}

func (_self *DnsServer) LoadDomainDnsToMem() {
	_self.MemDomainDns = make(map[string]*models.DomainDnsCache)
	_self.MemWildDomainDns = make(map[string]*models.DomainDnsCache)

	doMainDnsList := DbDnsServicesS.ListAllDomainDns()
	for _, domainDns := range doMainDnsList {
		domainDnsCache := new(models.DomainDnsCache)
		domainDnsCache.FromDomainDns(domainDns)
		//_self.MemDomainDns[_self.GetDomainDnsKeyName(domainDns.SubDomainName, domainDns.DnsType)] = domainDnsCache
		_self.MemDomainDns[_self.GetDomainDnsKeyName(domainDns.SubDomainName)] = domainDnsCache

		_self.MemWildDomainDns[_self.GetWildDomainDnsKeyName(domainDns.SubDomainName)] = domainDnsCache
	}

	//fmt.Println(_self.MemDomainDns)
}

func (_self *DnsServer) GetDomainDnsFromMem(subDomainName string) (*models.DomainDnsCache, error) {
	if v, ok := _self.MemDomainDns[_self.GetDomainDnsKeyName(subDomainName)]; ok {
		return v, nil
	} else if v2, ok2 := _self.GetWildDomainDnsFromMem(subDomainName); ok2 {
		return v2, nil
	} else {
		return nil, errors.New("not find subDomain")
	}
}

func (_self *DnsServer) GetWildDomainDnsFromMem(subDomainName string) (*models.DomainDnsCache, bool) {
	//支持二级 泛域名
	for k, v := range _self.MemWildDomainDns {
		if utils.String.EndsWith(subDomainName, k) {
			return v, true
		}
	}

	return nil, false
}

func (_self *DnsServer) StartServer() {

	_self.FServerIdx = 0
	//
	_self.DnsForwardReady()

	//
	_self.LoadDomainDnsToMem()

	//
	_self.WGroup = new(sync.WaitGroup)

	var (
		listener net.Listener
		packConn net.PacketConn
		err      error
	)

	listener, err = net.Listen("tcp", _self.BindAddr)
	if err != nil {
		logger.DnsErrorMsg("Listen: ", err.Error())
		return
	}

	logger.DnsInfo("TCP Server on port [", _self.BindAddr, "]")

	packConn, err = net.ListenPacket("udp", _self.BindAddr)
	if err != nil {
		logger.DnsErrorMsg("ListenPacket: ", err.Error())
		return
	}

	logger.DnsInfo("UDP Server on port [", _self.BindAddr, "]")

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
			_self.ProcessDnsMsg(ctx, w, r)
		})}

	return _self.TcpServer.ActivateAndServe()
}

func (_self *DnsServer) startUdpServer(packConn net.PacketConn) error {
	_self.UdpServer = &dns.Server{PacketConn: packConn, Net: "udp", Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		ctx := context.WithValue(context.Background(), LoopKey{}, 0)
		_self.ProcessDnsMsg(ctx, w, r)
	}), TsigSecret: make(map[string]string)}

	return _self.UdpServer.ActivateAndServe()
}

func (_self *DnsServer) GetIPAndPort(addr net.Addr) (string, int, error) {
	switch v := addr.(type) {
	case *net.IPAddr:
		return v.IP.String(), 0, nil
	case *net.TCPAddr:
		return v.IP.String(), v.Port, nil
	case *net.UDPAddr:
		return v.IP.String(), v.Port, nil
	case *net.UnixAddr:
		// UnixAddr没有IP，直接返回错误
		return "", 0, errors.New("UnixAddr does not contain IP address")
	default:
		return addr.String(), 0, nil
	}
}

func (_self *DnsServer) ProcessDnsMsg(ctx context.Context, w dns.ResponseWriter, rMsg *dns.Msg) {

	if rMsg == nil || len(rMsg.Question) == 0 {
		aMsg := new(dns.Msg)
		aMsg.SetRcode(rMsg, dns.RcodeFormatError)
		w.WriteMsg(aMsg)
		return
	}

	rAddr := w.RemoteAddr()

	for _, q := range rMsg.Question {
		if ConfigS.ConsoleDebugLog {
			logger.DnsDebug("Query Entrance: ", rAddr.Network(), " Remote：", rAddr.String(), " TQ：", len(rMsg.Question), " Question ", q.String())
		}

		if q.Qtype == dns.TypeNS {
			//如果是NS 查询，直接返回本服务器
			_self.NsQuery(w, rMsg)
			return
		}
	}

	rQuery := _self.CheckDomainQueryInDbMem(w, rMsg)
	if !rQuery {

		//需要处理配置好域名的范域名问题

		if !ConfigS.NeedDnsForward {
			//如果是本机发起的DNS请求，则正常解析
			ipAddr, _, errAddr := _self.GetIPAndPort(rAddr)
			if errAddr != nil {
				logger.DnsError("GetIPAndPort error", errAddr)
			}

			if ipAddr != "127.0.0.1" {
				//如果域名转发开关为关闭状态，且不是本地IP，则直接跳过
				_self.NotFindDomain(w, rMsg)
				return
			}

		}

		if len(ConfigS.DnsForwardTo) == 0 {
			//如果没有设置上游DNS Server，则直接跳过
			_self.NotFindDomain(w, rMsg)
			return
		}

		rQueryCache := _self.CheckDnsForwardInCache(w, rMsg)
		if rQueryCache {
			return
		}

		aMsg, err := _self.DnsForwardQuery(rMsg)
		if err != nil {
			//logger.DnsError("DnsForwardQuery error", err)
			_self.NotFindDomain(w, rMsg)
			return
		} else {
			w.WriteMsg(aMsg)
			logger.DnsDebug("Forward answered!")
		}

	}

}

func (_self *DnsServer) CheckDomainQueryInDbMem(w dns.ResponseWriter, rMsg *dns.Msg) bool {

	if len(rMsg.Question) == 0 {
		return false
	}

	for _, q := range rMsg.Question {
		//已经增加 范域名 查询逻辑
		//GetDomainDnsFromMem -> GetWildDomainDnsFromMem
		domainDns, err := _self.GetDomainDnsFromMem(q.Name)

		if err != nil {
			//本地配置中没有找到解析配置
			return false
		} else {
			//_targetAddr := domainDns.TargetAddr
			_targetAddr := domainDns.PopTarget()
			//在本地数据库中找到解析配置
			subDomainName := _self.CheckDomainDnsNameEnd(domainDns.SubDomainName)
			//优先记录到日志中
			rAddr := w.RemoteAddr()
			ipAddr, _, errAddr := _self.GetIPAndPort(rAddr)
			if errAddr != nil {
				logger.DnsError("GetIPAndPort error", errAddr)
				ipAddr = rAddr.String()
			}
			if domainDns.NeedLog {
				DbDnsServicesS.SaveDnsLog(q.Name, domainDns.DnsType, ipAddr, _targetAddr)
			}

			_answeredDomain := subDomainName
			//兼容任意二级域名的泛域名，都按该二级域名的解析返回
			_answeredDomain = q.Name

			//
			aMsg := new(dns.Msg)
			//执行 SetRcode，会在 SetReply 中会自动复制 Question，
			aMsg.SetRcode(rMsg, dns.RcodeSuccess)
			aMsg.Compress = false
			aMsg.Authoritative = true
			//rQtype := q.Qtype
			rQtype := domainDns.DnsType
			if rQtype == dns.TypeA {
				aMsg.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: _answeredDomain, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: domainDns.TTL}, A: net.ParseIP(_targetAddr)}}
			} else if rQtype == dns.TypeAAAA {
				aMsg.Answer = []dns.RR{&dns.AAAA{Hdr: dns.RR_Header{Name: _answeredDomain, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: domainDns.TTL}, AAAA: net.ParseIP(_targetAddr)}}
			} else if rQtype == dns.TypeCNAME {
				//aMsg.Question = []dns.Question{{Name: _answeredDomain, Qtype: dns.TypeCNAME, Qclass: dns.ClassINET}}
				aMsg.Answer = []dns.RR{&dns.CNAME{Hdr: dns.RR_Header{Name: _answeredDomain, Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: domainDns.TTL}, Target: _self.CheckDomainDnsNameEnd(_targetAddr)}}
			} else if rQtype == dns.TypeMX {
				aMsg.Answer = []dns.RR{&dns.MX{Hdr: dns.RR_Header{Name: _answeredDomain, Rrtype: dns.TypeMX, Class: dns.ClassINET, Ttl: domainDns.TTL}, Preference: 10, Mx: _self.CheckDomainDnsNameEnd(_targetAddr)}}
			} else if rQtype == dns.TypeTXT {
				aMsg.Answer = []dns.RR{&dns.TXT{Hdr: dns.RR_Header{Name: _answeredDomain, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: domainDns.TTL}, Txt: []string{_targetAddr}}}
			} else if rQtype == dns.TypeNS {
				aMsg.Answer = []dns.RR{&dns.NS{Hdr: dns.RR_Header{Name: _answeredDomain, Rrtype: dns.TypeNS, Class: dns.ClassINET, Ttl: domainDns.TTL}, Ns: _self.CheckDomainDnsNameEnd(_targetAddr)}}
			} else {
				aMsg.SetRcode(rMsg, dns.RcodeNotImplemented)
			}

			w.WriteMsg(aMsg)
			logger.DnsInfo(" From：", ipAddr, " Query：", _answeredDomain, " TTL：", domainDns.TTL, " DnsType：", dns.Type(domainDns.DnsType).String(), " Target：", _targetAddr)
		}
	}

	//返回 true，表示已经处理了域名查询
	return true
}

func (_self *DnsServer) NotFindDomain(w dns.ResponseWriter, rMsg *dns.Msg) {
	//Non-Existent Domain
	errMsg := new(dns.Msg)
	//执行 SetRcode，会在 SetReply 中会自动复制 Question，
	errMsg.SetRcode(rMsg, dns.RcodeNameError)
	//errMsg.SetRcode(rMsg, dns.RcodeRefused)
	w.WriteMsg(errMsg)
	if ConfigS.ConsoleDebugLog {
		logger.DnsDebug("NotFindDomain answered!")
	}
}

func (_self *DnsServer) NsQuery(w dns.ResponseWriter, rMsg *dns.Msg) {
	//
	aMsg := new(dns.Msg)
	aMsg.SetRcode(rMsg, dns.RcodeSuccess)
	aMsg.Compress = false
	aMsg.Authoritative = true
	if len(ConfigS.MyNS) > 0 {
		aMsg.Answer = []dns.RR{}
		for _, ns := range ConfigS.MyNS {
			aMsg.Answer = append(aMsg.Answer, &dns.NS{Hdr: dns.RR_Header{Name: rMsg.Question[0].Name, Rrtype: dns.TypeNS, Class: dns.ClassINET, Ttl: 60}, Ns: _self.CheckDomainDnsNameEnd(ns)})
		}

		w.WriteMsg(aMsg)
		logger.DnsDebug("NsQuery answered!", ConfigS.MyNS)
	} else {
		aMsg.SetRcode(rMsg, dns.RcodeNotImplemented)
		w.WriteMsg(aMsg)
		logger.DnsDebug("NsQuery answered! RcodeNotImplemented")
	}

}

func (_self *DnsServer) DnsForwardReady() {
	_self.DnsClient = new(dns.Client)
}

func (_self *DnsServer) DnsForwardQuery(rMsg *dns.Msg) (*dns.Msg, error) {

	aMsg, rTT, err := _self.DnsClient.Exchange(rMsg, net.JoinHostPort(ConfigS.DnsForwardTo[_self.FServerIdx].DnsServer, ConfigS.DnsForwardTo[_self.FServerIdx].DnsPort))
	if err != nil {
		//logger.DnsError("DnsForwardQuery error", err)
		logger.DnsWarn("DnsForwardQuery error", err.Error())
		if _self.FServerIdx >= len(ConfigS.DnsForwardTo)-1 {
			_self.FServerIdx = 0
			return nil, err
		}
		_self.FServerIdx++
		return nil, err
	}

	logger.DnsDebug("Forward Query Rcode: ", aMsg.Rcode, " rTT: ", rTT, " AC：", len(aMsg.Answer))

	//
	for _, answer := range aMsg.Answer {
		logger.DnsDebug("Forward Answer: ", answer.String())

	}

	if ConfigS.DnsForwardCache {
		MemCache.Add(_self.GetDomainDnsKeyName(aMsg.Question[0].Name), 600*time.Second, aMsg)
	}

	return aMsg, nil
}

func (_self *DnsServer) CheckDnsForwardInCache(w dns.ResponseWriter, rMsg *dns.Msg) bool {
	if !ConfigS.DnsForwardCache {
		//缓存开关未开启
		return false
	}

	if len(rMsg.Question) == 0 {
		return false
	}

	for _, q := range rMsg.Question {
		//从缓存中查找
		cacItem, err := MemCache.Value(_self.GetDomainDnsKeyName(q.Name))
		if err != nil {
			return false
		} else {
			if cacItem == nil {
				return false
			}
			aMsg := cacItem.Data().(*dns.Msg)

			w.WriteMsg(aMsg)
			logger.DnsInfo("Cache Answer Domain：", q.Name, " DnsType：", dns.Type(q.Qtype).String())
		}
	}

	//返回 true 表示已经返回了数据，不需要继续处理
	return true
}
