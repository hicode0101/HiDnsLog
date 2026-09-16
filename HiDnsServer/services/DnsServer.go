package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

// 本文件是 DNS 解析服务的核心实现，请求处理流水线：
//  1. 报文合法性过滤（nil / QR=1 / 非 QUERY Opcode）
//  2. NS 查询特判：仅本机托管域名返回权威 NS
//  3. 本地内存域名表匹配：命中则记录日志并按查询类型构造应答（含泛域名最长后缀匹配）
//  4. 未命中：按转发开关决定 转发上游（带 TTL 应答缓存）/ NXDOMAIN / SERVFAIL

const (
	//转发应答缓存 TTL 上下限：取应答记录的最小 TTL，并做钳制
	dnsForwardCacheMaxTTL = 600 * time.Second
	dnsForwardCacheMinTTL = 30 * time.Second
	//转发应答缓存最大条目数
	dnsForwardCacheMaxEntries = 4096
	//UDP 未携带 EDNS0 时的默认报文上限
	dnsUdpDefaultMsgSize = 512
)

// NormalizeDnsDomainName 域名归一化：DNS 域名大小写不敏感（RFC 1035 §2.3.3），
// 统一转小写并补全尾点，存储 key 与查询 key 必须走同一归一化逻辑
func NormalizeDnsDomainName(domainName string) string {
	domainName = strings.ToLower(strings.TrimSpace(domainName))
	if len(domainName) > 0 && !strings.HasSuffix(domainName, ".") {
		domainName = domainName + "."
	}
	return domainName
}

type DnsServer struct {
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

	//域名内存表：刷新时构建新 map 后整体替换，避免查询 goroutine 读到半空表
	domainMu         sync.RWMutex
	MemDomainDns     map[string]*models.DomainDnsCache
	MemWildDomainDns map[string]*models.DomainDnsCache

	forwardCacheOnce sync.Once
	forwardCache     *ttlCache[*dns.Msg]
}

// GetDomainDnsKeyName 精确匹配表的 key：归一化后的完整域名（小写 + 尾点）
func (_self *DnsServer) GetDomainDnsKeyName(subDomainName string) string {
	return NormalizeDnsDomainName(subDomainName)
}

func (_self *DnsServer) GetWildDomainDnsKeyName(subDomainName string) string {
	//泛域名 key 首尾补点，配合 HasSuffix 做按 label 对齐的后缀匹配
	return "." + NormalizeDnsDomainName(subDomainName)
}

// LoadDomainDnsToMem 全量加载数据库中的解析记录并重建内存表。
// 每条记录同时进 精确表 与 泛域名表，两表引用同一份 DomainDnsCache；
// 控制台每次增删改域名后都会整体重建，配置因此即时生效，无需重启
func (_self *DnsServer) LoadDomainDnsToMem() {
	exactMap := make(map[string]*models.DomainDnsCache)
	wildMap := make(map[string]*models.DomainDnsCache)

	doMainDnsList := DbDnsServicesS.ListAllDomainDns()
	for _, domainDns := range doMainDnsList {
		domainDnsCache := new(models.DomainDnsCache)
		domainDnsCache.FromDomainDns(domainDns)
		exactMap[_self.GetDomainDnsKeyName(domainDns.SubDomainName)] = domainDnsCache
		wildMap[_self.GetWildDomainDnsKeyName(domainDns.SubDomainName)] = domainDnsCache
	}

	//构建完成后一次性替换：查询方要么看到旧表要么看到新表，不会读到半空表
	_self.domainMu.Lock()
	_self.MemDomainDns = exactMap
	_self.MemWildDomainDns = wildMap
	_self.domainMu.Unlock()
}

// snapshotDomainMaps 读锁内取两张内存表的引用。
// 表发布后内容只读（刷新走整体替换），锁外持有引用读取是安全的
func (_self *DnsServer) snapshotDomainMaps() (map[string]*models.DomainDnsCache, map[string]*models.DomainDnsCache) {
	_self.domainMu.RLock()
	defer _self.domainMu.RUnlock()
	return _self.MemDomainDns, _self.MemWildDomainDns
}

