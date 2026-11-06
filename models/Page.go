package models

import "time"

// PageParam 分页查询参数
type PageParam struct {
	PIndex int
	PSize  int
	//要排序的字段名
	Sort string
	//ASC 或 DESC
	Direction string
}

// PageData 分页响应数据
type PageData struct {
	PIndex    int         `json:"PIndex"`
	PSize     int         `json:"PSize"`
	TotalRows int64       `json:"TotalRows"`
	Pages     int64       `json:"Pages"`
	Data      interface{} `json:"Data"`
}

// ---------- 控制台请求表单 ----------

type PageForm struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type LoginReq struct {
	UserName string `json:"userName"`
	PassWord string `json:"passWord"`
}

type LogoutReq struct {
	Token string `json:"token"`
}

type ChangePwdReq struct {
	CurrPassword string `json:"currPassword"`
	NewPassword  string `json:"newPassword"`
}

type FindDnsLogsReq struct {
	PageForm
	Domain string `json:"domain"`
}

type DelDnsLogReq struct {
	DomainNameKeyWord string `json:"domainNameKeyWord"`
}

type FindDomainReq struct {
	PageForm
	Domain  string `json:"domain"`
	DnsType int    `json:"dnsType"`
}

type DelDomainReq struct {
	SubDomainName string `json:"subDomainName"`
}

type ChangeDnsForwardReq struct {
	NeedDnsForward bool `json:"needDnsForward"`
}

type ChangeDebugLogReq struct {
	ConsoleDebugLog bool `json:"consoleDebugLog"`
}

type FindKeyWordReq struct {
	PageForm
	KeyWord string `json:"keyWord"`
}

// LoginFail 登录失败锁定信息（缓存在 go-cache，TTL 自动过期）。
// FailCount 达到阈值后 LockedUntil 起锁定作用，比旧版手工计算时间差更可靠
type LoginFail struct {
	FailCount   int       `json:"FailCount"`
	LastFail    time.Time `json:"LastFail"`
	Ip          string    `json:"Ip"`
	LockedUntil time.Time `json:"LockedUntil"`
}
