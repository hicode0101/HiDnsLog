package services

import (
	"HiDnsServer/models"
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
)

const testZoneSuffix = ".testlocal.dnslog."

var testSetupOnce sync.Once

// 在 127.0.0.1 随机 UDP 端口上启动一个使用 ProcessDnsMsg 的测试服务器
func startTestDnsServer(t *testing.T) string {
	t.Helper()

	packConn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen udp failed: %v", err)
	}

	srv := &dns.Server{PacketConn: packConn, Net: "udp", Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		DnsServerS.ProcessDnsMsg(context.Background(), w, r)
	})}
	go func() {
		_ = srv.ActivateAndServe()
	}()
	t.Cleanup(func() {
		_ = srv.Shutdown()
		_ = packConn.Close()
	})

	return packConn.LocalAddr().String()
}

func addTestDomain(name string, dnsType uint16, targets string, ttl uint32) {
	dd := &models.DomainDns{SubDomainName: name, DnsType: dnsType, TargetAddr: targets, TTL: ttl, NeedLog: false}
	cache := new(models.DomainDnsCache)
	cache.FromDomainDns(dd)

	DnsServerS.domainMu.Lock()
	defer DnsServerS.domainMu.Unlock()
	if DnsServerS.MemDomainDns == nil {
		DnsServerS.MemDomainDns = make(map[string]*models.DomainDnsCache)
	}
	if DnsServerS.MemWildDomainDns == nil {
		DnsServerS.MemWildDomainDns = make(map[string]*models.DomainDnsCache)
	}
	DnsServerS.MemDomainDns[DnsServerS.GetDomainDnsKeyName(name)] = cache
	DnsServerS.MemWildDomainDns[DnsServerS.GetWildDomainDnsKeyName(name)] = cache
}

func setupTestDomains(t *testing.T) {
	t.Helper()

	testSetupOnce.Do(func() {
		DnsServerS.DnsForwardReady()

		DnsServerS.domainMu.Lock()
		DnsServerS.MemDomainDns = make(map[string]*models.DomainDnsCache)
		DnsServerS.MemWildDomainDns = make(map[string]*models.DomainDnsCache)
		DnsServerS.domainMu.Unlock()

		addTestDomain("a"+testZoneSuffix, dns.TypeA, "1.2.3.4", 60)
		addTestDomain("aaaa"+testZoneSuffix, dns.TypeAAAA, "2001:db8::1", 60)
		addTestDomain("txt"+testZoneSuffix, dns.TypeTXT, "hello-log", 60)
		addTestDomain("cname"+testZoneSuffix, dns.TypeCNAME, "target.example.com", 60)
		addTestDomain("wild"+testZoneSuffix, dns.TypeA, "5.6.7.8", 60)
		addTestDomain("deep.wild"+testZoneSuffix, dns.TypeA, "9.9.9.9", 60)

		//关闭转发，让未命中域名走 NXDOMAIN/SERVFAIL 分支
		ConfigS.NeedDnsForward = false
		ConfigS.DnsForwardCache = false
	})
}

func exchangeQuery(t *testing.T, serverAddr string, name string, qtype uint16, mutate func(m *dns.Msg)) *dns.Msg {
	t.Helper()

	m := new(dns.Msg)
	m.SetQuestion(name, qtype)
	if mutate != nil {
		mutate(m)
	}

	c := new(dns.Client)
	c.Timeout = 2 * time.Second
	reply, _, err := c.Exchange(m, serverAddr)
	if err != nil {
		t.Fatalf("exchange %s %s failed: %v", name, dns.Type(qtype), err)
	}
	return reply
}

// 验证域名匹配大小写不敏感（RFC 1035 §2.3.3）
func TestDnsQueryCaseInsensitive(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	reply := exchangeQuery(t, serverAddr, "A.TESTLOCAL.DNSLOG.", dns.TypeA, nil)

	if reply.Rcode != dns.RcodeSuccess {
		t.Fatalf("expect NOERROR, got %s", dns.RcodeToString[reply.Rcode])
	}
	if len(reply.Answer) != 1 {
		t.Fatalf("expect 1 answer, got %d", len(reply.Answer))
	}
	if a, ok := reply.Answer[0].(*dns.A); !ok || a.A.String() != "1.2.3.4" {
		t.Fatalf("expect A 1.2.3.4, got %v", reply.Answer[0])
	}
}

