package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"crypto/rand"
	"math/big"

	"github.com/muesli/cache2go"
	//"gorm.io/driver/sqlite"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var (
	ConfigS  *models.Config
	MemCache *cache2go.CacheTable
	AppOrm   *gorm.DB

	DbSysServicesS *DbSysServices
	DbDnsServicesS *DbDnsServices
	JwtAuthS       *JwtAuthServices

	DnsServerS *DnsServer
)

func init() {
	logger.Debug("services init")

	MemCache = cache2go.Cache("appCache")

	LoadConfig()

	loadOrm()

	DbSysServicesS = new(DbSysServices)
	DbDnsServicesS = new(DbDnsServices)
	JwtAuthS = new(JwtAuthServices)

	loadJwt()
	initApiKey()

	DnsServerS = new(DnsServer)

	//DNS 日志表定期清理，防止无限膨胀
	startDnsLogCleaner()

}

func loadOrm() {
	var err error
	//SQLite 单写者模型：开启 WAL 提升读写并发，并设置 busy_timeout
	//缓解 DNS 日志写入与控制台操作并发时的 database is locked 问题
	AppOrm, err = gorm.Open(sqlite.Open(resolveDataPath("./data/hidns.db")+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"), &gorm.Config{})

	if err != nil {
		logger.Error("loadOrm error", err)
		return
	}

	AppOrm.AutoMigrate(&models.SysUser{}, &models.SysLog{}, &models.DomainDns{}, &models.DnsLog{})

}

func loadJwt() {

	//JWT服务，初始化，每次运行随机生成JWT的KEY
	JwtAuthS.InitReady()

}

func initApiKey() {
	//程序首次运行，需要随机生成一个 ApiKey
	if utils.String.IsEmpty(ConfigS.ApiKey) {
		ConfigS.ApiKey = genApiKey(ConfigS.KeyLen)
		//保存到配置文件
		StoresConfig()
	}
}

func genApiKey(length int) string {
	// 字符池：大写+小写+数字
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	charsetLen := big.NewInt(int64(len(charset)))

	b := make([]byte, length)
	for i := 0; i < length; i++ {
		// 安全随机获取下标
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return ""
		}
		b[i] = charset[idx.Int64()]
	}
	return string(b)
}
