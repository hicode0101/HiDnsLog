package models

// HttpConfig HTTP 捕获模块配置（http.json）：
// 用于配合 DNS 打点搭建 HTTP(S) 响应站点，支持 静态站点 / 文本应答 / 跳转 三种形态
type HttpConfig struct {
	//"on" 时模块生效，其它值不启动
	HttpModule  string           `json:"HttpModule"`
	Description string           `json:"Description"`
	WebServers  []*HttpWebServer `json:"WebServers"`
}

type HttpWebServer struct {
	//"HTTP" 或 "HTTPS"
	ServerType  string            `json:"ServerType"`
	ListenAddr  string            `json:"ListenAddr"`
	RealServers []*HttpRealServer `json:"RealServers"`
}

type HttpRealServer struct {
	//主机头，"<default>" 表示默认站点，支持 "*.example.com" 泛主机头
	HostName string          `json:"HostName"`
	SType    string          `json:"SType"`
	Static   *StaticConfig   `json:"Static,omitempty"`
	Text     *TextConfig     `json:"Text,omitempty"`
	Redirect *RedirectConfig `json:"Redirect,omitempty"`
	//HTTPS 站点证书
	CertFile string `json:"CertFile"`
	KeyFile  string `json:"KeyFile"`
}

type StaticConfig struct {
	WebRoot     string `json:"WebRoot"`
	DefaultPage string `json:"DefaultPage"`
	ListDir     bool   `json:"ListDir"`
}

type TextConfig struct {
	TextContent string `json:"TextContent"`
	ContentType string `json:"ContentType"`
	StatusCode  int    `json:"StatusCode"`
}

type RedirectConfig struct {
	TargetUrl     string `json:"TargetUrl"`
	RedirectCode  int    `json:"RedirectCode"`
	PreservePath  bool   `json:"PreservePath"`
	PreserveQuery bool   `json:"PreserveQuery"`
}
