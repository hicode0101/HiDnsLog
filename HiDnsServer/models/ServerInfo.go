package models

// 系统资源信息结构体
type ServerInfo struct {
	CPUUsage    float64 `json:"CPUUsage"`
	CPUCore     int     `json:"CPUCore"`
	CPUSpeed    float64 `json:"CPUSpeed"`
	CPUName     string  `json:"CPUName"`
	MemUsage    float64 `json:"MemUsage"`
	MemUsed     string  `json:"MemUsed"`
	MemTotal    string  `json:"MemTotal"`
	DiskUsage   float64 `json:"DiskUsage"`
	DiskUsed    string  `json:"DiskUsed"`
	DiskTotal   string  `json:"DiskTotal"`
	SwapUsage   float64 `json:"SwapUsage"`
	SwapUsed    string  `json:"SwapUsed"`
	SwapTotal   string  `json:"SwapTotal"`
	CurrentTime string  `json:"CurrentTime"`
}
