package models

import "time"

type LoginInfo struct {
	UserId   int64
	UserName string
	NickName string
}

type LoginFail struct {
	FailCount int
	FailTime  time.Time
	Geoip     string
}