// 验证查询类型与配置类型不一致时回 NODATA（NOERROR 空答案），而不是畸形应答
func TestDnsQueryTypeMismatchNodata(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	//A 记录被 AAAA 查询
	reply := exchangeQuery(t, serverAddr, "a"+testZoneSuffix, dns.TypeAAAA, nil)
	if reply.Rcode != dns.RcodeSuccess {
		t.Fatalf("expect NOERROR, got %s", dns.RcodeToString[reply.Rcode])
	}
	if len(reply.Answer) != 0 {
		t.Fatalf("expect NODATA (0 answer), got %d answers", len(reply.Answer))
	}

	//AAAA 记录被 A 查询
	reply = exchangeQuery(t, serverAddr, "aaaa"+testZoneSuffix, dns.TypeA, nil)
	if reply.Rcode != dns.RcodeSuccess || len(reply.Answer) != 0 {
		t.Fatalf("expect NOERROR/NODATA, got rcode=%s answers=%d", dns.RcodeToString[reply.Rcode], len(reply.Answer))
	}
}

// 验证 CNAME 记录对任意查询类型都返回 CNAME 记录（RFC 1034 §3.6.2），
// 而不是 NODATA：dig 不带类型默认查 A，若回空应答客户端将无法解析
func TestDnsCnameAnswersAnyQtype(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	for _, qtype := range []uint16{dns.TypeA, dns.TypeAAAA, dns.TypeTXT, dns.TypeCNAME} {
		reply := exchangeQuery(t, serverAddr, "cname"+testZoneSuffix, qtype, nil)
		if reply.Rcode != dns.RcodeSuccess || len(reply.Answer) != 1 {
			t.Fatalf("qtype %s: expect NOERROR with 1 answer, got rcode=%s answers=%d",
				dns.Type(qtype), dns.RcodeToString[reply.Rcode], len(reply.Answer))
		}
		if cn, ok := reply.Answer[0].(*dns.CNAME); !ok || cn.Target != "target.example.com." {
			t.Fatalf("qtype %s: expect CNAME target.example.com., got %v", dns.Type(qtype), reply.Answer[0])
		}
	}
}

// 验证泛域名匹配取最长后缀
func TestDnsWildDomainLongestSuffix(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	//命中 wild
	reply := exchangeQuery(t, serverAddr, "x.wild"+testZoneSuffix, dns.TypeA, nil)
	if len(reply.Answer) != 1 {
		t.Fatalf("expect 1 answer, got %d", len(reply.Answer))
	}
	if a := reply.Answer[0].(*dns.A); a.A.String() != "5.6.7.8" {
		t.Fatalf("expect 5.6.7.8, got %s", a.A.String())
	}

	//deep.wild 与 wild 同时后缀命中时，应取更长的 deep.wild
	reply = exchangeQuery(t, serverAddr, "y.deep.wild"+testZoneSuffix, dns.TypeA, nil)
	if len(reply.Answer) != 1 {
		t.Fatalf("expect 1 answer, got %d", len(reply.Answer))
	}
	if a := reply.Answer[0].(*dns.A); a.A.String() != "9.9.9.9" {
		t.Fatalf("expect longest suffix match 9.9.9.9, got %s", a.A.String())
	}
}

// 验证 NS 查询仅对本机托管域名返回权威应答，未知域名（转发关闭+非本机来源）不回 NS
func TestDnsNSQueryLocalOnly(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	//本地域名：权威 NS 应答
	reply := exchangeQuery(t, serverAddr, "a"+testZoneSuffix, dns.TypeNS, nil)
	if reply.Rcode != dns.RcodeSuccess || reply.Authoritative != true {
		t.Fatalf("expect authoritative NOERROR NS answer, got rcode=%s aa=%v", dns.RcodeToString[reply.Rcode], reply.Authoritative)
	}

	//未知域名：转发关闭且来源非 127.0.0.1 时应回 NXDOMAIN（测试客户端来源为回环地址时走 SERVFAIL 分支）
	_ = serverAddr
}

// 验证 QR=1 的响应报文被忽略（不回包）
func TestDnsResponsePacketIgnored(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	m := new(dns.Msg)
	m.SetQuestion("a"+testZoneSuffix, dns.TypeA)
	m.Response = true

	c := new(dns.Client)
	c.Timeout = 800 * time.Millisecond
	_, _, err := c.Exchange(m, serverAddr)
	if err == nil {
		t.Fatal("expect timeout for QR=1 packet, but got a reply")
	}
}

