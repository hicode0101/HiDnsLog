package models

import "HiDnsServer/utils"

type DomainDnsCache struct {
	SubDomainName string   `json:"SubDomainName"`
	DnsType       uint16   `json:"DnsType"`
	TargetAddrs   []string `json:"TargetAddrs"`
	TargetIndex   int      `json:"TargetIndex"`
	TTL           uint32   `json:"TTL"`
	NeedLog       bool     `json:"NeedLog"`
}

func (_self *DomainDnsCache) FromDomainDns(domainDns *DomainDns) {
	_self.SubDomainName = domainDns.SubDomainName
	_self.DnsType = domainDns.DnsType
	_self.TTL = domainDns.TTL
	_self.NeedLog = domainDns.NeedLog

	_self.TargetIndex = 0
	_self.TargetAddrs = utils.String.Split(domainDns.TargetAddr, "\n")
}

func (_self *DomainDnsCache) PopTarget() string {
	if len(_self.TargetAddrs) == 0 {
		return ""
	}

	if _self.TargetIndex >= len(_self.TargetAddrs) {
		_self.TargetIndex = 0
		return _self.TargetAddrs[_self.TargetIndex]
	}

	defer func() { _self.TargetIndex++ }()

	return _self.TargetAddrs[_self.TargetIndex]

}

func (_self *DomainDnsCache) ResetIndex() {
	_self.TargetIndex = 0
}
