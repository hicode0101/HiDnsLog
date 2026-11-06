package services

import (
	"math"
	"time"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

// SysService 系统服务：服务器资源信息采集、系统操作日志、日志定期清理
type SysService struct {
}

// GetServerInfo 采集服务器 CPU/内存/磁盘信息
func (_self *SysService) GetServerInfo() *models.ServerInfo {
	//CPU
	cpuPercent, _ := cpu.Percent(time.Second, false)
	cpuCores, _ := cpu.Counts(true)
	var cpuSpeed float64
	cpuName := "-"

	cpuInfos, _ := cpu.Info()
	if len(cpuInfos) > 0 {
		cpuSpeed = cpuInfos[0].Mhz
		cpuName = cpuInfos[0].ModelName
	}

	//内存
	memInfo, _ := mem.VirtualMemory()
	swapInfo, _ := mem.SwapMemory()

	//磁盘
	diskInfo, _ := disk.Usage("/")

	cpuUsage := 0.0
	if len(cpuPercent) > 0 {
		cpuUsage = cpuPercent[0]
	}

	return &models.ServerInfo{
		CPUUsage:    math.Round(cpuUsage*100) / 100,
		CPUCore:     cpuCores,
		CPUSpeed:    cpuSpeed,
		CPUName:     cpuName,
		MemUsage:    math.Round(memInfo.UsedPercent*100) / 100,
		MemUsed:     utils.String.FormatBytes(memInfo.Used),
		MemTotal:    utils.String.FormatBytes(memInfo.Total),
		SwapUsage:   math.Round(swapInfo.UsedPercent*100) / 100,
		SwapUsed:    utils.String.FormatBytes(swapInfo.Used),
		SwapTotal:   utils.String.FormatBytes(swapInfo.Total),
		DiskUsage:   math.Round(diskInfo.UsedPercent*100) / 100,
		DiskUsed:    utils.String.FormatBytes(diskInfo.Used),
		DiskTotal:   utils.String.FormatBytes(diskInfo.Total),
		CurrentTime: utils.Date.CurrentTime(),
	}
}

// SysLog 记录系统操作日志
func (_self *SysService) SysLog(userId int64, userName string, logType int, ip string, logDesc string) {
	DbS.SaveSysLog(userId, userName, logType, ip, logDesc)
}

// StartLogCleaner 启动日志定期清理协程：删除超过保留期的 t_dns_log / t_sys_log，
// 防止日志表无限膨胀拖垮 SQLite 与控制台分页查询
func (_self *SysService) StartLogCleaner() {
	go func() {
		for {
			DbS.CleanExpiredLogs(ConfigS.LogRetentionDays)
			time.Sleep(6 * time.Hour)
		}
	}()

	logger.Info("Log cleaner started, retention days: ", ConfigS.LogRetentionDays)
}
