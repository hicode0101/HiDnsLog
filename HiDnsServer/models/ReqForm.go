package models

type PageForm struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type FindKeyWordForm struct {
	PageForm
	KeyWord string `json:"keyWord"`
}

type FindDnsLogsForm struct {
	PageForm
	Domain string `json:"domain"`
}

type FindDomainForm struct {
	PageForm
	Domain  string `json:"domain"`
	DnsType int    `json:"DnsType"`
}

type DelDomainDnsForm struct {
	SubDomainName string `json:"SubDomainName"`
}

type DelDnsLogForm struct {
	DomainNameKeyWord string `json:"DomainNameKeyWord"`
}

type ChangeDnsForwardForm struct {
	NeedDnsForward bool `json:"NeedDnsForward"`
}

type ChangeDebugLogForm struct {
	ConsoleDebugLog bool `json:"ConsoleDebugLog"`
}

type ChangePwdForm struct {
	CurrPassword string `json:"CurrPassword"`
	NewPassword  string `json:"NewPassword"`
}
