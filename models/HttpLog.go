package models

import "time"

// HttpLog HTTP 请求日志（t_http_log）：
// HTTP 捕获模块每个命中请求一条（NeedLog 站点），先落库再经 WS 广播，
// 与 DNS 解析日志（t_dns_log）同一套「落库 + 实时推送」语义
type HttpLog struct {
	LogId    int64  `json:"LogId" gorm:"column:LogId;primarykey;autoIncrement"`
	HostName string `json:"HostName" gorm:"column:HostName;size:255;index"`
	Method   string `json:"Method" gorm:"column:Method"`
	Path     string `json:"Path" gorm:"column:Path"`
	Proto    string `json:"Proto" gorm:"column:Proto"`
	//ListenType 请求进入的监听：HTTP / HTTPS（按 r.TLS 判定；历史数据为空串，前端展示 -）
	ListenType string    `json:"ListenType" gorm:"column:ListenType"`
	RemoteAddr string    `json:"RemoteAddr" gorm:"column:RemoteAddr"`
	UserAgent  string    `json:"UserAgent" gorm:"column:UserAgent"`
	StatusCode int       `json:"StatusCode" gorm:"column:StatusCode"`
	LogTime    time.Time `json:"LogTime" gorm:"column:LogTime;index"`
}

func (HttpLog) TableName() string { return "t_http_log" }
