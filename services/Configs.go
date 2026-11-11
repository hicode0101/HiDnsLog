package services

import (
	"HiDnsLog/models"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// errInvalidKeyLen KeyLen 越界错误（合法区间 1~128）
var errInvalidKeyLen = errors.New("key length must be between 1 and 128")

var (
	// errInvalidNsName NS 主机名格式错误（严格域名校验不通过）
	errInvalidNsName = errors.New("ns must be a valid domain name")
	// errUpstreamServerRequired 上游服务器地址为空
	errUpstreamServerRequired = errors.New("upstream dns server is required")
	// errInvalidUpstreamServer 上游服务器地址既非 IP 也非域名
	errInvalidUpstreamServer = errors.New("upstream server must be an IP or domain name")
	// errInvalidUpstreamPort 上游端口越界（合法区间 1~65535）
	errInvalidUpstreamPort = errors.New("upstream port must be between 1 and 65535")
	// errInvalidCaptchaType 验证码类型非法（仅支持 alpha / chinese）
	errInvalidCaptchaType = errors.New("captcha type must be alpha or chinese")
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

// UpdateMyNS 修改本机权威 NS 并持久化：逐条去空白、滤空、严格域名校验，统一转小写。
// 即时生效：NS 查询（NsQuery）实时读取 ConfigS.MyNS 并按 NormalizeDnsDomainName 归一化应答
func UpdateMyNS(nsList []string) error {
	cleaned := make([]string, 0, len(nsList))
	for _, ns := range nsList {
		name := strings.ToLower(strings.TrimSpace(ns))
		if name == "" {
			continue
		}
		if !utilsString.IsDnsDomain(name) {
			logger.Error("UpdateMyNS invalid ns: ", ns)
			return errInvalidNsName
		}
		cleaned = append(cleaned, name)
	}

	ConfigS.MyNS = cleaned
	StoresConfig()
	logger.Info("MyNS updated: ", strings.Join(cleaned, ", "))
	return nil
}

// UpdateDnsForwardTo 修改上游 DNS 服务器列表并持久化：地址可为 IPv4/IPv6/域名，
// 端口留空默认 53；空列表合法（转发查询将回 SERVFAIL，需自行关闭转发开关）。
// 即时生效：转发流程（forwardQuery）实时读取 ConfigS.DnsForwardTo
func UpdateDnsForwardTo(upstreams []*models.DnsUpstream) error {
	cleaned := make([]*models.DnsUpstream, 0, len(upstreams))
	for _, upstream := range upstreams {
		if upstream == nil {
			continue
		}

		server := strings.ToLower(strings.TrimSpace(upstream.DnsServer))
		port := strings.TrimSpace(upstream.DnsPort)
		if server == "" && port == "" {
			continue
		}
		if server == "" {
			return errUpstreamServerRequired
		}
		if !utils.String.IsIP(server) && !utilsString.IsDnsDomain(server) {
			logger.Error("UpdateDnsForwardTo invalid server: ", server)
			return errInvalidUpstreamServer
		}
		if port == "" {
			port = "53"
		}
		portNum, err := strconv.Atoi(port)
		if err != nil || portNum < 1 || portNum > 65535 {
			logger.Error("UpdateDnsForwardTo invalid port: ", port)
			return errInvalidUpstreamPort
		}

		cleaned = append(cleaned, &models.DnsUpstream{DnsServer: server, DnsPort: strconv.Itoa(portNum)})
	}

	ConfigS.DnsForwardTo = cleaned
	StoresConfig()
	for _, upstream := range cleaned {
		logger.Info("DnsForwardTo updated: ", upstream.DnsServer+":"+upstream.DnsPort)
	}
	return nil
}

// UpdateCaptchaSettings 修改登录验证码开关与类型并持久化。
// 即时生效：登录页配置接口与登录校验均实时读取 ConfigS，改后无需重启
func UpdateCaptchaSettings(enabled bool, captchaType string) error {
	if captchaType != CaptchaTypeAlpha && captchaType != CaptchaTypeChinese {
		logger.Error("UpdateCaptchaSettings invalid type: ", captchaType)
		return errInvalidCaptchaType
	}

	ConfigS.CaptchaEnabled = enabled
	ConfigS.CaptchaType = captchaType
	StoresConfig()
	logger.Info("Captcha settings updated: enabled=", enabled, ", type=", captchaType)
	return nil
}