// GetDomainDnsFromMem 内存域名查询入口：先精确匹配，未命中再泛域名匹配
func (_self *DnsServer) GetDomainDnsFromMem(subDomainName string) (*models.DomainDnsCache, error) {
	exactMap, wildMap := _self.snapshotDomainMaps()

	if v, ok := exactMap[_self.GetDomainDnsKeyName(subDomainName)]; ok {
		return v, nil
	}

	if v2, ok2 := findLongestWildDomain(wildMap, subDomainName); ok2 {
		return v2, nil
	}

	return nil, errors.New("not find subDomain")
}

// GetWildDomainDnsFromMem 仅做泛域名（最长后缀）匹配
func (_self *DnsServer) GetWildDomainDnsFromMem(subDomainName string) (*models.DomainDnsCache, bool) {
	_, wildMap := _self.snapshotDomainMaps()
	return findLongestWildDomain(wildMap, subDomainName)
}

// findLongestWildDomain 泛域名匹配取最长后缀命中，
// 避免 map 随机遍历导致多级泛域名并存时命中结果不确定
func findLongestWildDomain(wildMap map[string]*models.DomainDnsCache, subDomainName string) (*models.DomainDnsCache, bool) {
	queryName := "." + NormalizeDnsDomainName(subDomainName)

	bestLen := 0
	var bestVal *models.DomainDnsCache
	for k, v := range wildMap {
		if len(k) > bestLen && strings.HasSuffix(queryName, k) {
			bestLen = len(k)
			bestVal = v
		}
	}

	if bestVal != nil {
		return bestVal, true
	}
	return nil, false
}

// StartServer 启动 DNS 服务：初始化转发客户端与内存域名表，
// 并在同一地址上同时监听 TCP（大报文/长连接）与 UDP（常规查询）
func (_self *DnsServer) StartServer() {

	atomic.StoreInt32(&_self.FServerIdx, 0)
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
	//errChan 收集两个 Server 的运行错误；stopChan 在两者全部退出后结束收集协程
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
					logger.DnsError("DNS server error", errc)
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

// startUdpServer 基于已就绪的 PacketConn 启动 UDP 服务，是 DNS 查询的主要入口
func (_self *DnsServer) startUdpServer(packConn net.PacketConn) error {
	_self.UdpServer = &dns.Server{PacketConn: packConn, Net: "udp", Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		ctx := context.WithValue(context.Background(), LoopKey{}, 0)
		_self.ProcessDnsMsg(ctx, w, r)
	}), TsigSecret: make(map[string]string)}

	return _self.UdpServer.ActivateAndServe()
}

// GetIPAndPort 从对端地址提取 来源IP 与端口，用于日志记录与本机来源（127.0.0.1/::1）判断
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

