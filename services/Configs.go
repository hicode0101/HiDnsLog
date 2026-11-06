package services

import (
	"HiDnsLog/models"
	"os"
	"path/filepath"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// resolveDataPath 定位数据文件：优先当前工作目录，找不到时尝试上一级目录
// （兼容 go test 以包目录为工作目录、而 config.json/data 在项目根目录的场景）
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

// WebDistDir 前后端分离模式下前端构建产物目录检测（web-src/dist）。
// 存在 index.html 时返回其所在目录；返回空串表示单体模式（SSR 欢迎页）
func WebDistDir() string {
	distIndex := resolveDataPath(filepath.Join("web-src", "dist", "index.html"))
	if info, statErr := os.Stat(distIndex); statErr == nil && !info.IsDir() {
		return filepath.Dir(distIndex)
	}
	return ""
}

// LoadConfig 加载 config.json，失败快速失败（panic），
// 控制台/数据库/缓存等服务都依赖配置，配置缺失时继续运行没有意义
func LoadConfig() {
	configPath := resolveDataPath("config.json")
	logger.Debug("Config Path：", configPath)
	configData, configErr := os.ReadFile(configPath)
	if configErr != nil {
		logger.Error("Read config file error: ", configErr)
		panic(configErr)
	}

	ConfigS = new(models.Config)
	if err := utils.Json.FromJson(configData, ConfigS); err != nil {
		logger.Error("Parse config file error: ", err)
		panic(err)
	}
}

// StoresConfig 回写 config.json（pretty json）
func StoresConfig() {
	jsonStrs, err := utils.Json.ToPrettyJson(ConfigS)
	if err != nil {
		logger.Error("ToPrettyJson config error: ", err)
		return
	}

	if err := os.WriteFile(resolveDataPath("config.json"), jsonStrs, os.ModePerm); err != nil {
		logger.Error("Write config file error: ", err)
	}
}

// ReLoadConfig 热重载配置
func ReLoadConfig() {
	LoadConfig()
	logger.Debug(utils.Json.ToPrettyJsonString(ConfigS))
}
