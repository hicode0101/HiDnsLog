package services

import (
	"strings"
	"sync"
	"time"

	"HiDnsLog/models"
)

// NormalizeDnsDomainName 域名归一化：DNS 域名大小写不敏感（RFC 1035 §2.3.3），
// 统一转小写并补全尾点。缓存 key 与数据库主键必须走同一归一化逻辑
func NormalizeDnsDomainName(domainName string) string {
	domainName = strings.ToLower(strings.TrimSpace(domainName))
	if len(domainName) > 0 && !strings.HasSuffix(domainName, ".") {
		domainName = domainName + "."
	}
	return domainName
}

// DomainCacheService 域名解析配置缓存（v2 核心改造点）：
//
//	域名解析配置常驻内存，DNS 查询热路径只查本缓存、绝不回源数据库；
//	控制台每一次增删改域名，都会先写数据库、紧接着调用本缓存的
//	Upsert/Remove 做“增量同步”，保证缓存永远与数据库一致，配置即时生效；
//	同时保留 LoadAll 全量重建能力，作为启动加载与人工兜底手段。
//
// 与旧版（v1）的差异：旧版每次增删改都 ListAllDomainDns 全表重查并整体
// 重建两张 map，配置量大时浪费且放大 SQLite 读压力；v2 改为单条增量更新。
//
// 并发模型：写锁保护下构建后整体替换引用，读路径（DNS 查询 goroutine）
// 通过 snapshot 拿到只读 map 引用，锁外读取安全
type DomainCacheService struct {
	mu       sync.RWMutex
	exact    map[string]*models.DomainDnsCache
	wild     map[string]*models.DomainDnsCache
	loadedAt time.Time
}

// Init 初始化空缓存（在 InitServices.go 的 init() 中调用）
func (_self *DomainCacheService) Init() {
	_self.mu.Lock()
	_self.exact = make(map[string]*models.DomainDnsCache)
	_self.wild = make(map[string]*models.DomainDnsCache)
	_self.loadedAt = time.Now()
	_self.mu.Unlock()
}

// getExactKey 精确匹配表 key：归一化后的完整域名
func (_self *DomainCacheService) getExactKey(subDomainName string) string {
	return NormalizeDnsDomainName(subDomainName)
}

// getWildKey 泛域名表 key：首部补点，配合 HasSuffix 做 label 对齐的后缀匹配
func (_self *DomainCacheService) getWildKey(subDomainName string) string {
	return "." + NormalizeDnsDomainName(subDomainName)
}

// splitTargets 解析目标按行拆分并过滤空行/空白行
func (_self *DomainCacheService) splitTargets(targetAddr string) []string {
	raw := strings.Split(targetAddr, "\n")
	targets := make([]string, 0, len(raw))
	for _, t := range raw {
		t = strings.TrimSpace(t)
		if t != "" {
			targets = append(targets, t)
		}
	}
	return targets
}

// LoadAll 全量重建缓存：启动加载与兜底手段，增量同步异常时可人工调用修复
func (_self *DomainCacheService) LoadAll(list []*models.DomainDns) {
	exactMap := make(map[string]*models.DomainDnsCache, len(list))
	wildMap := make(map[string]*models.DomainDnsCache, len(list))

	for _, domainDns := range list {
		domainDnsCache := new(models.DomainDnsCache)
		domainDnsCache.FromDomainDns(domainDns, _self.splitTargets(domainDns.TargetAddr))
		exactMap[_self.getExactKey(domainDns.SubDomainName)] = domainDnsCache
		wildMap[_self.getWildKey(domainDns.SubDomainName)] = domainDnsCache
	}

	//构建完成后一次性替换：查询方要么看到旧表要么看到新表，不会读到半空表
	_self.mu.Lock()
	_self.exact = exactMap
	_self.wild = wildMap
	_self.loadedAt = time.Now()
	_self.mu.Unlock()
}

// Upsert 增量同步单条配置到缓存（数据库写成功后立即调用）
func (_self *DomainCacheService) Upsert(domainDns *models.DomainDns) {
	if domainDns == nil {
		return
	}

	domainDnsCache := new(models.DomainDnsCache)
	domainDnsCache.FromDomainDns(domainDns, _self.splitTargets(domainDns.TargetAddr))

	_self.mu.Lock()
	_self.exact[_self.getExactKey(domainDns.SubDomainName)] = domainDnsCache
	_self.wild[_self.getWildKey(domainDns.SubDomainName)] = domainDnsCache
	_self.mu.Unlock()
}

// Remove 从缓存移除单条配置（数据库删除成功后立即调用），返回是否命中
func (_self *DomainCacheService) Remove(subDomainName string) bool {
	exactKey := _self.getExactKey(subDomainName)
	wildKey := _self.getWildKey(subDomainName)

	_self.mu.Lock()
	_, hitExact := _self.exact[exactKey]
	delete(_self.exact, exactKey)
	delete(_self.wild, wildKey)
	_self.mu.Unlock()

	return hitExact
}

// snapshot 读锁内取两张内存表的引用。
// 表内容只在写锁内被整体替换，发布后的 map 只读，锁外持有引用读取安全
func (_self *DomainCacheService) snapshot() (map[string]*models.DomainDnsCache, map[string]*models.DomainDnsCache) {
	_self.mu.RLock()
	defer _self.mu.RUnlock()
	return _self.exact, _self.wild
}

// Get 域名查询入口：先精确匹配，未命中再做泛域名最长后缀匹配
func (_self *DomainCacheService) Get(subDomainName string) (*models.DomainDnsCache, bool) {
	exactMap, wildMap := _self.snapshot()

	if v, ok := exactMap[NormalizeDnsDomainName(subDomainName)]; ok {
		return v, true
	}

	return _self.findLongestWild(wildMap, subDomainName)
}

// GetExact 精确匹配查询：仅当配置记录名与查询名完全一致时命中，不做泛域名匹配。
// 与 Get 的区别：Get 命中泛域名（如 *.t9s.top）也算存在，GetExact 只认同名记录，
// 供 NS 查询特判区分“用户显式配置的 NS 记录”与“泛域名/宿主域名回退权威 NS”
func (_self *DomainCacheService) GetExact(subDomainName string) (*models.DomainDnsCache, bool) {
	exactMap, _ := _self.snapshot()
	v, ok := exactMap[NormalizeDnsDomainName(subDomainName)]
	return v, ok
}

// findLongestWild 泛域名匹配取最长后缀命中，
// 避免多级泛域名（*.a.com 与 *.b.a.com）并存时命中结果不确定
func (_self *DomainCacheService) findLongestWild(wildMap map[string]*models.DomainDnsCache, subDomainName string) (*models.DomainDnsCache, bool) {
	queryName := "." + NormalizeDnsDomainName(subDomainName)

	bestLen := 0
	var bestVal *models.DomainDnsCache
	for k, v := range wildMap {
		if len(k) > bestLen && strings.HasSuffix(queryName, k) {
			bestLen = len(k)
			bestVal = v
		}
	}

	if bestVal != nil {
		return bestVal, true
	}
	return nil, false
}

// Count 当前缓存的配置条数
func (_self *DomainCacheService) Count() int {
	_self.mu.RLock()
	defer _self.mu.RUnlock()
	return len(_self.exact)
}

// LoadedAt 最近一次全量加载时间
func (_self *DomainCacheService) LoadedAt() time.Time {
	_self.mu.RLock()
	defer _self.mu.RUnlock()
	return _self.loadedAt
}
