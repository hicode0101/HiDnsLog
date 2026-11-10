package services

import (
	"context"
	"net"
	"testing"

	"HiDnsLog/models"

	"github.com/miekg/dns"
)

// mockResponseWriter 捕获 ProcessDnsMsg 写出的应答报文，供断言使用
type mockResponseWriter struct {
	remote net.Addr
	msg    *dns.Msg
}

func (m *mockResponseWriter) LocalAddr() net.Addr  { return m.remote }
func (m *mockResponseWriter) RemoteAddr() net.Addr { return m.remote }
func (m *mockResponseWriter) WriteMsg(msg *dns.Msg) error {
	m.msg = msg.Copy()
	return nil
}
func (m *mockResponseWriter) Write(b []byte) (int, error) { return len(b), nil }
func (m *mockResponseWriter) Close() error                { return nil }
func (m *mockResponseWriter) TsigStatus() error         { return nil }
func (m *mockResponseWriter) TsigTimersOnly(on bool)    {}
func (m *mockResponseWriter) Hijack()                     {}

// TestNsQueryPriority NS 查询特判优先级测试：
//  1. 精确配置的 NS 记录：返回配置的 NS 目标（用户显式配置优先于平台权威 MyNS）
//  2. 托管域名的未配置子域（宿主域名通配命中）：回退返回 MyNS 引导 NS 指向
//  3. 未托管域名：转发关闭且来源非本机时回 NXDOMAIN
func TestNsQueryPriority(t *testing.T) {
	//备份并还原全局配置与测试数据，避免影响其它测试
	origForward := ConfigS.NeedDnsForward
	origDebug := ConfigS.ConsoleDebugLog
	origMyNS := ConfigS.MyNS
	defer func() {
		ConfigS.NeedDnsForward = origForward
		ConfigS.ConsoleDebugLog = origDebug
		ConfigS.MyNS = origMyNS
		DomainCacheS.Remove("ali.t9s.top.")
		DomainCacheS.Remove("t9s.top.")
	}()

	ConfigS.NeedDnsForward = false
	ConfigS.ConsoleDebugLog = false
	ConfigS.MyNS = []string{"ns1.example.com", "ns2.example.com"}

	//用户精确配置的 NS 记录（复现问题场景）
	DomainCacheS.Upsert(&models.DomainDns{
		SubDomainName: "ali.t9s.top.",
		DnsType:       dns.TypeNS,
		TargetAddr:    "dns11.hichina.com",
		TTL:           60,
		NeedLog:       false,
	})
	//宿主域名记录：任意子域通配命中（未单独配置的子域回退 MyNS）
	DomainCacheS.Upsert(&models.DomainDns{
		SubDomainName: "t9s.top.",
		DnsType:       dns.TypeA,
		TargetAddr:    "1.2.3.4",
		TTL:           60,
		NeedLog:       false,
	})

	remote := &net.UDPAddr{IP: net.ParseIP("8.8.8.8"), Port: 53000}

	//场景1：精确 NS 记录 → 返回配置目标 dns11.hichina.com
	w := &mockResponseWriter{remote: remote}
	q := new(dns.Msg)
	q.SetQuestion("ali.t9s.top.", dns.TypeNS)
	DnsServerS.ProcessDnsMsg(context.Background(), w, q)

	if w.msg == nil {
		t.Fatal("no reply for exact NS record")
	}
	if w.msg.Rcode != dns.RcodeSuccess {
		t.Fatalf("rcode = %s, want NOERROR", dns.RcodeToString[w.msg.Rcode])
	}
	if !w.msg.Authoritative {
		t.Fatal("answer is not authoritative")
	}
	if len(w.msg.Answer) != 1 {
		t.Fatalf("answer count = %d, want 1", len(w.msg.Answer))
	}
	nsRR, ok := w.msg.Answer[0].(*dns.NS)
	if !ok {
		t.Fatalf("answer type = %T, want *dns.NS", w.msg.Answer[0])
	}
	if nsRR.Ns != "dns11.hichina.com." {
		t.Fatalf("NS target = %s, want dns11.hichina.com.", nsRR.Ns)
	}

	//场景2：未单独配置的子域（宿主域名通配命中）→ 回退 MyNS
	w = &mockResponseWriter{remote: remote}
	q = new(dns.Msg)
	q.SetQuestion("foo.t9s.top.", dns.TypeNS)
	DnsServerS.ProcessDnsMsg(context.Background(), w, q)

	if w.msg == nil {
		t.Fatal("no reply for hosted subdomain")
	}
	if w.msg.Rcode != dns.RcodeSuccess {
		t.Fatalf("rcode = %s, want NOERROR", dns.RcodeToString[w.msg.Rcode])
	}
	if len(w.msg.Answer) != len(ConfigS.MyNS) {
		t.Fatalf("answer count = %d, want %d (MyNS)", len(w.msg.Answer), len(ConfigS.MyNS))
	}
	for _, rr := range w.msg.Answer {
		nsRR, ok := rr.(*dns.NS)
		if !ok {
			t.Fatalf("answer type = %T, want *dns.NS", rr)
		}
		if nsRR.Ns != "ns1.example.com." && nsRR.Ns != "ns2.example.com." {
			t.Fatalf("unexpected MyNS target: %s", nsRR.Ns)
		}
	}

	//场景3：未托管域名 → 转发关闭且来源非本机时回 NXDOMAIN
	w = &mockResponseWriter{remote: remote}
	q = new(dns.Msg)
	q.SetQuestion("nothosted.example.", dns.TypeNS)
	DnsServerS.ProcessDnsMsg(context.Background(), w, q)

	if w.msg == nil {
		t.Fatal("no reply for unhosted domain")
	}
	if w.msg.Rcode != dns.RcodeNameError {
		t.Fatalf("rcode = %s, want NXDOMAIN", dns.RcodeToString[w.msg.Rcode])
	}
}
