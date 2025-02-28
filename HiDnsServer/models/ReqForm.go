package models

type PageForm struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type FindDnsLogsForm struct {
	PageForm
	Domain string `json:"domain"`
}

type FindDDomainForm struct {
	PageForm
	Domain string `json:"domain"`
}
