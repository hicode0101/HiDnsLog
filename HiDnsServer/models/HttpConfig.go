package models

type HttpConfig struct {
	HttpModule  string       `json:"HttpModule"`
	Description string       `json:"Description"`
	WebServers  []*WebServer `json:"WebServers"`
}

type WebServer struct {
	ServerType  string        `json:"ServerType"`
	ListenAddr  string        `json:"ListenAddr"`
	RealServers []*RealServer `json:"RealServers"`
}

type RealServer struct {
	HostName string          `json:"HostName"`
	SType    string          `json:"SType"`
	Static   *StaticConfig   `json:"Static,omitempty"`
	Text     *TextConfig     `json:"Text,omitempty"`
	Redirect *RedirectConfig `json:"Redirect,omitempty"`
	CertFile string          `json:"CertFile"`
	KeyFile  string          `json:"KeyFile"`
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
