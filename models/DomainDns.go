package models

import "time"

// DomainDns 域名解析配置（t_domain_dns），SubDomainName 为主键（归一化：小写 + 尾点）
type DomainDns struct {
	SubDomainName string    `json:"SubDomainName" gorm:"column:SubDomainName;primarykey"`
	DnsType       uint16    `json:"DnsType" gorm:"column:DnsType"`
	TargetAddr    string    `json:"TargetAddr" gorm:"column:TargetAddr"`
	TTL           uint32    `json:"TTL" gorm:"column:TTL"`
	NeedLog       bool      `json:"NeedLog" gorm:"column:NeedLog"`
	CreateTime    time.Time `json:"CreateTime" gorm:"column:CreateTime"`
	LastUpdate    time.Time `json:"LastUpdate" gorm:"column:LastUpdate"`
}

func (DomainDns) TableName() string {
	return "t_domain_dns"
}
