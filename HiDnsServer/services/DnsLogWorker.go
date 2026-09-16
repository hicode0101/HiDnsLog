package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"sync"
	"time"
)

// dnsLogTask DNS 回连日志的待落库任务
type dnsLogTask struct {
	DomainName string
	QType      uint16
	RemoteAddr string
	LogDesc    string
	LogTime    time.Time
}

func (t *dnsLogTask) toModel() *models.DnsLog {
	log := new(models.DnsLog)
	log.DomainName = t.DomainName
	log.QType = t.QType
	log.RemoteAddr = t.RemoteAddr
	log.LocationInfo = ""
	log.LogDesc = t.LogDesc
	log.LogTime = t.LogTime
	return log
}

const (
	dnsLogQueueSize  = 4096
	dnsLogBatchSize  = 200
	dnsLogFlushDelay = 2 * time.Second
)

var (
	dnsLogQueue       = make(chan *dnsLogTask, dnsLogQueueSize)
	dnsLogWorkerOnce  sync.Once
	dnsLogCleanerOnce sync.Once
	//日志去重缓存：key 为 归一化域名|来源IP
	dnsLogDedupCache = newTTLCache[struct{}](8192)
)

// saveDnsLogSync 同步落库，仅作为队列满时的降级路径
func saveDnsLogSync(task *dnsLogTask) {
	if err := AppOrm.Create(task.toModel()).Error; err != nil {
		logger.DnsError("SaveDnsLog sync error", err)
	}
}

// startDnsLogWorker 启动单 goroutine 批量落库 worker，
// 避免 DNS 应答热路径同步写 SQLite 造成锁竞争拖慢解析
func startDnsLogWorker() {
	dnsLogWorkerOnce.Do(func() {
		go func() {
			batch := make([]*models.DnsLog, 0, dnsLogBatchSize)

			flush := func() {
				if len(batch) == 0 {
					return
				}
				if err := AppOrm.CreateInBatches(batch, dnsLogBatchSize).Error; err != nil {
					logger.DnsError("SaveDnsLog batch error", err)
				}
				batch = batch[:0]
			}

			for {
				select {
				case task := <-dnsLogQueue:
					batch = append(batch, task.toModel())
					if len(batch) >= dnsLogBatchSize {
						flush()
					}
				case <-time.After(dnsLogFlushDelay):
					flush()
				}
			}
		}()
	})
}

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
