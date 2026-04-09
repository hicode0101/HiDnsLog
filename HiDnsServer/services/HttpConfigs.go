package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"fmt"
	"os"
)

var (
	HttpConfigS *models.HttpConfig
)

func init() {

	LoadHttpConfig()
}

func LoadHttpConfig() {
	//加载配置文件
	workPath, _ := os.Getwd()
	logger.Debug("Http Config Path：", workPath)
	configData, configErr := os.ReadFile(fmt.Sprint(workPath, "/http.json"))
	if configErr != nil {
		logger.Error("Read config File err:", configErr)
		return
	}

	//logger.Debug("Json content：", string(configData))

	HttpConfigS = new(models.HttpConfig)
	utils.Json.FromJson(configData, &HttpConfigS)

}
