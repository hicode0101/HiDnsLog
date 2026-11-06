package services

import (
	"errors"
	"time"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
	"gorm.io/gorm/clause"
)

// DnsLogService DNS 解析日志服务：
// NeedLog 域名的每次查询先同步落库（平台核心数据，宁慢勿丢），
// 写成功后立即经 LogHubS 广播给所有 WebSocket 客户端，实现实时刷新
type DnsLogService struct {
}

// Save 立即同步落库并广播：不做去重、缓存或异步处理
// （打点日志是平台核心功能，旧版亦为同步语义，v2 保持并叠加 WS 推送）
func (_self *DnsLogService) Save(domainName string, qType uint16, remoteAddr string, logDesc string) *models.DnsLog {
	dnsLog := &models.DnsLog{
		DomainName: NormalizeDnsDomainName(domainName),
		QType:      qType,
		RemoteAddr: remoteAddr,
		LogDesc:    logDesc,
		LogTime:    time.Now(),
	}

	if err := DbS.ORM().Create(dnsLog).Error; err != nil {
		logger.Error("SaveDnsLog error: ", err)
		return nil
	}

	//落库成功后实时推送给前端（WS 在线客户端）
	LogHubS.BroadcastDnsLog(dnsLog)

	return dnsLog
}

// ListByPage 分页查询解析日志
func (_self *DnsLogService) ListByPage(pageParam models.PageParam, domainName string) *models.PageData {
	var entities []*models.DnsLog

	db := DbS.ORM().Model(&models.DnsLog{})
	if len(domainName) > 0 {
		//入库时域名已归一化，关键字大小写不影响 like 命中
		db = db.Where("DomainName like ?", "%"+domainName+"%")
	}

	return pageQuery(db, pageParam, "LogTime", &entities)
}

// ListTopByDomain 按域名取最近 N 条日志（Agent API）
func (_self *DnsLogService) ListTopByDomain(domainName string, topN int) []*models.DnsLog {
	var entities []*models.DnsLog

	//入库时域名已归一化，查询条件同样归一化
	DbS.ORM().Model(&models.DnsLog{}).
		Where("DomainName = ?", NormalizeDnsDomainName(domainName)).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "LogId"}, Desc: true}).
		Limit(topN).Offset(0).Find(&entities)

	return entities
}

// DeleteByKeyword 按域名关键字删除日志（空关键字禁止，防止误清全表）
func (_self *DnsLogService) DeleteByKeyword(domainNameKeyWord string) (int64, error) {
	if len(domainNameKeyWord) == 0 {
		return 0, errors.New("keyword is empty")
	}

	result := DbS.ORM().Where("DomainName like ?", "%"+domainNameKeyWord+"%").Delete(&models.DnsLog{})
	return result.RowsAffected, result.Error
}

// ClearAll 清空全部解析日志
func (_self *DnsLogService) ClearAll() error {
	return DbS.ORM().Exec("DELETE FROM t_dns_log").Error
}

// Count 统计解析日志总数
func (_self *DnsLogService) Count() int64 {
	var totalRows int64
	DbS.ORM().Model(&models.DnsLog{}).Count(&totalRows)
	return totalRows
}

// Latest 最近 N 条日志（WS 客户端接入时的快照数据源）
func (_self *DnsLogService) Latest(n int) []*models.DnsLog {
	var entities []*models.DnsLog
	DbS.ORM().Model(&models.DnsLog{}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "LogId"}, Desc: true}).
		Limit(n).Find(&entities)

	//反转为时间正序，前端按序追加展示
	for i, j := 0, len(entities)-1; i < j; i, j = i+1, j-1 {
		entities[i], entities[j] = entities[j], entities[i]
	}
	return entities
}
