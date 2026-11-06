package models

import (
	"sync/atomic"
)

// DomainDnsCache 域名解析配置的缓存形态：
// 由 DomainCacheService 维护，DNS 查询热路径只读本结构，不回源数据库。
// 配置增删改时由 DomainDnsService 同步更新缓存，保证缓存永远与数据库一致
type DomainDnsCache struct {
	SubDomainName string   `json:"SubDomainName"`
	DnsType       uint16   `json:"DnsType"`
	TargetAddrs   []string `json:"TargetAddrs"`
	//多目标轮询下标，多个查询 goroutine 并发访问，须用 atomic
	TargetIndex atomic.Int32 `json:"TargetIndex"`
	TTL         uint32       `json:"TTL"`
	NeedLog     bool         `json:"NeedLog"`
}

// FromDomainDns 从数据库实体构建缓存对象（多目标按行拆分）
func (_self *DomainDnsCache) FromDomainDns(domainDns *DomainDns, targets []string) {
	_self.SubDomainName = domainDns.SubDomainName
	_self.DnsType = domainDns.DnsType
	_self.TTL = domainDns.TTL
	_self.NeedLog = domainDns.NeedLog

	_self.TargetIndex.Store(0)
	_self.TargetAddrs = targets
}

// PopTarget 并发安全的多目标轮询取址
func (_self *DomainDnsCache) PopTarget() string {
	targetCount := len(_self.TargetAddrs)
	if targetCount == 0 {
		return ""
	}

	//uint32 转换保证下标溢出回绕后仍为非负数
	index := int(uint32(_self.TargetIndex.Add(1)-1) % uint32(targetCount))
	return _self.TargetAddrs[index]
}
