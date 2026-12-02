package services

import (
	"errors"
	"time"

	"HiDnsLog/models"

	"gorm.io/gorm/clause"
)

// DomainDnsService 域名解析配置业务服务（v2 核心改造点）：
// 所有配置写操作统一经由本服务，写数据库成功后“同事务语义”地同步缓存
// （DB 成功 → 缓存 Upsert/Remove），保证缓存永远与数据库一致；
// controller 只允许调用本服务，禁止直接持有 gorm 或缓存句柄
type DomainDnsService struct {
}

// SaveOrUpdate 新增或更新解析配置：先落库，成功后增量同步缓存
func (_self *DomainDnsService) SaveOrUpdate(domainDns *models.DomainDns) (*models.DomainDns, error) {
	//存储 key 统一归一化（小写+尾点），与缓存 key 保持一致
	domainDns.SubDomainName = NormalizeDnsDomainName(domainDns.SubDomainName)

	entity := _self.FindByName(domainDns.SubDomainName)
	if entity == nil {
		//新增
		domainDns.CreateTime = time.Now()
		domainDns.LastUpdate = time.Now()
		if err := DbS.ORM().Create(domainDns).Error; err != nil {
			return nil, err
		}
		entity = domainDns
	} else {
		//更新
		entity.DnsType = domainDns.DnsType
		entity.TTL = domainDns.TTL
		entity.TargetAddr = domainDns.TargetAddr
		entity.NeedLog = domainDns.NeedLog
		entity.LastUpdate = time.Now()
		if err := DbS.ORM().Save(entity).Error; err != nil {
			return nil, err
		}
	}

	//数据库写成功后同步缓存：保证缓存永远是最新的
	DomainCacheS.Upsert(entity)

	return entity, nil
}

// Delete 删除解析配置：先落库删除，成功后增量同步缓存。
// 返回 (是否删除到数据, 错误)
func (_self *DomainDnsService) Delete(subDomainName string) (bool, error) {
	key := NormalizeDnsDomainName(subDomainName)

	result := DbS.ORM().Delete(&models.DomainDns{}, "SubDomainName = ?", key)
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected == 0 {
		//影响行数为 0 说明目标记录不存在（含未命中归一化后的 key）
		return false, nil
	}

	//数据库删除成功后同步缓存
	DomainCacheS.Remove(key)

	return true, nil
}

// FindByName 按域名查数据库实体（缓存 miss 的兜底与分页数据源）
func (_self *DomainDnsService) FindByName(subDomainName string) *models.DomainDns {
	entity := new(models.DomainDns)
	result := DbS.ORM().Take(entity, "SubDomainName = ?", NormalizeDnsDomainName(subDomainName))
	if result.Error != nil {
		return nil
	}
	return entity
}

// ListByPage 分页查询解析配置，needLog 为 nil 时不过滤该条件
func (_self *DomainDnsService) ListByPage(pageParam models.PageParam, subDomainName string, dnsType int, needLog *bool) *models.PageData {
	var entities []*models.DomainDns

	db := DbS.ORM().Model(&models.DomainDns{})
	if len(subDomainName) > 0 {
		db = db.Where("SubDomainName like ?", "%"+subDomainName+"%")
	}
	if dnsType > 0 {
		db = db.Where("DnsType = ?", dnsType)
	}
	if needLog != nil {
		db = db.Where("NeedLog = ?", *needLog)
	}

	return pageQuery(db, pageParam, "LastUpdate", &entities)
}

// ListAllDomainDns 全量加载（缓存 LoadAll 数据源）
func (_self *DomainDnsService) ListAllDomainDns() []*models.DomainDns {
	var entities []*models.DomainDns
	DbS.ORM().Model(&models.DomainDns{}).Order(clause.OrderByColumn{Column: clause.Column{Name: "SubDomainName"}}).Find(&entities)
	return entities
}

// ReloadCache 全量重建缓存（兜底手段）
func (_self *DomainDnsService) ReloadCache() {
	DomainCacheS.LoadAll(_self.ListAllDomainDns())
}

// GetDomainDnsCacheForAgent Agent API 查询域名配置：缓存优先（热路径不回源数据库），
// 缓存未命中时兜底查库。返回统一实体形态
func (_self *DomainDnsService) GetDomainDnsForAgent(subDomainName string) *models.DomainDns {
	key := NormalizeDnsDomainName(subDomainName)

	//缓存优先
	if cache, ok := DomainCacheS.Get(key); ok {
		entity := &models.DomainDns{
			SubDomainName: cache.SubDomainName,
			DnsType:       cache.DnsType,
			TTL:           cache.TTL,
			NeedLog:       cache.NeedLog,
			TargetAddr:    joinTargets(cache.TargetAddrs),
		}
		return entity
	}

	return _self.FindByName(key)
}

// joinTargets 多目标合并为按行分隔的存储形态
func joinTargets(targets []string) string {
	result := ""
	for i, t := range targets {
		if i > 0 {
			result += "\n"
		}
		result += t
	}
	return result
}

// ValidateDomainForm 校验解析配置表单：域名格式 + 按类型校验解析目标
func (_self *DomainDnsService) ValidateDomainForm(domainDns *models.DomainDns) error {
	if !utilsString.IsDnsDomain(domainDns.SubDomainName) {
		return errors.New("invalid sub domain format")
	}

	targets := splitAndTrimTargets(domainDns.TargetAddr)
	if len(targets) == 0 {
		return errors.New("target addr is empty")
	}

	for _, targetAddr := range targets {
		if err := validateTarget(domainDns.DnsType, targetAddr); err != nil {
			return err
		}
	}

	return nil
}
