package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"fmt"
	"os"
)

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
