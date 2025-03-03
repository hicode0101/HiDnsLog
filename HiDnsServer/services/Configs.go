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
	logger.Debug("Config Path：", workPath)
	configData, configErr := os.ReadFile(fmt.Sprint(workPath, "/config.json"))
	if configErr != nil {
		logger.Error("Read config File err:", configErr)
		return
	}

	//logger.Debug("Json content：", string(configData))

	ConfigS = new(models.Config)
	utils.Json.FromJson(configData, &ConfigS)

	//logger.Debug("ConfigS.AppName：", ConfigS.AppName)
	//logger.Debug("ConfigS.DnsServerAddr：", ConfigS.DnsServerAddr)
	//logger.Debug("ConfigS.WebServerAddr：", ConfigS.WebServerAddr)
}

func storesConfig() {
	//保存配置文件
	workPath, _ := os.Getwd()

	jsonStrs, err := utils.Json.ToPrettyJson(ConfigS)
	if err != nil {
		logger.Error("ToPrettyJson config File err:", err)
		return
	}

	err = os.WriteFile(fmt.Sprint(workPath, "/config.json"), jsonStrs, os.ModePerm)
	if err != nil {
		logger.Error("Write config File err:", err)
		return
	}

}

func ReLoadConfig() {
	loadConfig()
	logger.Debug(utils.Json.ToPrettyJsonString(ConfigS))
}
