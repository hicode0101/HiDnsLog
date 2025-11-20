package services

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"fmt"
	"time"

	"gorm.io/gorm/clause"
)

type DbSysServices struct {
}

func (_self *DbSysServices) SystemLog(logDesc string) {
	_self.SysLog(0, "", 0, "", logDesc)
}

func (_self *DbSysServices) SysLog(userId int64, userName string, logType constants.LogType, ip string, logDesc string) {
	//0:系统日志,1:登录日志,2:操作日志
	log := new(models.SysLog)
	log.UserId = userId
	log.UserName = userName
	log.IpAddr = ip
	log.LogDesc = logDesc
	log.LogTime = time.Now()
	log.LogType = int(logType)

	AppOrm.Create(log)
}

func (_self *DbSysServices) ListSysLogByPage(pageParam models.PageParam, logDesc string, logType int) *models.PageData {
	var entities []*models.SysLog

	db := AppOrm.Model(&models.SysLog{})

	if len(logDesc) > 0 {
		db = db.Where("LogDesc like ?", fmt.Sprint("%", logDesc, "%"))
	}

	if logType >= 0 {
		db = db.Where("LogType = ?", logType)
	}

	var totalRows int64
	db.Count(&totalRows)

	pages := utils.Match.Pages(totalRows, int64(pageParam.PSize))

	//db.Order("signedTime desc")
	if len(pageParam.Sort) > 0 {
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: pageParam.Sort}, Desc: pageParam.Direction == "DESC"})
	}

	db.Limit(pageParam.PSize).Offset((pageParam.PIndex - 1) * pageParam.PSize).Find(&entities)

	return &models.PageData{PIndex: pageParam.PIndex, PSize: pageParam.PSize, TotalRows: totalRows, Pages: pages, Data: entities}

}

func (_self *DbSysServices) ListSysUserByPage(pageParam models.PageParam, userName string, nickName string, status int) *models.PageData {
	var entities []*models.SysUser

	db := AppOrm.Model(&models.SysUser{})

	if len(userName) > 0 {
		db = db.Where("UserName like ?", fmt.Sprint("%", userName, "%"))
	}

	if len(nickName) > 0 {
		db = db.Where("NickName like ?", fmt.Sprint("%", nickName, "%"))
	}

	if status >= 0 {
		db = db.Where("Status = ?", status)
	}

	var totalRows int64
	db.Count(&totalRows)

	pages := utils.Match.Pages(totalRows, int64(pageParam.PSize))

	//db.Order("signedTime desc")
	if len(pageParam.Sort) > 0 {
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: pageParam.Sort}, Desc: pageParam.Direction == "DESC"})
	}

	db.Limit(pageParam.PSize).Offset((pageParam.PIndex - 1) * pageParam.PSize).Find(&entities)

	return &models.PageData{PIndex: pageParam.PIndex, PSize: pageParam.PSize, TotalRows: totalRows, Pages: pages, Data: entities}

}

func (_self *DbSysServices) GetSysUserByUserName(userName string) *models.SysUser {
	sysUser := new(models.SysUser)
	result := AppOrm.Take(sysUser, "UserName = ?", userName)
	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
	}
	return sysUser
}

func (_self *DbSysServices) CountSuperUser() int64 {
	var count int64
	AppOrm.Model(&models.SysUser{}).Where("SuperUser = ?", true).Count(&count)
	return count
}

func (_self *DbSysServices) ChangePwdByUserName(userName, newPassword string) error {

	result := AppOrm.Model(&models.SysUser{}).Where("UserName = ?", userName).Update("PassWord", newPassword)

	return result.Error
}
