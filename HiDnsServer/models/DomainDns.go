package models

import "time"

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
