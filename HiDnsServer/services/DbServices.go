package services

import (
	"HiDnsServer/constants"
	"HiDnsServer/models"
	"fmt"
	"time"
)

type DbServices struct {
}

func (_self *DbServices) SysStartLog(logDesc string) {
	_self.SysLog(0, "", 0, "", logDesc)
}

func (_self *DbServices) SysLog(userId int64, userName string, logType constants.LogType, ip string, logDesc string) {
	//0:系统日志,1:登录日志,2:操作日志
	fmt.Println(constants.LogType(logType).String())
	log := new(models.SysLog)
	log.UserId = userId
	log.UserName = userName
	log.IpAddr = ip
	log.LogDesc = logDesc
	log.LogTime = time.Now()
	log.LogType = int(logType)

	AppOrm.Create(log)
}
