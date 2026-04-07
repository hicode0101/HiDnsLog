package models

import "time"

type HttpRule struct {
	Id            int64     `json:"Id" gorm:"column:Id;primarykey;autoIncrement;unique;comment:Id"`
	SubDomainName string    `json:"SubDomainName" gorm:"column:SubDomainName"`
	RedirectType  int       `json:"RedirectType" gorm:"column:RedirectType;"`
	TargetUrl     string    `json:"TargetUrl" gorm:"column:TargetUrl"`
	Status        int       `json:"Status" gorm:"column:Status;"`
	CreateTime    time.Time `json:"CreateTime" gorm:"column:CreateTime"`
	LastUpdate    time.Time `json:"LastUpdate" gorm:"column:LastUpdate"`
}

func (HttpRule) TableName() string {
	return "t_http_rule"
}