// ProcessDnsMsg 所有 DNS 请求的统一入口：
// 本地命中则记录日志并应答；未命中按转发开关走 转发 / NXDOMAIN / SERVFAIL
func (_self *DnsServer) ProcessDnsMsg(ctx context.Context, w dns.ResponseWriter, rMsg *dns.Msg) {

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
		logger.DnsDebug("Query Entrance: ", rAddr.Network(), " Remote：", rAddr.String(), " TQ：", len(rMsg.Question), " Question ", q.String())
	}

	//NS 查询仅对本服务器托管的域名返回权威 NS，
	//其余走转发/NXDOMAIN 流程，防止利用 NS 查询绕过日志探测任意域名
	if q.Qtype == dns.TypeNS {
		if _, err := _self.GetDomainDnsFromMem(q.Name); err == nil {
			_self.NsQuery(w, rMsg)
			return
		}
	}

	rQuery := _self.CheckDomainQueryInDbMem(w, rMsg)
	if !rQuery {
		//未命中本地域名配置，进入转发流程

		if !ConfigS.NeedDnsForward {
			//如果是本机发起的DNS请求，则正常解析
			ipAddr, _, errAddr := _self.GetIPAndPort(rAddr)
			if errAddr != nil {
				logger.DnsError("GetIPAndPort error", errAddr)
			}

			if ipAddr != "127.0.0.1" && ipAddr != "::1" {
				//转发开关关闭且来源非本机：按权威服务器语义回 NXDOMAIN
				_self.NotFindDomain(w, rMsg)
				return
			}

		}

		if len(ConfigS.DnsForwardTo) == 0 {
			//没有可用上游属于服务器自身故障，回 SERVFAIL，避免 NXDOMAIN 被负缓存
			_self.ServerFailDomain(w, rMsg)
			return
		}

		rQueryCache := _self.CheckDnsForwardInCache(w, rMsg)
		if rQueryCache {
			return
		}

		aMsg, err := _self.DnsForwardQuery(rMsg)
		if err != nil {
			//转发失败回 SERVFAIL，避免 NXDOMAIN 被上游负缓存导致后续解析持续丢失
			_self.ServerFailDomain(w, rMsg)
			return
		}

		if ConfigS.DnsForwardCache {
			_self.cacheForwardReply(aMsg)
		}

		_self.writeMsgReply(w, rMsg, aMsg)
		logger.DnsDebug("Forward answered!")
	}

}

