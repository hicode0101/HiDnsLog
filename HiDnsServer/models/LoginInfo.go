package models

import "time"

type LoginForm struct {
	UserName string
	PassWord string
}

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

type LogoutForm struct {
	Token string
}
