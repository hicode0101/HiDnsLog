package models

type Config struct {
	AppName         string       `json:"AppName"`
	ServiceName     string       `json:"ServiceName"`
	ServerAddr      string       `json:"ServerAddr"`
	ConsoleAddr     string       `json:"ConsoleAddr"`
	DnsForwardTo    []*DnsServer `json:"DnsForwardTo"`
	DnsForwardCache bool         `json:"DnsForwardCache"`
}

type DnsServer struct {
	DnsServer string `json:"DnsServer"`
	DnsPort   string `json:"DnsPort"`
}
