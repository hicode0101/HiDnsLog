package models

type Config struct {
	AppName         string       `json:"AppName"`
	ServiceName     string       `json:"ServiceName"`
	DnsServerAddr   string       `json:"DnsServerAddr"`
	WebServerAddr   string       `json:"WebServerAddr"`
	MyNS            []string     `json:"MyNS"`
	KeyLen          int          `json:"KeyLen"`
	ApiKey          string       `json:"ApiKey"`
	ConsoleDebugLog bool         `json:"ConsoleDebugLog"`
	NeedDnsForward  bool         `json:"NeedDnsForward"`
	DnsForwardTo    []*DnsServer `json:"DnsForwardTo"`
	DnsForwardCache bool         `json:"DnsForwardCache"`
}

type DnsServer struct {
	DnsServer string `json:"DnsServer"`
	DnsPort   string `json:"DnsPort"`
}