// CheckDomainQueryInDbMem 在内存域名表中匹配并完成本地应答。
// 返回 true 表示已命中并写出应答；false 表示未命中，由调用方继续转发流程。
// 函数名沿用历史命名：当前只查内存表，不再回源数据库
func (_self *DnsServer) CheckDomainQueryInDbMem(w dns.ResponseWriter, rMsg *dns.Msg) bool {

	if len(rMsg.Question) == 0 {
		return false
	}

	q := rMsg.Question[0]

	//GetDomainDnsFromMem 内含 范域名 查询逻辑 -> GetWildDomainDnsFromMem
	domainDns, err := _self.GetDomainDnsFromMem(q.Name)
	if err != nil {
		//本地配置中没有找到解析配置
		return false
	}

	_targetAddr := domainDns.PopTarget()

	//优先记录到日志中
	rAddr := w.RemoteAddr()
	ipAddr, _, errAddr := _self.GetIPAndPort(rAddr)
	if errAddr != nil {
		logger.DnsError("GetIPAndPort error", errAddr)
		ipAddr = rAddr.String()
	}

	if domainDns.NeedLog {
		//日志记录查询方的真实 Qtype，而不是记录配置的类型
		DbDnsServicesS.SaveDnsLog(q.Name, q.Qtype, ipAddr, _targetAddr)
	}

	aMsg := new(dns.Msg)
	//执行 SetRcode，会在 SetReply 中会自动复制 Question，
	aMsg.SetRcode(rMsg, dns.RcodeSuccess)
	aMsg.Compress = false
	aMsg.Authoritative = true

	//按查询类型应答（RFC 6604）：配置类型与查询类型不一致时回 NOERROR 空答案（NODATA），
	//避免出现 Question 为 AAAA 而 Answer 为 A 的畸形应答
	if q.Qtype == domainDns.DnsType {
		aMsg.Answer = buildAnswerRR(q.Name, q.Qtype, _targetAddr, domainDns.TTL)
	} else if domainDns.DnsType == dns.TypeCNAME {
		//CNAME 例外（RFC 1034 §3.6.2 / RFC 6604）：存在 CNAME 的节点必须以 CNAME 记录
		//应答任意类型的查询（dig 不带类型默认查 A），由递归解析器自行追踪目标，
		//否则 A 查询会得到空应答，客户端无法解析
		//aMsg.Answer = buildAnswerRR(q.Name, dns.TypeCNAME, _targetAddr, domainDns.TTL)
	}
	//配置类型非 CNAME 且与查询类型不一致时，Answer 保持 new(dns.Msg) 的零值 nil：
	//发出去的报文即 NOERROR + 0 条应答（ANCOUNT=0），这正是 NODATA（RFC 2308 §2.2）；
	//buildAnswerRR 因目标为空/地址族不匹配返回 nil 时，同样落到这个效果
	_self.writeMsgReply(w, rMsg, aMsg)
	logger.DnsInfo(" From：", ipAddr, " Query：", q.Name, " TTL：", domainDns.TTL, " DnsType：", dns.Type(q.Qtype).String(), " Target：", _targetAddr)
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

// NotFindDomain 回 NXDOMAIN：确定性的“域名不存在”，与瞬态故障的 SERVFAIL 相区分
func (_self *DnsServer) NotFindDomain(w dns.ResponseWriter, rMsg *dns.Msg) {
	//Non-Existent Domain
	errMsg := new(dns.Msg)
	//执行 SetRcode，会在 SetReply 中会自动复制 Question，
	errMsg.SetRcode(rMsg, dns.RcodeNameError)
	_self.writeMsgReply(w, rMsg, errMsg)
	if ConfigS.ConsoleDebugLog {
		logger.DnsDebug("NotFindDomain answered!")
	}
}

// ServerFailDomain 回 SERVFAIL：用于无可用上游或转发全部失败等服务器自身故障。
// 客户端/上游对 SERVFAIL 不做负缓存，服务恢复后可立即重试，
// 避免像 NXDOMAIN 一样把打点域名“判死”一段时间
func (_self *DnsServer) ServerFailDomain(w dns.ResponseWriter, rMsg *dns.Msg) {
	errMsg := new(dns.Msg)
	errMsg.SetRcode(rMsg, dns.RcodeServerFailure)
	_self.writeMsgReply(w, rMsg, errMsg)
	if ConfigS.ConsoleDebugLog {
		logger.DnsDebug("ServerFailDomain answered!")
	}
}

// NsQuery 以 config.json 的 MyNS 作为权威 NS 应答（TTL 固定 60s）。
// 调用前 ProcessDnsMsg 已确认查询域名属于本机托管；
// 该应答用于引导白帽子把域名 NS 指向本服务器，使子域名解析流量进入平台
func (_self *DnsServer) NsQuery(w dns.ResponseWriter, rMsg *dns.Msg) {
	//
	aMsg := new(dns.Msg)
	aMsg.SetRcode(rMsg, dns.RcodeSuccess)
	aMsg.Compress = false
	aMsg.Authoritative = true
	if len(ConfigS.MyNS) > 0 {
		aMsg.Answer = []dns.RR{}
		for _, ns := range ConfigS.MyNS {
			aMsg.Answer = append(aMsg.Answer, &dns.NS{Hdr: dns.RR_Header{Name: rMsg.Question[0].Name, Rrtype: dns.TypeNS, Class: dns.ClassINET, Ttl: 60}, Ns: NormalizeDnsDomainName(ns)})
		}
	} else {
		aMsg.SetRcode(rMsg, dns.RcodeNotImplemented)
	}

	_self.writeMsgReply(w, rMsg, aMsg)
	logger.DnsDebug("NsQuery answered! MyNS：", ConfigS.MyNS)
}

// DnsForwardReady 初始化上游转发客户端（dns.Client 零值：UDP、2s 超时、无 TCP 回退）
func (_self *DnsServer) DnsForwardReady() {
	_self.DnsClient = new(dns.Client)
}

// DnsForwardQuery 转发上游查询：从当前可用上游开始，同一请求内依次尝试所有上游
func (_self *DnsServer) DnsForwardQuery(rMsg *dns.Msg) (*dns.Msg, error) {

	//惰性初始化，兜底 StartServer 未被调用时的空指针
	if _self.DnsClient == nil {
		_self.DnsForwardReady()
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

			logger.DnsDebug("Forward Query Rcode: ", aMsg.Rcode, " rTT: ", rTT, " AC：", len(aMsg.Answer))
			for _, answer := range aMsg.Answer {
				logger.DnsDebug("Forward Answer: ", answer.String())
			}
			return aMsg, nil
		}

		logger.DnsWarn("DnsForwardQuery error", err.Error())
		lastErr = err
	}

	return nil, lastErr
}

