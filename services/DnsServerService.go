package services

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	gocache "github.com/hicode0101/go-cache"
	"github.com/hicode0101/go-logger"
	"github.com/miekg/dns"
)

const (
	//转发应答缓存 TTL 上下限：取应答记录的最小 TTL，并做钳制
	dnsForwardCacheMaxTTL = 600 * time.Second
	dnsForwardCacheMinTTL = 30 * time.Second
	//UDP 未携带 EDNS0 时的默认报文上限
	dnsUdpDefaultMsgSize = 512
)

type loopKey struct{}

// DnsServerService DNS 解析服务核心（v2 重构）。
// 请求处理流水线：
//  1. 报文合法性过滤（nil / QR=1 / 非 QUERY Opcode）
//  2. NS 查询特判：精确配置的 NS 记录按配置应答；本机托管域名返回权威 NS（MyNS）
//  3. 域名配置缓存匹配（DomainCacheS）：命中则按需记录日志并构造应答（含泛域名最长后缀匹配）
//  4. 未命中：按转发开关决定 转发上游（带 TTL 应答缓存）/ NXDOMAIN / SERVFAIL
//
// v2 与旧版差异：
//   - 域名配置查询改走 DomainCacheS（增量同步，无需整体重建）
//   - 日志写入改走 DnsLogS（同步落库 + WS 实时广播）
//   - 转发应答缓存改用 go-cache（TTL 自动过期 + janitor 清理）
type DnsServerService struct {
	//UDP/TCP 两个监听服务实例，由 StartServer 创建并启动
	UdpServer *dns.Server
	TcpServer *dns.Server
	//等待 UDP/TCP 两个服务退出的计数器
	WGroup *sync.WaitGroup
	//DNS 监听地址，取自 config.json 的 DnsServerAddr，例如 ":53"
	BindAddr string
	//转发上游用的 DNS 客户端，零值即为默认 UDP 客户端、2s 超时
	DnsClient *dns.Client

	//上游服务器轮询下标，多个请求 goroutine 并发访问，须用 atomic
	FServerIdx int32
}

