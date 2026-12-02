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
	//登录验证码会话 id 与用户输入（CaptchaEnabled 开启时必传）
	CaptchaId   string `json:"captchaId"`
	CaptchaCode string `json:"captchaCode"`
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
	LogIds []int64 `json:"logIds"`
}

type FindDomainReq struct {
	PageForm
	Domain  string `json:"domain"`
	DnsType int    `json:"dnsType"`
	//是否记录日志筛选：nil 不过滤，true/false 按值过滤
	NeedLog *bool `json:"needLog"`
	//排序列与方向：列名由控制器白名单校验
	SortField string `json:"sortField"`
	SortOrder string `json:"sortOrder"`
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

// ChangeKeyLenReq 修改 ApiKey 长度（仅作用于下次重新生成的 ApiKey）
type ChangeKeyLenReq struct {
	KeyLen int `json:"KeyLen"`
}

// ChangeMyNSReq 修改本机权威 NS 列表（空列表合法：NS 查询将回 NOTIMPL）
type ChangeMyNSReq struct {
	MyNS []string `json:"MyNS"`
}

// ChangeDnsForwardToReq 修改上游 DNS 服务器列表（空列表合法：转发查询将回 SERVFAIL）
type ChangeDnsForwardToReq struct {
	DnsForwardTo []*DnsUpstream `json:"DnsForwardTo"`
}

type FindKeyWordReq struct {
	PageForm
	KeyWord string `json:"keyWord"`
}

// ChangeCaptchaSettingsReq 登录验证码设置：开关 + 类型（alpha 数字+字母 / chinese 中文）
type ChangeCaptchaSettingsReq struct {
	CaptchaEnabled bool   `json:"captchaEnabled"`
	CaptchaType    string `json:"captchaType"`
}

// PreviewCaptchaReq 验证码效果预览请求：按指定类型即时出图（仅预览，保存设置前不影响登录页）
type PreviewCaptchaReq struct {
	CaptchaType string `json:"captchaType"`
}

// ---------- HTTP 捕获模块（站点管理 + 请求日志） ----------

type FindHttpSitesReq struct {
	PageForm
	Host string `json:"host"`
}

type DelHttpSiteReq struct {
	SiteId int64 `json:"SiteId"`
}

type FindHttpLogsReq struct {
	PageForm
	Host string `json:"host"`
}

type DelHttpLogReq struct {
	LogIds []int64 `json:"logIds"`
}

// HttpSettingsReq HTTP 捕获模块设置：两个监听地址（模块开关走 start/stop 接口）
type HttpSettingsReq struct {
	HttpCaptureAddr      string `json:"HttpCaptureAddr"`
	HttpCaptureHttpsAddr string `json:"HttpCaptureHttpsAddr"`
}

// SaveSysUserReq 新增/编辑系统用户表单：UserId 为 0 表示新增；
// 编辑时 PassWord 留空表示不修改密码，超级管理员不可经此接口编辑（保护唯一超管）
type SaveSysUserReq struct {
	UserId   int64  `json:"UserId"`
	UserName string `json:"UserName"`
	NickName string `json:"NickName"`
	PassWord string `json:"PassWord"`
}

type DelSysUserReq struct {
	UserId int64 `json:"UserId"`
}

// ChangeSysUserStatusReq 启用/禁用用户：Status 0 禁用 1 启用（超级管理员不可禁用）
type ChangeSysUserStatusReq struct {
	UserId int64 `json:"UserId"`
	Status int   `json:"Status"`
}

// LoginFail 登录失败锁定信息（缓存在 go-cache，TTL 自动过期）。
// FailCount 达到阈值后 LockedUntil 起锁定作用，比旧版手工计算时间差更可靠
type LoginFail struct {
	FailCount   int       `json:"FailCount"`
	LastFail    time.Time `json:"LastFail"`
	Ip          string    `json:"Ip"`
	LockedUntil time.Time `json:"LockedUntil"`
}
