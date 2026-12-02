package controller

import (
	"fmt"
	"strings"

	"HiDnsLog/models"
	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
	"github.com/miekg/dns"
)

// DnsApiCtrl DNS 业务控制器：解析日志 + 域名解析配置。
// 所有配置写操作经 DomainDnsService 落库并同步缓存（缓存永远最新）
type DnsApiCtrl struct {
	BaseAuthCtrl
}

func (_self *DnsApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/api/dns")

	//JWT 统一验证和拦截
	apiGroup.Use(_self.ConsoleAuthIntercepter())

	//解析日志
	apiGroup.POST("/logs", _self.FindDnsLogs)
	apiGroup.POST("/logs/delete", _self.DelDnsLog)
	apiGroup.POST("/logs/clear", _self.ClearAllDnsLog)

	//域名解析配置
	apiGroup.POST("/domains", _self.FindDomainList)
	apiGroup.POST("/domains/save", _self.SaveDomain)
	apiGroup.POST("/domains/delete", _self.DeleteDomain)

	//运行状态与开关
	apiGroup.POST("/stats", _self.LoadStats)
	apiGroup.POST("/settings/forward", _self.ChangeDnsForward)
	apiGroup.POST("/settings/debug", _self.ChangeDebugLog)
	apiGroup.POST("/settings/keylen", _self.ChangeKeyLen)
	apiGroup.POST("/settings/apikey/regen", _self.RegenApiKey)
	apiGroup.POST("/settings/myns", _self.ChangeMyNS)
	apiGroup.POST("/settings/forwardto", _self.ChangeDnsForwardTo)
}

// FindDnsLogs 分页查询 DNS 解析日志
func (_self *DnsApiCtrl) FindDnsLogs(c *gin.Context) {
	var reqForm models.FindDnsLogsReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	pageData := services.DnsLogS.ListByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LogTime",
		Direction: "DESC",
	}, reqForm.Domain)

	_self.ok(c, gin.H{"pageData": pageData})
}

// DelDnsLog 按勾选记录删除解析日志（日志ID列表必填）
func (_self *DnsApiCtrl) DelDnsLog(c *gin.Context) {
	var reqForm models.DelDnsLogReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if len(reqForm.LogIds) == 0 {
		_self.fail(c, "log ids is required")
		return
	}

	rows, err := services.DnsLogS.DeleteByIds(reqForm.LogIds)
	if err != nil {
		logger.Error("DelDnsLog error: ", err)
		_self.fail(c, "delete failed")
		return
	}

	_self.ok(c, gin.H{"result": true, "rows": rows})
}

// ClearAllDnsLog 清空全部解析日志（超管权限）
func (_self *DnsApiCtrl) ClearAllDnsLog(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ClearAllDnsLog denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	err := services.DnsLogS.ClearAll()

	userName := _self.GetUserName(c)
	logger.Warn("userName：", userName, " ClearAllDnsLog err：", err)
	_self.logOperation(c, "Clear all dns logs")

	if err != nil {
		_self.fail(c, "clear failed")
		return
	}

	_self.ok(c, gin.H{"result": true})
}

// FindDomainList 分页查询域名解析配置
func (_self *DnsApiCtrl) FindDomainList(c *gin.Context) {
	var reqForm models.FindDomainReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	sortField, direction := parseDomainSort(reqForm.SortField, reqForm.SortOrder)
	pageData := services.DomainDnsS.ListByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      sortField,
		Direction: direction,
	}, reqForm.Domain, reqForm.DnsType, reqForm.NeedLog)

	_self.ok(c, gin.H{"pageData": pageData})
}

// domainSortColumns 域名解析列表允许排序的列白名单（列名来自前端，必须校验）
var domainSortColumns = map[string]bool{
	"SubDomainName": true,
	"DnsType":       true,
	"NeedLog":       true,
	"LastUpdate":    true,
}

// parseDomainSort 解析前端排序参数：列名走白名单，方向仅接受 ASC，其余回默认 LastUpdate DESC
func parseDomainSort(sortField, sortOrder string) (string, string) {
	if domainSortColumns[sortField] {
		if strings.EqualFold(sortOrder, "asc") {
			return sortField, "ASC"
		}
		return sortField, "DESC"
	}
	return "LastUpdate", "DESC"
}

// SaveDomain 新增/更新域名解析配置：落库 + 同步缓存（配置即时生效，无需重启）
func (_self *DnsApiCtrl) SaveDomain(c *gin.Context) {
	var reqForm models.DomainDns
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if err := services.DomainDnsS.ValidateDomainForm(&reqForm); err != nil {
		_self.fail(c, err.Error())
		return
	}

	entity, err := services.DomainDnsS.SaveOrUpdate(&reqForm)
	if err != nil {
		logger.Error("SaveDomain error: ", err)
		_self.fail(c, "save failed")
		return
	}

	_self.logOperation(c, fmt.Sprintf("Save domain: %s / %s / TTL %d / %s",
		reqForm.SubDomainName, dns.Type(reqForm.DnsType).String(), reqForm.TTL, reqForm.TargetAddr))

	_self.ok(c, gin.H{"entity": entity})
}

