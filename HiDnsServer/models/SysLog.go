package models

import (
	"gorm.io/gorm"
	"time"
)

type SysLog struct {
	gorm.Model
	UserId   int64     `json:"UserId" gorm:"column:UserId"`
	UserName string    `json:"UserName" gorm:"column:UserName"`
	LogType  int       `json:"LogType" gorm:"column:LogType"`
	IpAddr   string    `json:"IpAddr" gorm:"column:IpAddr"`
	LogDesc  string    `json:"LogDesc" gorm:"column:LogDesc"`
	LogTime  time.Time `json:"LogTime" gorm:"column:LogTime"`
}

func (SysLog) TableName() string {
	return "t_sys_log"
}
