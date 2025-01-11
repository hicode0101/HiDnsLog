package models

import "time"

type DomainDns struct {
	DnsId         int64     `json:"DnsId" gorm:"column:DnsId;primarykey;autoIncrement;unique;comment:DnsId"`
	SubDomainName string    `json:"SubDomainName" gorm:"column:SubDomainName"`
	DnsType       uint16    `json:"DnsType" gorm:"column:DnsType"`
	DomainName    string    `json:"DomainName" gorm:"column:DomainName"`
	TargetAddr    string    `json:"TargetAddr" gorm:"column:TargetAddr"`
	TTL           uint32    `json:"TTL" gorm:"column:TTL"`
	CreateTime    time.Time `json:"CreateTime" gorm:"column:CreateTime"`
	LastUpdate    time.Time `json:"LastUpdate" gorm:"column:LastUpdate"`
}

func (DomainDns) TableName() string {
	return "t_domain_dns"
}
