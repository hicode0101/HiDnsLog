package constants

import (
	"fmt"
	"strconv"
)

type LogType int

// 0:系统日志,1:登录日志,2:操作日志,3:登录失败
const (
	Sys = iota
	Login
	UserOperation
	LoginFailed
)

var LogTypeToString = map[int]string{
	Sys:           "Sys",
	Login:         "Login",
	UserOperation: "UserOperation",
	LoginFailed:   "LoginFailed",
}

func (_self LogType) String() string {
	if t1, ok := LogTypeToString[int(_self)]; ok {
		return t1
	}
	//未知类型
	return "TYPE" + strconv.Itoa(int(_self))
}

func how_to_use() {
	getName := LogType(1).String()
	fmt.Println(getName)
	getName2 := LogType(UserOperation).String()
	fmt.Println(getName2)
	//
	getObj := LogType(1)
	fmt.Println(getObj)
}
