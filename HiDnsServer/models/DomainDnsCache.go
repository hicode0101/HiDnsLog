package models

import (
	"sync/atomic"

	"HiDnsServer/utils"
)

type DomainDnsCache struct {
	SubDomainName string   `json:"SubDomainName"`
	DnsType       uint16   `json:"DnsType"`
	TargetAddrs   []string `json:"TargetAddrs"`
	//多目标轮询下标，多个查询 goroutine 并发访问，须用 atomic
	TargetIndex atomic.Int32 `json:"TargetIndex"`
	TTL         uint32       `json:"TTL"`
	NeedLog     bool         `json:"NeedLog"`
}

func (_self *DomainDnsCache) FromDomainDns(domainDns *DomainDns) {
	_self.SubDomainName = domainDns.SubDomainName
	_self.DnsType = domainDns.DnsType
	_self.TTL = domainDns.TTL
	_self.NeedLog = domainDns.NeedLog

	_self.TargetIndex.Store(0)
	_self.TargetAddrs = utils.String.Split(domainDns.TargetAddr, "\n")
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

func (_self *DomainDnsCache) ResetIndex() {
	_self.TargetIndex.Store(0)
}
