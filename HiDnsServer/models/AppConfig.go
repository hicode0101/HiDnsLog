package models

type Config struct {
	AppName         string `json:"AppName"`
	ServiceName     string `json:"ServiceName"`
	DnsServerAddr   string `json:"DnsServerAddr"`
	WebServerAddr   string `json:"WebServerAddr"`
	MyNS            []string `json:"MyNS"`
	KeyLen          int      `json:"KeyLen"`
	ApiKey          string   `json:"ApiKey"`
	ConsoleDebugLog bool     `json:"ConsoleDebugLog"`
	NeedDnsForward  bool     `json:"NeedDnsForward"`
	DnsForwardTo    []*DnsServer `json:"DnsForwardTo"`
	DnsForwardCache bool     `json:"DnsForwardCache"`
	//DNS 日志/系统日志保留天数，超过自动清理，<=0 时默认 30 天
	LogRetentionDays int `json:"LogRetentionDays"`
}

type DnsServer struct {
	DnsServer string `json:"DnsServer"`
	DnsPort   string `json:"DnsPort"`
}
