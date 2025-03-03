package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"github.com/muesli/cache2go"
	//"gorm.io/driver/sqlite"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var (
	ConfigS  *models.Config
	MemCache *cache2go.CacheTable
	AppOrm   *gorm.DB

	DbServicesS *DbServices
	JwtAuthS    *JwtAuthServices

	DnsServerS *DnsServer
)

func init() {
	logger.Debug("services init")

	MemCache = cache2go.Cache("appCache")

	loadConfig()

	loadOrm()

	DbServicesS = new(DbServices)
	JwtAuthS = new(JwtAuthServices)

	loadJwt()

	DnsServerS = &DnsServer{BindAddr: ConfigS.DnsServerAddr}
}

func loadOrm() {
	var err error
	AppOrm, err = gorm.Open(sqlite.Open("./data/hidns.db"), &gorm.Config{})

	if err != nil {
		logger.Error("loadOrm error", err)
		return
	}

	AppOrm.AutoMigrate(&models.SysUser{}, &models.SysLog{}, &models.DomainDns{}, &models.DnsLog{})

}

func loadJwt() {

	//JWT服务，初始化
	JwtAuthS.InitReady()

}
