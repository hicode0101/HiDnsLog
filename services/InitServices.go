package services

import (
	"crypto/rand"
	"log"
	"math/big"
	"os"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
)

// 全局单例（AGENTS.md 第 11.1 节）：统一在 init() 中按依赖顺序装配，
// 命名遵循 <名称>S 惯例；init 之外禁止创建全局服务实例
var (
	//配置最先加载，后续所有服务依赖它
	ConfigS *models.Config

	//持有 go:embed 注入的 Web 资源容器（嵌入内容由 package main 的 WebEmbed.go 注入）
	WebAssetS *WebAssetsService
	//进程内缓存门面（登录失败锁定 / 转发应答缓存）
	CacheS *CacheService
	//登录图形验证码服务（go-captcha 封装）
	CaptchaS *CaptchaService
	//SQLite 连接与通用数据访问
	DbS *DbService
	//JWT 认证
	JwtAuthS *JwtAuthService
	//域名解析配置缓存（热路径，DNS 查询只查这里）
	DomainCacheS *DomainCacheService
	//域名配置业务服务：DB 写 + 缓存增量同步
	DomainDnsS *DomainDnsService
	//DNS 解析日志业务服务：落库 + WS 广播
	DnsLogS *DnsLogService
	//WS 消息枢纽
	LogHubS *LogHubService
	//系统服务（服务器信息 / 操作日志 / 日志清理）
	SysS *SysService
	//DNS 解析服务
	DnsServerS *DnsServerService
	//HTTP 捕获模块
	HttpCaptureS *HttpCaptureService
	//HTTP 站点配置业务服务（后台管理）
	HttpSiteS *HttpSiteService
	//HTTP 请求日志业务服务
	HttpLogS *HttpLogService
)

func init() {
	logger.Debug("services init")

	//1. 配置最先（依赖本包的其它包 init 之前必须就绪）
	LoadConfig()

	//2. 基础设施：Web 资源容器（无依赖，嵌入内容由 WebEmbed.go 注入）→ 缓存 → 数据库 → JWT
	WebAssetS = new(WebAssetsService)

	CacheS = new(CacheService)
	CacheS.Init()

	CaptchaS = new(CaptchaService)
	CaptchaS.Init()

	DbS = new(DbService)
	DbS.Init()

	JwtAuthS = new(JwtAuthService)
	JwtAuthS.Init()

	//3. 业务服务
	DomainCacheS = new(DomainCacheService)
	DomainCacheS.Init()

	DomainDnsS = new(DomainDnsService)
	DnsLogS = new(DnsLogService)
	HttpSiteS = new(HttpSiteService)
	HttpLogS = new(HttpLogService)
	SysS = new(SysService)
	LogHubS = new(LogHubService)
	LogHubS.Init()

	DnsServerS = new(DnsServerService)
	HttpCaptureS = new(HttpCaptureService)

	//4. 域名配置全量载入缓存（启动基线，之后走增量同步）
	DomainCacheS.LoadAll(DomainDnsS.ListAllDomainDns())
	log.Println("[DomainCache] loaded:", DomainCacheS.Count(), "domains")

	//5. ApiKey 首次启动自动生成
	initApiKey()

	//6. 日志定期清理
	SysS.StartLogCleaner()

	//7. 证书主目录：不存在时自动创建（HTTPS 站点证书的存放与加载都限定在该目录内）
	initCertDir()
}

// initCertDir 确保 sslcert 证书主目录存在：HTTPS 站点证书必须放在该目录下，
// 首次运行（目录不存在）时自动创建，用户可直接将证书/私钥文件放入
func initCertDir() {
	certDir := resolveDataPath("./" + HttpCertDirName)
	if info, err := os.Stat(certDir); err == nil && info.IsDir() {
		return
	}

	//创建失败不阻断启动（可用性优先），仅影响后续证书存放与在线选择
	if err := os.MkdirAll(certDir, os.ModePerm); err != nil {
		logger.Error("Create cert dir error: ", err)
		return
	}
	logger.Info("Cert dir created: ", certDir)
}

// initApiKey 程序首次运行时随机生成 ApiKey 并回写配置文件
func initApiKey() {
	if len(ConfigS.ApiKey) > 0 {
		return
	}

	ConfigS.ApiKey = genApiKey(ConfigS.KeyLen)
	StoresConfig()
	logger.Info("ApiKey generated: ", ConfigS.ApiKey)
}

// genApiKey 安全随机生成指定长度的 ApiKey（大写+小写+数字）
func genApiKey(length int) string {
	if length <= 0 {
		length = 16
	}

	//字符池：大写+小写+数字
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	charsetLen := big.NewInt(int64(len(charset)))

	b := make([]byte, length)
	for i := 0; i < length; i++ {
		//安全随机获取下标
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			logger.Error("genApiKey error: ", err)
			return ""
		}
		b[i] = charset[idx.Int64()]
	}
	return string(b)
}
