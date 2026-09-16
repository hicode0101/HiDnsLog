package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"fmt"
	"time"

	"gorm.io/gorm/clause"
)

type DbDnsServices struct {
}

func (_self *DbDnsServices) SaveDomainDns(domainDns *models.DomainDns) {

	//存储 key 统一归一化（小写+尾点），与查询侧 GetDomainDnsKeyName 保持一致
	domainDns.SubDomainName = NormalizeDnsDomainName(domainDns.SubDomainName)

	domainDns.CreateTime = time.Now()
	domainDns.LastUpdate = time.Now()

	AppOrm.Create(domainDns)
}

func (_self *DbDnsServices) AutoUpdateByDomainDns(domainDns *models.DomainDns) *models.DomainDns {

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

func (_self *DbDnsServices) GetDomainDnsByName(subDomainName string) *models.DomainDns {
	entity := new(models.DomainDns)
	result := AppOrm.Take(entity, "SubDomainName = ?", NormalizeDnsDomainName(subDomainName))
	if result.Error != nil {
		//logger.Error("AppOrm Error", result.Error)
		return nil
	}
	return entity
}

func (_self *DbDnsServices) GetDomainDns(subDomainName string, dnsType uint16) *models.DomainDns {
	entity := new(models.DomainDns)
	result := AppOrm.Take(entity, "SubDomainName = ? and DnsType = ?", NormalizeDnsDomainName(subDomainName), dnsType)
	if result.Error != nil {
		//logger.Error("AppOrm Error", result.Error)
		return nil
	}
	return entity
}

func (_self *DbDnsServices) DelDomainDns(subDomainName string) bool {
	entity := new(models.DomainDns)
	result := AppOrm.Delete(entity, "SubDomainName = ?", NormalizeDnsDomainName(subDomainName))
	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
		return false
	}
	//影响行数为 0 说明目标记录不存在（含入参未命中归一化后的 key），如实上报失败
	return result.RowsAffected > 0
}

func (_self *DbDnsServices) ListDomainDnsByPage(pageParam models.PageParam, subDomainName string, dnsType int) *models.PageData {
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

func (_self *DbDnsServices) FindDomainDnsByType(dnsType uint16) []*models.DomainDns {
	var entities []*models.DomainDns

	db := AppOrm.Model(&models.DomainDns{})
	db = db.Where("DnsType = ?", dnsType)
	db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: "LastUpdate"}, Desc: true})

	db.Find(&entities)

	return entities
}

func (_self *DbDnsServices) ListAllDomainDns() []*models.DomainDns {
	var entities []*models.DomainDns

	db := AppOrm.Model(&models.DomainDns{})

	db.Find(&entities)

	return entities
}

// SaveDnsLog 立即同步落库：NeedLog 开启的域名每次查询都必须立刻写入数据库（平台核心功能），
// 不做任何去重、缓存或异步处理；
// 域名归一化后入库，保证大小写不同、是否带尾点的同一域名可被统一检索
func (_self *DbDnsServices) SaveDnsLog(domainName string, qType uint16, remoteAddr string, logDesc string) {
	log := new(models.DnsLog)
	log.DomainName = NormalizeDnsDomainName(domainName)
	log.QType = qType
	log.RemoteAddr = remoteAddr
	log.LocationInfo = ""
	log.LogDesc = logDesc
	log.LogTime = time.Now()

	if err := AppOrm.Create(log).Error; err != nil {
		logger.DnsError("SaveDnsLog error", err)
	}
}

func (_self *DbDnsServices) DelDnsLog(domainName string) bool {
	entity := new(models.DnsLog)
	result := AppOrm.Delete(entity, "DomainName like ?", fmt.Sprint("%", domainName, "%"))

	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
		return false
	}
	return true
}

func (_self *DbDnsServices) ClearAllDnsLog() bool {
	//
	result := AppOrm.Exec("DELETE FROM t_dns_log")
	if result.Error != nil {
		logger.Error("AppOrm Error", result.Error)
		return false
	}
	return true
}

func (_self *DbDnsServices) CountDnsLog() int64 {
	//
	db := AppOrm.Model(&models.DnsLog{})
	var totalRows int64
	db.Count(&totalRows)

	return totalRows
}

func (_self *DbDnsServices) ListDnsLogByTop(domainName string, topN int) []*models.DnsLog {
	var entities []*models.DnsLog

	db := AppOrm.Model(&models.DnsLog{})

	//入库时域名已归一化，查询条件同样归一化
	db = db.Where("DomainName = ?", NormalizeDnsDomainName(domainName))

	db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: "LogId"}, Desc: true})
	db.Limit(topN).Offset(0).Find(&entities)

	return entities

}

func (_self *DbDnsServices) ListDnsLogByPage(pageParam models.PageParam, domainName string) *models.PageData {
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
