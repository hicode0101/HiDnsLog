package models

type Config struct {
	AppName      string `json:"AppName"`
	ServiceName  string `json:"ServiceName"`
	ServerAddr   string `json:"ServerAddr"`
	ConsoleAddr  string `json:"ConsoleAddr"`
	CacheForward bool   `json:"CacheForward"`
}
