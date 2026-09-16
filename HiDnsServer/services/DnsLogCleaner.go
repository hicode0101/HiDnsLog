package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"sync"
	"time"
)

var dnsLogCleanerOnce sync.Once

// startDnsLogCleaner 启动日志定期清理：删除超过保留期的 t_dns_log / t_sys_log，
// 防止日志表无限膨胀拖垮 SQLite 与控制台分页查询
func startDnsLogCleaner() {
	dnsLogCleanerOnce.Do(func() {
		go func() {
			for {
				cleanExpiredLogs()
				time.Sleep(6 * time.Hour)
			}
		}()
	})
}

func cleanExpiredLogs() {
	if AppOrm == nil {
		return
	}

	days := 0
	if ConfigS != nil {
		days = ConfigS.LogRetentionDays
	}
	if days <= 0 {
		//未配置时默认保留 30 天
		days = 30
	}

	cutoff := time.Now().AddDate(0, 0, -days)

	if err := AppOrm.Where("LogTime < ?", cutoff).Delete(&models.DnsLog{}).Error; err != nil {
		logger.Error("clean t_dns_log error", err)
	}
	if err := AppOrm.Where("LogTime < ?", cutoff).Delete(&models.SysLog{}).Error; err != nil {
		logger.Error("clean t_sys_log error", err)
	}
}