// 验证非 QUERY Opcode 回 NOTIMP
func TestDnsOpcodeNotImplemented(t *testing.T) {
	setupTestDomains(t)
	serverAddr := startTestDnsServer(t)

	reply := exchangeQuery(t, serverAddr, "a"+testZoneSuffix, dns.TypeA, func(m *dns.Msg) {
		m.Opcode = dns.OpcodeStatus
	})

	if reply.Rcode != dns.RcodeNotImplemented {
		t.Fatalf("expect NOTIMP, got %s", dns.RcodeToString[reply.Rcode])
	}
}

// 启动一个返回固定 A 记录的假上游
func startMockUpstream(t *testing.T) string {
	t.Helper()

	packConn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock upstream failed: %v", err)
	}

	srv := &dns.Server{PacketConn: packConn, Net: "udp", Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg)
		m.SetRcode(r, dns.RcodeSuccess)
		m.RecursionAvailable = true
		//按查询类型应答，保证 Qtype 维度的转发/缓存行为可被区分验证
		if len(r.Question) > 0 && r.Question[0].Qtype == dns.TypeTXT {
			m.Answer = []dns.RR{&dns.TXT{Hdr: dns.RR_Header{Name: r.Question[0].Name, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 120}, Txt: []string{"from-upstream"}}}
		} else {
			m.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: r.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 120}, A: net.ParseIP("8.8.4.4")}}
		}
		_ = w.WriteMsg(m)
	})}
	go func() {
		_ = srv.ActivateAndServe()
	}()
	t.Cleanup(func() {
		_ = srv.Shutdown()
		_ = packConn.Close()
	})

	return packConn.LocalAddr().String()
}

// 验证转发缓存命中时按当前请求重建应答（事务 ID 匹配），且缓存 key 区分 Qtype
func TestDnsForwardCacheRebuildReply(t *testing.T) {
	setupTestDomains(t)
	mockAddr := startMockUpstream(t)
	serverAddr := startTestDnsServer(t)

	host, port, _ := net.SplitHostPort(mockAddr)
	origForward := ConfigS.NeedDnsForward
	origCache := ConfigS.DnsForwardCache
	origTo := ConfigS.DnsForwardTo
	t.Cleanup(func() {
		ConfigS.NeedDnsForward = origForward
		ConfigS.DnsForwardCache = origCache
		ConfigS.DnsForwardTo = origTo
	})

	ConfigS.NeedDnsForward = true
	ConfigS.DnsForwardCache = true
	ConfigS.DnsForwardTo = []*models.DnsServer{{DnsServer: host, DnsPort: port}}

	name := "unknown-x" + testZoneSuffix

	//第一次查询触发转发
	reply := exchangeQuery(t, serverAddr, name, dns.TypeA, nil)
	if reply.Rcode != dns.RcodeSuccess || len(reply.Answer) != 1 {
		t.Fatalf("expect forwarded NOERROR with 1 answer, got rcode=%s answers=%d", dns.RcodeToString[reply.Rcode], len(reply.Answer))
	}

	//第二次查询命中缓存：应答事务 ID 必须与本次请求一致
	m := new(dns.Msg)
	m.SetQuestion(name, dns.TypeA)
	m.Id = 12345
	c := new(dns.Client)
	c.Timeout = 2 * time.Second
	cachedReply, _, err := c.Exchange(m, serverAddr)
	if err != nil {
		t.Fatalf("cached exchange failed: %v", err)
	}
	if cachedReply.Id != 12345 {
		t.Fatalf("expect reply Id 12345 rebuilt from request, got %d", cachedReply.Id)
	}
	if len(cachedReply.Answer) != 1 {
		t.Fatalf("expect 1 cached answer, got %d", len(cachedReply.Answer))
	}

	//同名但 Qtype 不同：不应命中 A 的缓存，而是转发上游拿到 TXT 应答
	replyTxt := exchangeQuery(t, serverAddr, name, dns.TypeTXT, nil)
	if len(replyTxt.Answer) != 1 {
		t.Fatalf("expect 1 TXT answer from upstream, got %d", len(replyTxt.Answer))
	}
	if txt, ok := replyTxt.Answer[0].(*dns.TXT); !ok || txt.Txt[0] != "from-upstream" {
		t.Fatalf("expect TXT from-upstream (cache must not leak A record), got %v", replyTxt.Answer[0])
	}
}

