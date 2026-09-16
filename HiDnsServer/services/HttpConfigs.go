package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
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
	configData, configErr := os.ReadFile(resolveDataPath("http.json"))
	if configErr != nil {
		logger.Error("Read config File err:", configErr)
		return
	}

	//logger.Debug("Json content：", string(configData))

	HttpConfigS = new(models.HttpConfig)
	utils.Json.FromJson(configData, &HttpConfigS)

}
