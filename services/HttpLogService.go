package services

import (
	"time"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
	"gorm.io/gorm/clause"
)

// HttpLogService HTTP 请求日志服务：
// NeedLog 站点的每次命中请求先同步落库（与 DNS 日志同一语义，宁慢勿丢），
// 写成功后立即经 LogHubS 广播给所有 WebSocket 客户端，实现实时刷新
type HttpLogService struct {
}

// Save 立即同步落库并广播：不做去重、缓存或异步处理。
// listenType 记录请求进入的监听（HTTP / HTTPS，调用方按 r.TLS 判定）
func (_self *HttpLogService) Save(hostName string, method string, path string, proto string, listenType string, remoteAddr string, userAgent string, statusCode int) *models.HttpLog {
	httpLog := &models.HttpLog{
		HostName:   NormalizeHttpHostName(hostName),
		Method:     method,
		Path:       path,
		Proto:      proto,
		ListenType: listenType,
		RemoteAddr: remoteAddr,
		UserAgent:  userAgent,
		StatusCode: statusCode,
		LogTime:    time.Now(),
	}

	if err := DbS.ORM().Create(httpLog).Error; err != nil {
		logger.Error("SaveHttpLog error: ", err)
		return nil
	}

	//落库成功后实时推送给前端（WS 在线客户端）
	LogHubS.BroadcastHttpLog(httpLog)

	return httpLog
}

// ListByPage 分页查询请求日志（host 关键字 like 筛选）
func (_self *HttpLogService) ListByPage(pageParam models.PageParam, host string) *models.PageData {
	var entities []*models.HttpLog

	db := DbS.ORM().Model(&models.HttpLog{})
	if len(host) > 0 {
		db = db.Where("HostName like ?", "%"+host+"%")
	}

	return pageQuery(db, pageParam, "LogTime", &entities)
}

// DeleteByIds 按日志ID批量删除（列表勾选删除场景；空列表直接返回）
func (_self *HttpLogService) DeleteByIds(logIds []int64) (int64, error) {
	if len(logIds) == 0 {
		return 0, nil
	}

	result := DbS.ORM().Where("LogId IN ?", logIds).Delete(&models.HttpLog{})
	return result.RowsAffected, result.Error
}

// ClearAll 清空全部请求日志
func (_self *HttpLogService) ClearAll() error {
	return DbS.ORM().Exec("DELETE FROM t_http_log").Error
}

// Count 统计请求日志总数
func (_self *HttpLogService) Count() int64 {
	var totalRows int64
	DbS.ORM().Model(&models.HttpLog{}).Count(&totalRows)
	return totalRows
}

// Latest 最近 N 条日志（WS 客户端接入时的快照数据源）
func (_self *HttpLogService) Latest(n int) []*models.HttpLog {
	var entities []*models.HttpLog
	DbS.ORM().Model(&models.HttpLog{}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "LogId"}, Desc: true}).
		Limit(n).Find(&entities)

	//反转为时间正序，前端按序追加展示
	for i, j := 0, len(entities)-1; i < j; i, j = i+1, j-1 {
		entities[i], entities[j] = entities[j], entities[i]
	}
	return entities
}
