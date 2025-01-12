package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"fmt"
	"github.com/muesli/cache2go"
	//"gorm.io/driver/sqlite"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"os"
)

var (
	ConfigS  *models.Config
	MemCache *cache2go.CacheTable
	AppOrm   *gorm.DB

	DbServicesS *DbServices
)

func init() {
	logger.Debug("services init")

	MemCache = cache2go.Cache("appCache")

	loadConfig()

	loadOrm()

}

func loadConfig() {
	//加载配置文件
	workPath, _ := os.Getwd()

	configData, configErr := os.ReadFile(fmt.Sprint(workPath, "/config.json"))
	if configErr != nil {
		logger.Error("Read config File err:", configErr)
		return
	}

	ConfigS = new(models.Config)
	utils.Json.FromJson(configData, ConfigS)
	//fmt.Println(AppConfigS.AppName)
}

func ReLoadConfig() {
	loadConfig()
	logger.Debug(utils.Json.ToPrettyJsonString(ConfigS))
}

func loadOrm() {
	var err error
	AppOrm, err = gorm.Open(sqlite.Open("./data/data.db"), &gorm.Config{})

	if err != nil {
		logger.Error("loadOrm error", err)
		return
	}

	AppOrm.AutoMigrate(&models.SysUser{}, &models.SysLog{}, &models.DomainDns{}, &models.DnsLog{})

}
