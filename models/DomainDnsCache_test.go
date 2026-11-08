package models

import (
	"sync"
	"testing"
)

// TestPopTargetRoundRobin 多目标轮询取址单元测试：
// DNS 重绑定依赖"第 n 次应答返回第 n 条目标"的严格顺序轮替，此处锁定该语义
func TestPopTargetRoundRobin(t *testing.T) {
	cache := &DomainDnsCache{}
	cache.FromDomainDns(&DomainDns{SubDomainName: "t.example.com.", DnsType: 1},
		[]string{"1.1.1.1", "2.2.2.2", "3.3.3.3"})

	//按配置顺序轮替并循环回绕：1 → 2 → 3 → 1 → 2
	for i, want := range []string{"1.1.1.1", "2.2.2.2", "3.3.3.3", "1.1.1.1", "2.2.2.2"} {
		if got := cache.PopTarget(); got != want {
			t.Fatalf("pop %d = %s, want %s", i+1, got, want)
		}
	}
}

// TestPopTargetConcurrent 并发取址不 panic 且不丢号：
// 轮询下标基于 atomic 计数，任意一次并发取址的聚合结果应恰好覆盖一个完整周期
func TestPopTargetConcurrent(t *testing.T) {
	cache := &DomainDnsCache{}
	cache.FromDomainDns(&DomainDns{SubDomainName: "c.example.com.", DnsType: 1},
		[]string{"1.1.1.1", "2.2.2.2"})

	const total = 1000
	var wg sync.WaitGroup
	results := make([]string, total)
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = cache.PopTarget()
		}(i)
	}
	wg.Wait()

	//2 目标 × 1000 次取址：每个目标恰好被取到 500 次
	counts := map[string]int{}
	for _, v := range results {
		if v != "1.1.1.1" && v != "2.2.2.2" {
			t.Fatalf("unexpected target %q", v)
		}
		counts[v]++
	}
	if counts["1.1.1.1"] != total/2 || counts["2.2.2.2"] != total/2 {
		t.Fatalf("round-robin distribution broken: %v", counts)
	}
}

// TestPopTargetEmpty 空目标配置返回空串且不 panic（等效 NODATA 应答路径）
func TestPopTargetEmpty(t *testing.T) {
	cache := &DomainDnsCache{}
	cache.FromDomainDns(&DomainDns{SubDomainName: "e.example.com.", DnsType: 1}, nil)
	if got := cache.PopTarget(); got != "" {
		t.Fatalf("empty targets pop = %q, want empty string", got)
	}
}
