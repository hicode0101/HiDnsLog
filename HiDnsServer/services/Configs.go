package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"os"
	"path/filepath"
)

// resolveDataPath 定位数据文件：优先当前工作目录，找不到时尝试上一级目录
//（兼容 go test 以包目录为工作目录、而 config.json/data 在项目根目录的场景）
func resolveDataPath(name string) string {
	if _, err := os.Stat(name); err == nil {
		return name
	}
	parent := filepath.Join("..", name)
	if _, err := os.Stat(parent); err == nil {
		return parent
	}
	return name
}

func LoadConfig() {
	//加载配置文件
	configPath := resolveDataPath("config.json")
	logger.Debug("Config Path：", configPath)
	configData, configErr := os.ReadFile(configPath)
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

func StoresConfig() {
	//保存配置文件
	jsonStrs, err := utils.Json.ToPrettyJson(ConfigS)
	if err != nil {
		logger.Error("ToPrettyJson config File err:", err)
		return
	}

	err = os.WriteFile(resolveDataPath("config.json"), jsonStrs, os.ModePerm)
	if err != nil {
		logger.Error("Write config File err:", err)
		return
	}

}

func ReLoadConfig() {
	LoadConfig()
	logger.Debug(utils.Json.ToPrettyJsonString(ConfigS))
}
