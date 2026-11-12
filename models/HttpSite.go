package models

import "time"

// HttpSite HTTP/HTTPS 站点配置（t_http_site）：
// HTTP 捕获模块的站点数据源（v2 起由 http.json 静态文件改为后台管理 + 数据库存储）。
// HostName 支持三种形态：精确域名（example.com）、泛主机头（*.example.com）、
// <default> 兜底站点；唯一性约束为 (ListenType, HostName)——同一主机头可同时
// 存在于 HTTP 与 HTTPS 两个监听上
type HttpSite struct {
	SiteId     int64  `json:"SiteId" gorm:"column:SiteId;primarykey;autoIncrement"`
	HostName   string `json:"HostName" gorm:"column:HostName;size:255;uniqueIndex:uk_listen_host"`
	ListenType string `json:"ListenType" gorm:"column:ListenType;size:16;uniqueIndex:uk_listen_host"` //HTTP / HTTPS
	SType      string `json:"SType" gorm:"column:SType"`                                              //static / text / redirect
	//三种站点形态互斥，按 SType 取对应配置（JSON 序列化存列）
	Static   *StaticConfig   `json:"Static" gorm:"column:Static;serializer:json"`
	Text     *TextConfig     `json:"Text" gorm:"column:Text;serializer:json"`
	Redirect *RedirectConfig `json:"Redirect" gorm:"column:Redirect;serializer:json"`
	//HTTPS 站点证书（相对 sslcert 主目录的路径，在线选择/加载都限定在该目录内），
	//两者均为必填（保存时校验成对填写与文件存在）；SNI 未命中时由 sslcert/default.crt|key 兜底
	CertFile string `json:"CertFile" gorm:"column:CertFile"`
	KeyFile  string `json:"KeyFile" gorm:"column:KeyFile"`
	//是否记录该站点的请求日志（同 DNS 域名的 NeedLog 语义）
	NeedLog bool `json:"NeedLog" gorm:"column:NeedLog"`
	//是否启用：禁用的站点不参与路由匹配
	Enabled bool `json:"Enabled" gorm:"column:Enabled"`

	CreateTime time.Time `json:"CreateTime" gorm:"column:CreateTime"`
	LastUpdate time.Time `json:"LastUpdate" gorm:"column:LastUpdate"`
}

func (HttpSite) TableName() string { return "t_http_site" }

// CertFileNode 证书在线选择树的节点：
// Path 为相对 sslcert 主目录的路径（统一 / 分隔），前端选中后直接写入站点 CertFile/KeyFile
type CertFileNode struct {
	Name     string          `json:"Name"`
	Path     string          `json:"Path"`
	IsDir    bool            `json:"IsDir"`
	Children []*CertFileNode `json:"Children,omitempty"`
}

// ---------- 站点形态配置（原 http.json 结构，v2 起作为 HttpSite 的 JSON 列存储） ----------

// StaticConfig 静态目录站点
type StaticConfig struct {
	WebRoot     string `json:"WebRoot"`
	DefaultPage string `json:"DefaultPage"`
	ListDir     bool   `json:"ListDir"`
}

// TextConfig 固定文本应答站点
type TextConfig struct {
	TextContent string `json:"TextContent"`
	ContentType string `json:"ContentType"`
	StatusCode  int    `json:"StatusCode"`
}

// RedirectConfig 跳转站点
type RedirectConfig struct {
	TargetUrl     string `json:"TargetUrl"`
	RedirectCode  int    `json:"RedirectCode"`
	PreservePath  bool   `json:"PreservePath"`
	PreserveQuery bool   `json:"PreserveQuery"`
}