// DeleteDomain 删除域名解析配置：落库删除 + 同步缓存
func (_self *DnsApiCtrl) DeleteDomain(c *gin.Context) {
	var reqForm models.DelDomainReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	result, err := services.DomainDnsS.Delete(reqForm.SubDomainName)
	if err != nil {
		logger.Error("DeleteDomain error: ", err)
		_self.fail(c, "delete failed")
		return
	}
	if !result {
		_self.fail(c, "domain not found")
		return
	}

	_self.logOperation(c, "Delete domain: "+reqForm.SubDomainName)

	_self.ok(c, gin.H{"result": result})
}

// LoadStats 快捷功能页数据：日志总数 + 转发开关 + 调试开关 + NS/上游配置
func (_self *DnsApiCtrl) LoadStats(c *gin.Context) {
	_self.ok(c, gin.H{
		"CountDnsLog":     services.DnsLogS.Count(),
		"DomainCount":     services.DomainCacheS.Count(),
		"NeedDnsForward":  services.ConfigS.NeedDnsForward,
		"ConsoleDebugLog": services.ConfigS.ConsoleDebugLog,
		"MyNS":            services.ConfigS.MyNS,
		"DnsForwardTo":    services.ConfigS.DnsForwardTo,
		"KeyLen":          services.ConfigS.KeyLen,
		"ApiKey":          services.ConfigS.ApiKey,
	})
}

// ChangeDnsForward 切换“转发 DNS 给上游”开关（超管权限）
func (_self *DnsApiCtrl) ChangeDnsForward(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ChangeDnsForward denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeDnsForwardReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	services.ConfigS.NeedDnsForward = reqForm.NeedDnsForward
	services.StoresConfig()

	_self.logOperation(c, fmt.Sprintf("Dns forward: %v", reqForm.NeedDnsForward))

	_self.ok(c, gin.H{"NeedDnsForward": services.ConfigS.NeedDnsForward})
}

// ChangeDebugLog 切换“后端详细日志”开关（超管权限）
func (_self *DnsApiCtrl) ChangeDebugLog(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ChangeDebugLog denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeDebugLogReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	services.ConfigS.ConsoleDebugLog = reqForm.ConsoleDebugLog
	services.StoresConfig()

	_self.logOperation(c, fmt.Sprintf("Console debug log: %v", reqForm.ConsoleDebugLog))

	_self.ok(c, gin.H{"ConsoleDebugLog": services.ConfigS.ConsoleDebugLog})
}

// ChangeKeyLen 修改 ApiKey 长度（超管权限）；仅影响下次重新生成的 ApiKey，不改现有 Key
func (_self *DnsApiCtrl) ChangeKeyLen(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ChangeKeyLen denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeKeyLenReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if err := services.UpdateKeyLen(reqForm.KeyLen); err != nil {
		_self.fail(c, err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("Key length: %d", reqForm.KeyLen))

	_self.ok(c, gin.H{"KeyLen": services.ConfigS.KeyLen})
}

// RegenApiKey 重新生成 ApiKey（超管权限）：以当前 KeyLen 安全随机生成并持久化，
// 旧 Key 立即失效（Agent 拦截器实时比对 ConfigS.ApiKey）
func (_self *DnsApiCtrl) RegenApiKey(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("RegenApiKey denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	newKey := services.RegenApiKey()
	if len(newKey) == 0 {
		_self.fail(c, "generate api key failed")
		return
	}

	_self.logOperation(c, fmt.Sprintf("ApiKey regenerated, length: %d", len(newKey)))

	_self.ok(c, gin.H{"ApiKey": newKey, "KeyLen": services.ConfigS.KeyLen})
}

// ChangeMyNS 修改本机权威 NS 列表（超管权限）：即时生效，NS 查询实时读取 ConfigS.MyNS
func (_self *DnsApiCtrl) ChangeMyNS(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ChangeMyNS denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeMyNSReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if err := services.UpdateMyNS(reqForm.MyNS); err != nil {
		_self.fail(c, err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("MyNS updated: %v", reqForm.MyNS))

	_self.ok(c, gin.H{"MyNS": services.ConfigS.MyNS})
}

// ChangeDnsForwardTo 修改上游 DNS 服务器列表（超管权限）：即时生效，转发流程实时读取 ConfigS.DnsForwardTo
func (_self *DnsApiCtrl) ChangeDnsForwardTo(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ChangeDnsForwardTo denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeDnsForwardToReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if err := services.UpdateDnsForwardTo(reqForm.DnsForwardTo); err != nil {
		_self.fail(c, err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("DnsForwardTo updated: %v", reqForm.DnsForwardTo))

	_self.ok(c, gin.H{"DnsForwardTo": services.ConfigS.DnsForwardTo})
}

// logOperation 记录用户操作日志（取当前登录用户）
func (_self *DnsApiCtrl) logOperation(c *gin.Context, logMsg string) {
	userName := _self.GetUserName(c)
	userId := int64(0)
	if sysUser := services.DbS.GetSysUserByUserName(userName); sysUser != nil {
		userId = sysUser.UserId
	}
	services.SysS.SysLog(userId, userName, models.LogTypeUserOperation, c.ClientIP(), logMsg)
}
