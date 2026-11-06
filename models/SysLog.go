package models

import "time"

// SysLog 系统操作日志（t_sys_log）
type SysLog struct {
	LogId    int64     `json:"LogId" gorm:"column:LogId;primarykey;autoIncrement"`
	UserId   int64     `json:"UserId" gorm:"column:UserId"`
	UserName string    `json:"UserName" gorm:"column:UserName"`
	LogType  int       `json:"LogType" gorm:"column:LogType;index"`
	IpAddr   string    `json:"IpAddr" gorm:"column:IpAddr"`
	LogDesc  string    `json:"LogDesc" gorm:"column:LogDesc"`
	LogTime  time.Time `json:"LogTime" gorm:"column:LogTime;index"`
}

func (SysLog) TableName() string {
	return "t_sys_log"
}

// LogType 日志类型：0系统 1登录 2操作 3登录失败
const (
	LogTypeSys = iota
	LogTypeLogin
	LogTypeUserOperation
	LogTypeLoginFailed
)
