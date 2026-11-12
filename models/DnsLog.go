package models

import "time"

// DnsLog DNS 解析日志（t_dns_log）
type DnsLog struct {
	LogId        int64     `json:"LogId" gorm:"column:LogId;primarykey;autoIncrement"`
	DomainName   string    `json:"DomainName" gorm:"column:DomainName;size:255;index"`
	QType        uint16    `json:"QType" gorm:"column:QType;index"`
	RemoteAddr   string    `json:"RemoteAddr" gorm:"column:RemoteAddr"`
	LocationInfo string    `json:"LocationInfo" gorm:"column:LocationInfo"`
	LogDesc      string    `json:"LogDesc" gorm:"column:LogDesc"`
	LogTime      time.Time `json:"LogTime" gorm:"column:LogTime;index"`
}

func (DnsLog) TableName() string {
	return "t_dns_log"
}
