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

type DbServices struct {
}

func (_self *DbServices) SystemLog(logDesc string) {
	_self.SysLog(0, "", 0, "", logDesc)
}

func (_self *DbServices) SysLog(userId int64, userName string, logType constants.LogType, ip string, logDesc string) {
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

func (_self *DbServices) ListSysLogByPage(pageParam models.PageParam, logDesc string, logType int) *models.PageData {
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

func (_self *DbServices) ListSysUserByPage(pageParam models.PageParam, userName string, nickName string, status int) *models.PageData {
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

func (_self *DbServices) GetSysUserByUserName(userName string) *models.SysUser {
	sysUser := new(models.SysUser)
	result := AppOrm.Take(sysUser, "UserName = ?", userName)
	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
	}
	return sysUser
}

func (_self *DbServices) CountSuperUser() int64 {
	var count int64
	AppOrm.Model(&models.SysUser{}).Where("SuperUser = ?", true).Count(&count)
	return count
}

func (_self *DbServices) ChangePwdByUserName(userName, newPassword string) error {

	result := AppOrm.Model(&models.SysUser{}).Where("UserName = ?", userName).Update("PassWord", newPassword)

	return result.Error
}

func (_self *DbServices) SaveDomainDns(domainDns *models.DomainDns) {

	if !utils.String.EndsWith(domainDns.SubDomainName, ".") {
		domainDns.SubDomainName = domainDns.SubDomainName + "."
	}

	domainDns.CreateTime = time.Now()
	domainDns.LastUpdate = time.Now()

	AppOrm.Create(domainDns)
}

func (_self *DbServices) AutoUpdateByDomainDns(domainDns *models.DomainDns) *models.DomainDns {

	entity := _self.GetDomainDnsByName(domainDns.SubDomainName)
	if entity == nil {
		//新增
		_self.SaveDomainDns(domainDns)
	} else {
		//更新
		entity.DnsType = domainDns.DnsType
		entity.TTL = domainDns.TTL
		entity.TargetAddr = domainDns.TargetAddr
		entity.NeedLog = domainDns.NeedLog
		entity.LastUpdate = time.Now()

		AppOrm.Save(entity)
	}

	return entity
}

func (_self *DbServices) GetDomainDnsByName(subDomainName string) *models.DomainDns {
	entity := new(models.DomainDns)
	result := AppOrm.Take(entity, "SubDomainName = ?", subDomainName)
	if result.Error != nil {
		//logger.Error("AppOrm Error", result.Error)
		return nil
	}
	return entity
}

func (_self *DbServices) GetDomainDns(subDomainName string, dnsType uint16) *models.DomainDns {
	entity := new(models.DomainDns)
	result := AppOrm.Take(entity, "SubDomainName = ? and DnsType = ?", subDomainName, dnsType)
	if result.Error != nil {
		//logger.Error("AppOrm Error", result.Error)
		return nil
	}
	return entity
}

func (_self *DbServices) DelDomainDns(subDomainName string) bool {
	entity := new(models.DomainDns)
	result := AppOrm.Delete(entity, "SubDomainName = ?", subDomainName)
	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
		return false
	}
	return true
}

func (_self *DbServices) ListDomainDnsByPage(pageParam models.PageParam, subDomainName string, dnsType int) *models.PageData {
	var entities []*models.DomainDns

	db := AppOrm.Model(&models.DomainDns{})

	if len(subDomainName) > 0 {
		db = db.Where("SubDomainName like ?", fmt.Sprint("%", subDomainName, "%"))
	}

	if dnsType > 0 {
		db = db.Where("dnsType = ?", dnsType)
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

func (_self *DbServices) FindDomainDnsByType(dnsType uint16) []*models.DomainDns {
	var entities []*models.DomainDns

	db := AppOrm.Model(&models.DomainDns{})
	db = db.Where("DnsType = ?", dnsType)
	db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: "LastUpdate"}, Desc: true})

	db.Find(&entities)

	return entities
}

func (_self *DbServices) ListAllDomainDns() []*models.DomainDns {
	var entities []*models.DomainDns

	db := AppOrm.Model(&models.DomainDns{})

	db.Find(&entities)

	return entities
}

func (_self *DbServices) SaveDnsLog(domainName string, qType uint16, remoteAddr string, logDesc string) {
	//
	log := new(models.DnsLog)
	log.DomainName = domainName
	log.QType = qType
	log.RemoteAddr = remoteAddr
	log.LocationInfo = ""
	log.LogDesc = logDesc
	log.LogTime = time.Now()

	AppOrm.Create(log)
}

func (_self *DbServices) DelDnsLog(domainName string) bool {
	entity := new(models.DnsLog)
	result := AppOrm.Delete(entity, "DomainName like ?", fmt.Sprint("%", domainName, "%"))

	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
		return false
	}
	return true
}

func (_self *DbServices) ClearAllDnsLog() bool {
	//
	result := AppOrm.Exec("DELETE FROM t_dns_log")
	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
		return false
	}
	return true
}

func (_self *DbServices) CountDnsLog() int64 {
	//
	db := AppOrm.Model(&models.DnsLog{})
	var totalRows int64
	db.Count(&totalRows)

	return totalRows
}

func (_self *DbServices) ListDnsLogByTop(domainName string, topN int) []*models.DnsLog {
	var entities []*models.DnsLog

	db := AppOrm.Model(&models.DnsLog{})

	db = db.Where("DomainName = ?", domainName)

	db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: "LogId"}, Desc: true})
	db.Limit(topN).Offset(0).Find(&entities)

	return entities

}

func (_self *DbServices) ListDnsLogByPage(pageParam models.PageParam, domainName string) *models.PageData {
	var entities []*models.DnsLog

	db := AppOrm.Model(&models.DnsLog{})

	if len(domainName) > 0 {
		//db = db.Where("DomainName = ?", domainName)
		db = db.Where("DomainName like ?", fmt.Sprint("%", domainName, "%"))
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
