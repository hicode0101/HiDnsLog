package services

import (
	"HiDnsLog/models"
	"log"
	"time"

	gocache "github.com/hicode0101/go-cache"
	"github.com/miekg/dns"
)

// CacheService 轻量级进程内缓存门面（AGENTS.md 第 11.3 节），
// 统一封装 go-cache 的各个命名缓存，供全局经 CacheS 访问：
//   - LoginFail：登录失败锁定（TTL 自动过期，替代旧版手工时间差计算）
//   - DnsForwardReply：上游转发应答缓存（按应答记录 TTL 失效）
//
// 域名解析配置缓存不在此处：泛域名最长后缀匹配需要专用索引结构，
// 见 DomainCacheService（同样是进程内缓存，由 DomainDnsService 保证与数据库同步）
type CacheService struct {
	//登录失败锁定：key = "loginfail:" + 用户名
	LoginFail *gocache.Cache[string, *models.LoginFail]
	//上游转发应答缓存：key = "域名|QTYPE|QCLASS"，value 为应答报文深拷贝
	DnsForwardReply *gocache.Cache[string, *dns.Msg]
}

// Init 初始化各命名缓存（在 InitServices.go 的 init() 中调用）
func (_self *CacheService) Init() {
	_self.LoginFail = gocache.New[string, *models.LoginFail](nil)
	_self.DnsForwardReply = gocache.New[string, *dns.Msg](nil)
	log.Println("[CacheService] ready")
}

// CheckLoginLocked 检查用户是否处于登录锁定状态。
// 返回是否锁定与剩余锁定毫秒数（未锁定时为 0）
func (_self *CacheService) CheckLoginLocked(userName string) (bool, int64) {
	loginFail, ok := _self.LoginFail.Get(userName)
	if !ok {
		return false, 0
	}

	if loginFail.FailCount >= LoginMaxFail && time.Now().Before(loginFail.LockedUntil) {
		return true, loginFail.LockedUntil.Sub(time.Now()).Milliseconds()
	}

	return false, 0
}

// RemainingLoginAttempts 距离锁定的剩余可尝试次数（不下探到 0 以下）。
// 锁定已过期但计数尚未被新失败重置时同样按满额返回（由 RecordLoginFail 负责重置）
func (_self *CacheService) RemainingLoginAttempts(userName string) int {
	loginFail, ok := _self.LoginFail.Get(userName)
	if !ok {
		return LoginMaxFail
	}

	left := LoginMaxFail - loginFail.FailCount
	if left < 0 {
		left = 0
	}
	return left
}

// RecordLoginFail 记录一次登录失败；达到 LoginMaxFail 次时从本次失败起锁定 1 小时。
// 锁定过期后的首次失败会先重置计数再累计，保证每次锁定后有全新的 10 次尝试机会，
// 避免过期计数残留导致"一次失败就立刻再锁"的永久循环锁定
func (_self *CacheService) RecordLoginFail(userName string, ip string) {
	loginFail, ok := _self.LoginFail.Get(userName)
	if !ok {
		loginFail = &models.LoginFail{FailCount: 0, LastFail: time.Now(), Ip: ip}
	} else if loginFail.FailCount >= LoginMaxFail && !time.Now().Before(loginFail.LockedUntil) {
		//上轮锁定已过期：重置计数，重新开始累计
		loginFail.FailCount = 0
		loginFail.LockedUntil = time.Time{}
	}

	loginFail.FailCount++
	loginFail.LastFail = time.Now()
	loginFail.Ip = ip
	if loginFail.FailCount >= LoginMaxFail {
		loginFail.LockedUntil = time.Now().Add(LoginLockDuration)
	}

	//条目 TTL 大于锁定窗口，保证锁定状态在窗口内不会先被缓存淘汰
	_self.LoginFail.Set(userName, loginFail, gocache.WithTTL(2*LoginLockDuration))
}

// ClearLoginFail 登录成功后清除失败记录
func (_self *CacheService) ClearLoginFail(userName string) {
	_self.LoginFail.Delete(userName)
}
