package services

import (
	"HiDnsLog/models"
	"errors"
	"os"
	"path/filepath"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// errInvalidKeyLen KeyLen 越界错误（合法区间 1~128）
var errInvalidKeyLen = errors.New("key length must be between 1 and 128")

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

// KeyLenMinValue KeyLen 合法下限（0 会生成空密钥，Agent 将无法认证）
const KeyLenMinValue = 1

// KeyLenMaxValue KeyLen 合法上限：ApiKey 经 URL 查询参数传递，过长会撑爆请求行
const KeyLenMaxValue = 128

// UpdateKeyLen 修改 ApiKey 长度并持久化（即时生效于下次重新生成，不影响现有 ApiKey）
func UpdateKeyLen(length int) error {
	if length < KeyLenMinValue || length > KeyLenMaxValue {
		logger.Error("UpdateKeyLen invalid: ", length)
		return errInvalidKeyLen
	}

	ConfigS.KeyLen = length
	StoresConfig()
	logger.Info("KeyLen updated: ", length)
	return nil
}

// RegenApiKey 以当前 KeyLen 安全随机生成新 ApiKey 并持久化；
// 旧 Key 立即失效（AgentApiCtrl 拦截器实时读取 ConfigS.ApiKey 比对）
func RegenApiKey() string {
	//genApiKey 内部对 <=0 有 16 兜底，正常路径 KeyLen 已被 UpdateKeyLen 约束在 1~128
	ConfigS.ApiKey = genApiKey(ConfigS.KeyLen)
	StoresConfig()
	logger.Info("ApiKey regenerated: ", ConfigS.ApiKey)
	return ConfigS.ApiKey
}