// StartServer 启动 DNS 服务：初始化转发客户端，
// 在同一地址上同时监听 TCP（大报文/长连接）与 UDP（常规查询）。
// 监听失败仅记录错误并返回，不阻断 Web 控制台启动（可用性优先）
func (_self *DnsServerService) StartServer() {
	atomic.StoreInt32(&_self.FServerIdx, 0)

	_self.DnsClient = new(dns.Client)

	_self.WGroup = new(sync.WaitGroup)

	var (
		listener net.Listener
		packConn net.PacketConn
		err      error
	)

	listener, err = net.Listen("tcp", _self.BindAddr)
	if err != nil {
		logger.Error("DNS TCP listen error: ", err)
		return
	}
	logger.Info("DNS TCP server on port [", _self.BindAddr, "]")

	packConn, err = net.ListenPacket("udp", _self.BindAddr)
	if err != nil {
		logger.Error("DNS UDP listen error: ", err)
		return
	}
	logger.Info("DNS UDP server on port [", _self.BindAddr, "]")

	//errChan 收集两个 Server 的运行错误；stopChan 在两者全部退出后结束收集协程
	errChan := make(chan error, 1)
	stopChan := make(chan bool, 1)
	_self.WGroup.Add(2)

	go func() {
		defer _self.WGroup.Done()
		errChan <- _self.startTcpServer(listener)
	}()

	go func() {
		defer _self.WGroup.Done()
		errChan <- _self.startUdpServer(packConn)
	}()

	go func() {
		for {
			select {
			case errc := <-errChan:
				if errc != nil {
					logger.Error("DNS server error: ", errc)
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

// startTcpServer 基于已就绪的 listener 启动 TCP 服务。
// MaxTCPQueries=-1 允许单连接承载多个查询（长连接），由 IdleTimeout 控制连接回收
func (_self *DnsServerService) startTcpServer(listener net.Listener) error {
	_self.TcpServer = &dns.Server{Listener: listener,
		Net:           "tcp",
		TsigSecret:    make(map[string]string),
		MaxTCPQueries: -1,
		ReadTimeout:   3 * time.Second,
		WriteTimeout:  5 * time.Second,
		IdleTimeout: func() time.Duration {
			return 10 * time.Second
		},
		Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
			ctx := context.WithValue(context.Background(), loopKey{}, 0)
			_self.ProcessDnsMsg(ctx, w, r)
		})}

	return _self.TcpServer.ActivateAndServe()
}

// startUdpServer 基于已就绪的 PacketConn 启动 UDP 服务，是 DNS 查询的主要入口
func (_self *DnsServerService) startUdpServer(packConn net.PacketConn) error {
	_self.UdpServer = &dns.Server{PacketConn: packConn, Net: "udp",
		TsigSecret: make(map[string]string),
		Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
			ctx := context.WithValue(context.Background(), loopKey{}, 0)
			_self.ProcessDnsMsg(ctx, w, r)
		})}

	return _self.UdpServer.ActivateAndServe()
}

// GetIPAndPort 从对端地址提取来源 IP 与端口，用于日志记录
func (_self *DnsServerService) GetIPAndPort(addr net.Addr) (string, int, error) {
	switch v := addr.(type) {
	case *net.IPAddr:
		return v.IP.String(), 0, nil
	case *net.TCPAddr:
		return v.IP.String(), v.Port, nil
	case *net.UDPAddr:
		return v.IP.String(), v.Port, nil
	case *net.UnixAddr:
		//UnixAddr 没有 IP
		return "", 0, errors.New("UnixAddr does not contain IP address")
	default:
		return addr.String(), 0, nil
	}
}

// ProcessDnsMsg 所有 DNS 请求的统一入口：
// 本地缓存命中则记录日志并应答；未命中按转发开关走 转发 / NXDOMAIN / SERVFAIL
func (_self *DnsServerService) ProcessDnsMsg(ctx context.Context, w dns.ResponseWriter, rMsg *dns.Msg) {

	//miekg 不会传入 nil，此处防御性直接返回，避免对 nil 解引用
	if rMsg == nil {
		return
	}

	//QR=1 说明这是响应报文而非查询，直接忽略（RFC 8906），防止被用于日志投毒
	if rMsg.Response {
		return
	}

	if len(rMsg.Question) == 0 {
		aMsg := new(dns.Msg)
		aMsg.SetRcode(rMsg, dns.RcodeFormatError)
		_self.writeMsgReply(w, rMsg, aMsg)
		return
	}

	//仅支持标准查询，其他 Opcode（UPDATE/STATUS 等）回 NOTIMP
	if rMsg.Opcode != dns.OpcodeQuery {
		aMsg := new(dns.Msg)
		aMsg.SetRcode(rMsg, dns.RcodeNotImplemented)
		_self.writeMsgReply(w, rMsg, aMsg)
		return
	}

	rAddr := w.RemoteAddr()
	//标准 DNS 请求 QDCOUNT=1，统一按第一个 Question 处理
	q := rMsg.Question[0]

	if ConfigS.ConsoleDebugLog {
		logger.Debug("DNS query entrance: ", rAddr.Network(), " Remote：", rAddr.String(), " Question ", q.String())
	}

	//NS 查询特判：
	//  - 查询名精确匹配到用户配置的 NS 记录：跳过特判，走下方通用流程，
	//    由 answerFromCache 返回配置的 NS 目标（用户显式配置优先于平台权威 NS）
	//  - 其余本机托管域名（含泛域名命中）返回权威 NS（MyNS），
	//    用于引导白帽子把域名 NS 指向本服务器
	//  - 未托管域名走转发/NXDOMAIN 流程，防止利用 NS 查询绕过日志探测任意域名
	if q.Qtype == dns.TypeNS {
		if rec, ok := DomainCacheS.GetExact(q.Name); !ok || rec.DnsType != dns.TypeNS {
			if _, ok := DomainCacheS.Get(q.Name); ok {
				_self.NsQuery(w, rMsg)
				return
			}
		}
	}

	if _self.answerFromCache(w, rMsg) {
		return
	}

	//未命中本地域名配置，进入转发流程
	if !_self.needForward(rAddr) {
		//转发开关关闭且来源非本机：按权威服务器语义回 NXDOMAIN
		_self.replyRcode(w, rMsg, dns.RcodeNameError)
		return
	}

	if len(ConfigS.DnsForwardTo) == 0 {
		//没有可用上游属于服务器自身故障，回 SERVFAIL，避免 NXDOMAIN 被负缓存
		_self.replyRcode(w, rMsg, dns.RcodeServerFailure)
		return
	}

	//先查转发应答缓存
	if _self.replyForwardFromCache(w, rMsg) {
		return
	}

	aMsg, err := _self.forwardQuery(rMsg)
	if err != nil {
		//转发失败回 SERVFAIL，避免 NXDOMAIN 被上游负缓存导致后续解析持续丢失
		_self.replyRcode(w, rMsg, dns.RcodeServerFailure)
		return
	}

	if ConfigS.DnsForwardCache {
		_self.cacheForwardReply(aMsg)
	}

	_self.writeMsgReply(w, rMsg, aMsg)
	logger.Debug("Forward answered: ", q.Name)
}

// needForward 判断是否走转发流程：
// 转发开启直接放行；转发关闭时仅本机（127.0.0.1/::1）发起的请求放行（本机正常解析）
func (_self *DnsServerService) needForward(rAddr net.Addr) bool {
	if ConfigS.NeedDnsForward {
		return true
	}

	ipAddr, _, err := _self.GetIPAndPort(rAddr)
	if err != nil {
		logger.Error("GetIPAndPort error: ", err)
	}

	return ipAddr == "127.0.0.1" || ipAddr == "::1"
}

// answerFromCache 在域名配置缓存中匹配并完成本地应答。
// 返回 true 表示已命中并写出应答；false 表示未命中，由调用方继续转发流程
func (_self *DnsServerService) answerFromCache(w dns.ResponseWriter, rMsg *dns.Msg) bool {
	if len(rMsg.Question) == 0 {
		return false
	}

	q := rMsg.Question[0]

	//Get 内含泛域名最长后缀匹配
	domainDns, ok := DomainCacheS.Get(q.Name)
	if !ok {
		return false
	}

	//先判定本次查询能否命中应答记录，再决定是否消耗轮询下标：
	//递归解析器对同一域名通常成对发起 A 与 AAAA 查询，若 NODATA 查询也推进
	//轮询，多目标应答会整体错位，破坏 DNS 重绑定所需的"第 n 次应答返回第 n 条
	//目标"的严格交替；同时避免 NODATA 日志记下从未真正返回的目标造成误导
	answerQtype := uint16(0)
	if q.Qtype == domainDns.DnsType {
		//查询类型与配置类型一致：按查询类型应答（RFC 6604）
		answerQtype = q.Qtype
	} else if domainDns.DnsType == dns.TypeCNAME && q.Qtype != dns.TypeCNAME {
		//配置类型为 CNAME 而查询类型不一致时：存在 CNAME 的节点应答任意类型查询
		//（RFC 1034 §3.6.2），由递归解析器自行追踪目标；v2 同样补上 CNAME 应答
		answerQtype = dns.TypeCNAME
	}
	//answerQtype 为 0 表示类型不匹配：按 NODATA 应答且不消耗轮询下标

	targetAddr := ""
	if answerQtype != 0 {
		//仅真正产生应答的查询才轮询取址，保证多目标按应答次序严格轮替
		targetAddr = domainDns.PopTarget()
	}

	//记录查询方真实 IP
	rAddr := w.RemoteAddr()
	ipAddr, _, errAddr := _self.GetIPAndPort(rAddr)
	if errAddr != nil {
		logger.Error("GetIPAndPort error: ", errAddr)
		ipAddr = rAddr.String()
	}

	if domainDns.NeedLog {
		//日志记录查询方的真实 Qtype，而不是记录配置的类型；
		//DnsLogS.Save 内部会同步落库并广播 WS
		DnsLogS.Save(q.Name, q.Qtype, ipAddr, targetAddr)
	}

	aMsg := new(dns.Msg)
	//SetRcode 会在 SetReply 中自动复制 Question
	aMsg.SetRcode(rMsg, dns.RcodeSuccess)
	aMsg.Compress = false
	aMsg.Authoritative = true

	if answerQtype != 0 {
		aMsg.Answer = buildAnswerRR(q.Name, answerQtype, targetAddr, domainDns.TTL)
	}
	//answerQtype 为 0 时 Answer 保持 nil：发出去的报文即 NOERROR + 0 条应答
	//（ANCOUNT=0），这正是 NODATA（RFC 2308 §2.2）
	_self.writeMsgReply(w, rMsg, aMsg)

	logger.Info(" From：", ipAddr, " Query：", q.Name, " TTL：", domainDns.TTL,
		" DnsType：", dns.Type(q.Qtype).String(), " Target：", targetAddr)
	return true
}

// buildAnswerRR 按查询类型构造应答记录；
// 目标为空、IP 地址族与查询类型不匹配等情况返回 nil（等效 NODATA），保证应答始终可打包
func buildAnswerRR(name string, qtype uint16, target string, ttl uint32) []dns.RR {
	if len(target) == 0 {
		return nil
	}

	hdr := dns.RR_Header{Name: name, Rrtype: qtype, Class: dns.ClassINET, Ttl: ttl}
	switch qtype {
	case dns.TypeA:
		ip := net.ParseIP(target)
		if ip == nil || ip.To4() == nil {
			return nil
		}
		return []dns.RR{&dns.A{Hdr: hdr, A: ip}}
	case dns.TypeAAAA:
		ip := net.ParseIP(target)
		if ip == nil || ip.To4() != nil {
			return nil
		}
		return []dns.RR{&dns.AAAA{Hdr: hdr, AAAA: ip}}
	case dns.TypeCNAME:
		return []dns.RR{&dns.CNAME{Hdr: hdr, Target: NormalizeDnsDomainName(target)}}
	case dns.TypeMX:
		return []dns.RR{&dns.MX{Hdr: hdr, Preference: 10, Mx: NormalizeDnsDomainName(target)}}
	case dns.TypeTXT:
		//单段 TXT 字符串最长 255 字节，超长会导致报文打包失败、客户端无应答
		if len(target) > 255 {
			target = target[:255]
		}
		return []dns.RR{&dns.TXT{Hdr: hdr, Txt: []string{target}}}
	case dns.TypeNS:
		return []dns.RR{&dns.NS{Hdr: hdr, Ns: NormalizeDnsDomainName(target)}}
	default:
		return nil
	}
}

// replyRcode 以指定 Rcode 应答（NXDOMAIN / SERVFAIL 等确定性错误）
func (_self *DnsServerService) replyRcode(w dns.ResponseWriter, rMsg *dns.Msg, rcode int) {
	errMsg := new(dns.Msg)
	//SetRcode 会自动复制 Question
	errMsg.SetRcode(rMsg, rcode)
	_self.writeMsgReply(w, rMsg, errMsg)
	if ConfigS.ConsoleDebugLog {
		logger.Debug("Reply rcode ", dns.RcodeToString[rcode], " for ", rMsg.Question[0].Name)
	}
}

// NsQuery 以 config.json 的 MyNS 作为权威 NS 应答（TTL 固定 60s）。
// 调用前 ProcessDnsMsg 已确认查询域名属于本机托管；
// 该应答用于引导白帽子把域名 NS 指向本服务器，使子域名解析流量进入平台
func (_self *DnsServerService) NsQuery(w dns.ResponseWriter, rMsg *dns.Msg) {
	aMsg := new(dns.Msg)
	aMsg.SetRcode(rMsg, dns.RcodeSuccess)
	aMsg.Compress = false
	aMsg.Authoritative = true
	if len(ConfigS.MyNS) > 0 {
		aMsg.Answer = []dns.RR{}
		for _, ns := range ConfigS.MyNS {
			aMsg.Answer = append(aMsg.Answer, &dns.NS{
				Hdr: dns.RR_Header{Name: rMsg.Question[0].Name, Rrtype: dns.TypeNS, Class: dns.ClassINET, Ttl: 60},
				Ns:  NormalizeDnsDomainName(ns)})
		}
	} else {
		aMsg.SetRcode(rMsg, dns.RcodeNotImplemented)
	}

	_self.writeMsgReply(w, rMsg, aMsg)
	logger.Debug("NsQuery answered, MyNS：", ConfigS.MyNS)
}

// forwardQuery 转发上游查询：从当前可用上游开始，同一请求内依次尝试所有上游
func (_self *DnsServerService) forwardQuery(rMsg *dns.Msg) (*dns.Msg, error) {
	if _self.DnsClient == nil {
		//惰性初始化，兜底 StartServer 未被调用时的空指针
		_self.DnsClient = new(dns.Client)
	}

	upstreams := ConfigS.DnsForwardTo
	if len(upstreams) == 0 {
		return nil, errors.New("no upstream dns server configured")
	}

	startIdx := int(atomic.LoadInt32(&_self.FServerIdx))
	if startIdx < 0 || startIdx >= len(upstreams) {
		startIdx = 0
	}

	var lastErr error
	for i := 0; i < len(upstreams); i++ {
		idx := (startIdx + i) % len(upstreams)
		upstream := upstreams[idx]

		aMsg, rTT, err := _self.DnsClient.Exchange(rMsg, net.JoinHostPort(upstream.DnsServer, upstream.DnsPort))
		if err == nil {
			//记录当前可用的上游，后续请求优先使用
			atomic.StoreInt32(&_self.FServerIdx, int32(idx))

			logger.Debug("Forward Query Rcode: ", aMsg.Rcode, " rTT: ", rTT, " AC：", len(aMsg.Answer))
			return aMsg, nil
		}

		logger.Warn("DnsForwardQuery error: ", err)
		lastErr = err
	}

	return nil, lastErr
}

// forwardCacheKeyName 转发缓存 key 必须包含 Qname/Qtype/Qclass，
// 否则同名不同类型的查询会互相串用应答
func (_self *DnsServerService) forwardCacheKeyName(q dns.Question) string {
	return fmt.Sprintf("%s|%d|%d", NormalizeDnsDomainName(q.Name), q.Qtype, q.Qclass)
}

// cacheForwardReply 将上游应答写入转发缓存（go-cache，TTL 自动过期）
func (_self *DnsServerService) cacheForwardReply(aMsg *dns.Msg) {
	//仅缓存成功且未截断的应答，避免失败应答被长期复用
	if aMsg.Rcode != dns.RcodeSuccess || aMsg.Truncated || len(aMsg.Question) == 0 {
		return
	}

	key := _self.forwardCacheKeyName(aMsg.Question[0])
	//存入深拷贝，避免后续对原始应答的截断等操作影响缓存对象
	CacheS.DnsForwardReply.Set(key, aMsg.Copy(), gocache.WithTTL(forwardReplyTTL(aMsg)))
}

// forwardReplyTTL 按应答记录的最小 TTL 决定缓存时长，并钳制在上下限内
func forwardReplyTTL(m *dns.Msg) time.Duration {
	if len(m.Answer) == 0 {
		return dnsForwardCacheMinTTL
	}

	var minTtl uint32 = 0xFFFFFFFF
	for _, rr := range m.Answer {
		if t := rr.Header().Ttl; t < minTtl {
			minTtl = t
		}
	}

	d := time.Duration(minTtl) * time.Second
	if d > dnsForwardCacheMaxTTL {
		return dnsForwardCacheMaxTTL
	}
	if d < dnsForwardCacheMinTTL {
		return dnsForwardCacheMinTTL
	}
	return d
}

// replyForwardFromCache 查询转发缓存：命中则按当前请求重建应答并写出，返回 true；
// 未命中返回 false，由调用方继续真实转发
func (_self *DnsServerService) replyForwardFromCache(w dns.ResponseWriter, rMsg *dns.Msg) bool {
	if !ConfigS.DnsForwardCache || len(rMsg.Question) == 0 {
		return false
	}

	q := rMsg.Question[0]

	cachedMsg, ok := CacheS.DnsForwardReply.Get(_self.forwardCacheKeyName(q))
	if !ok {
		return false
	}

	//基于当前请求重建应答：事务 ID/标志位按请求回填，记录内容复用缓存；
	//缓存中的 OPT 与原请求绑定，不能跨请求复用
	aMsg := new(dns.Msg)
	aMsg.SetRcode(rMsg, cachedMsg.Rcode)
	aMsg.Authoritative = cachedMsg.Authoritative
	aMsg.RecursionAvailable = cachedMsg.RecursionAvailable
	aMsg.AuthenticatedData = cachedMsg.AuthenticatedData
	aMsg.Answer = cachedMsg.Answer
	aMsg.Ns = cachedMsg.Ns
	aMsg.Extra = make([]dns.RR, 0, len(cachedMsg.Extra))
	for _, rr := range cachedMsg.Extra {
		if rr.Header().Rrtype == dns.TypeOPT {
			continue
		}
		aMsg.Extra = append(aMsg.Extra, rr)
	}

	_self.writeMsgReply(w, rMsg, aMsg)
	logger.Debug("Forward cache answered: ", q.Name, " ", dns.Type(q.Qtype).String())
	return true
}

// writeMsgReply 统一应答出口：
// 1. 查询携带 EDNS0 时在应答中回写 OPT 记录（RFC 6891）
// 2. UDP 应答按客户端声明的 payload size（缺省 512）截断并置 TC，避免发送超长报文
func (_self *DnsServerService) writeMsgReply(w dns.ResponseWriter, req *dns.Msg, reply *dns.Msg) {
	if opt := req.IsEdns0(); opt != nil && reply.IsEdns0() == nil {
		reply.SetEdns0(uint16(opt.UDPSize()), opt.Do())
	}

	if _, isUdp := w.RemoteAddr().(*net.UDPAddr); isUdp {
		size := dnsUdpDefaultMsgSize
		if opt := req.IsEdns0(); opt != nil && int(opt.UDPSize()) > size {
			size = int(opt.UDPSize())
		}
		reply.Truncate(size)
	}

	w.WriteMsg(reply)
}