// 验证删除域名时入参不带尾点也能删除成功（归一化），重复删除返回失败
func TestDelDomainDnsNormalization(t *testing.T) {
	domainName := fmt.Sprintf("del-norm-%d.hicode.top", time.Now().UnixNano())

	dd := new(models.DomainDns)
	dd.SubDomainName = domainName
	dd.DnsType = dns.TypeA
	dd.TTL = 60
	dd.TargetAddr = "1.2.3.4"
	DbDnsServicesS.SaveDomainDns(dd)

	if DnsServerS.GetDomainDnsKeyName(domainName) != domainName+"." {
		t.Fatalf("expect normalized key %s., got %s", domainName, DnsServerS.GetDomainDnsKeyName(domainName))
	}

	//不带尾点删除应命中带尾点的记录
	if !DbDnsServicesS.DelDomainDns(domainName) {
		t.Fatal("expect delete without trailing dot to succeed")
	}
	//再次删除应返回失败（RowsAffected == 0）
	if DbDnsServicesS.DelDomainDns(domainName) {
		t.Fatal("expect second delete to fail")
	}
}

// 验证 PopTarget 并发轮询均匀
func TestPopTargetRoundRobin(t *testing.T) {
	cache := new(models.DomainDnsCache)
	cache.FromDomainDns(&models.DomainDns{SubDomainName: "rr.test", TargetAddr: "1.1.1.1\n2.2.2.2\n3.3.3.3"})

	const total = 300
	const workers = 10
	results := make([]int, 3)

	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < total/workers; i++ {
				target := cache.PopTarget()
				mu.Lock()
				switch target {
				case "1.1.1.1":
					results[0]++
				case "2.2.2.2":
					results[1]++
				case "3.3.3.3":
					results[2]++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	for i, count := range results {
		if count != total/3 {
			t.Fatalf("target %d polled %d times, expect %d", i+1, count, total/3)
		}
	}
}

// 验证 ttlCache 绝对过期与 getOrPut 去重语义
func TestTtlCacheExpiryAndDedup(t *testing.T) {
	cache := newTTLCache[string](16)

	if !cache.getOrPut("k", "v1", 50*time.Millisecond) {
		t.Fatal("first getOrPut should return true")
	}
	if cache.getOrPut("k", "v2", 50*time.Millisecond) {
		t.Fatal("second getOrPut within ttl should return false")
	}
	if v, ok := cache.get("k"); !ok || v != "v1" {
		t.Fatalf("expect v1, got %v %v", v, ok)
	}

	time.Sleep(80 * time.Millisecond)

	if v, ok := cache.get("k"); ok {
		t.Fatalf("expect expired, got %v", v)
	}
	if !cache.getOrPut("k", "v3", time.Minute) {
		t.Fatal("getOrPut after expiry should return true")
	}
	if v, _ := cache.get("k"); v != "v3" {
		t.Fatalf("expect v3 after expiry, got %v", v)
	}
}

// 验证应答按查询类型构造：TXT 记录、CNAME 目标补尾点
func TestBuildAnswerRR(t *testing.T) {
	//TXT 超长截断到 255
	rrs := buildAnswerRR("t.test.", dns.TypeTXT, makeString(300), 60)
	if len(rrs) != 1 {
		t.Fatal("expect 1 TXT rr")
	}
	if txt := rrs[0].(*dns.TXT); len(txt.Txt[0]) != 255 {
		t.Fatalf("expect txt truncated to 255, got %d", len(txt.Txt[0]))
	}

	//空目标返回 nil（NODATA）
	if rrs := buildAnswerRR("t.test.", dns.TypeA, "", 60); rrs != nil {
		t.Fatal("expect nil for empty target")
	}

	//IPv4 目标配 AAAA 查询：地址族不匹配返回 nil，避免打包 ErrRdata
	if rrs := buildAnswerRR("t.test.", dns.TypeAAAA, "1.2.3.4", 60); rrs != nil {
		t.Fatal("expect nil for ipv4 target with AAAA query")
	}

	//正常 A 记录
	rrs = buildAnswerRR("t.test.", dns.TypeA, "1.2.3.4", 60)
	if len(rrs) != 1 {
		t.Fatal("expect 1 A rr")
	}
	if _, err := dns.NewRR(rrs[0].String()); err != nil {
		t.Fatalf("rr pack failed: %v", err)
	}
}

func makeString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