// getForwardCache 惰性创建转发应答缓存（sync.Once 保证仅创建一次）
func (_self *DnsServer) getForwardCache() *ttlCache[*dns.Msg] {
	_self.forwardCacheOnce.Do(func() {
		_self.forwardCache = newTTLCache[*dns.Msg](dnsForwardCacheMaxEntries)
	})
	return _self.forwardCache
}

// forwardCacheKeyName 转发缓存 key 必须包含 Qname/Qtype/Qclass，
// 否则同名不同类型的查询会互相串用应答
func (_self *DnsServer) forwardCacheKeyName(q dns.Question) string {
	return fmt.Sprintf("%s|%d|%d", NormalizeDnsDomainName(q.Name), q.Qtype, q.Qclass)
}

// cacheForwardReply 将上游应答写入转发缓存（key 区分 Qname/Qtype/Qclass）
func (_self *DnsServer) cacheForwardReply(aMsg *dns.Msg) {
	//仅缓存成功且未截断的应答，避免失败应答被长期复用
	if aMsg.Rcode != dns.RcodeSuccess || aMsg.Truncated || len(aMsg.Question) == 0 {
		return
	}

	key := _self.forwardCacheKeyName(aMsg.Question[0])
	//存入深拷贝，避免后续对原始应答的截断等操作影响缓存对象
	_self.getForwardCache().put(key, aMsg.Copy(), forwardReplyTTL(aMsg))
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

// replyFromCache 基于当前请求重建应答：事务 ID/标志位按请求回填，
// 记录内容复用缓存；缓存中的 OPT 与原请求绑定，不能跨请求复用
func replyFromCache(req *dns.Msg, cached *dns.Msg) *dns.Msg {
	aMsg := new(dns.Msg)
	aMsg.SetRcode(req, cached.Rcode)
	aMsg.Authoritative = cached.Authoritative
	aMsg.RecursionAvailable = cached.RecursionAvailable
	aMsg.AuthenticatedData = cached.AuthenticatedData
	aMsg.Answer = cached.Answer
	aMsg.Ns = cached.Ns
	aMsg.Extra = make([]dns.RR, 0, len(cached.Extra))
	for _, rr := range cached.Extra {
		if rr.Header().Rrtype == dns.TypeOPT {
			continue
		}
		aMsg.Extra = append(aMsg.Extra, rr)
	}
	return aMsg
}

// CheckDnsForwardInCache 查询转发缓存：命中则按当前请求重建应答并写出，返回 true；
// 未命中返回 false，由调用方继续真实转发
func (_self *DnsServer) CheckDnsForwardInCache(w dns.ResponseWriter, rMsg *dns.Msg) bool {
	if !ConfigS.DnsForwardCache {
		//缓存开关未开启
		return false
	}

	if len(rMsg.Question) == 0 {
		return false
	}

	q := rMsg.Question[0]

	cachedMsg, ok := _self.getForwardCache().get(_self.forwardCacheKeyName(q))
	if !ok {
		return false
	}

	aMsg := replyFromCache(rMsg, cachedMsg)
	_self.writeMsgReply(w, rMsg, aMsg)
	logger.DnsInfo("Cache Answer Domain：", q.Name, " DnsType：", dns.Type(q.Qtype).String())
	return true
}

// writeMsgReply 统一应答出口：
// 1. 查询携带 EDNS0 时在应答中回写 OPT 记录（RFC 6891）
// 2. UDP 应答按客户端声明的 payload size（缺省 512）截断并置 TC，避免发送超长报文
func (_self *DnsServer) writeMsgReply(w dns.ResponseWriter, req *dns.Msg, reply *dns.Msg) {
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
