package controller

import (
	"fmt"
	"strings"

	"HiDnsLog/models"
	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
)

// HttpApiCtrl HTTP 捕获模块控制器：服务启停 + 监听设置 + 站点管理 + 请求日志。
// 站点与监听配置变更后，模块运行中时自动重启监听使配置生效
type HttpApiCtrl struct {
	BaseAuthCtrl
}

func (_self *HttpApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/api/http")

	//JWT 统一验证和拦截
	apiGroup.Use(_self.ConsoleAuthIntercepter())

	//服务启停与设置
	apiGroup.POST("/status", _self.LoadStatus)
	apiGroup.POST("/start", _self.StartService)
	apiGroup.POST("/stop", _self.StopService)
	apiGroup.POST("/settings", _self.SaveSettings)

	//站点管理
	apiGroup.POST("/sites", _self.FindHttpSites)
	apiGroup.POST("/sites/save", _self.SaveHttpSite)
	apiGroup.POST("/sites/delete", _self.DeleteHttpSite)

	//证书在线选择
	apiGroup.POST("/certs/list", _self.ListCertFiles)

	//请求日志
	apiGroup.POST("/logs", _self.FindHttpLogs)
	apiGroup.POST("/logs/delete", _self.DelHttpLog)
	apiGroup.POST("/logs/clear", _self.ClearAllHttpLog)
}

// LoadStatus 模块运行状态 + 监听地址 + 站点/日志统计
func (_self *HttpApiCtrl) LoadStatus(c *gin.Context) {
	_self.ok(c, gin.H{
		"Running":        services.HttpCaptureS.IsRunning(),
		"Module":         services.ConfigS.HttpCaptureModule,
		"Addr":           services.ConfigS.HttpCaptureAddr,
		"HttpsAddr":      services.ConfigS.HttpCaptureHttpsAddr,
		"HttpSiteCount":  services.HttpSiteS.CountByListenType(services.HttpSiteListenHTTP),
		"HttpsSiteCount": services.HttpSiteS.CountByListenType(services.HttpSiteListenHTTPS),
		"LogCount":       services.HttpLogS.Count(),
	})
}

// StartService 启动 HTTP 捕获服务（端口绑定失败直接返回错误），同时持久化模块开关
func (_self *HttpApiCtrl) StartService(c *gin.Context) {
	if err := services.HttpCaptureS.Start(); err != nil {
		logger.Error("HttpCapture start error: ", err)
		_self.fail(c, "start failed: "+err.Error())
		return
	}

	services.ConfigS.HttpCaptureModule = "on"
	services.StoresConfig()

	_self.logOperation(c, "Start http capture service")
	_self.ok(c, gin.H{"Running": true})
}

// StopService 停止 HTTP 捕获服务，同时持久化模块开关（进程重启后保持停止状态）
func (_self *HttpApiCtrl) StopService(c *gin.Context) {
	if err := services.HttpCaptureS.Stop(); err != nil {
		logger.Error("HttpCapture stop error: ", err)
		_self.fail(c, "stop failed")
		return
	}

	services.ConfigS.HttpCaptureModule = "off"
	services.StoresConfig()

	_self.logOperation(c, "Stop http capture service")
	_self.ok(c, gin.H{"Running": false})
}

// SaveSettings 修改监听地址并持久化（模块运行中时自动重启监听生效）
func (_self *HttpApiCtrl) SaveSettings(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("SaveHttpSettings denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.HttpSettingsReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	//两个监听地址必填且不能相同（留空语义容易引发"为什么没起服务"的困惑，直接禁止）
	if strings.TrimSpace(reqForm.HttpCaptureAddr) == "" || strings.TrimSpace(reqForm.HttpCaptureHttpsAddr) == "" {
		_self.fail(c, "listen addr is required")
		return
	}
	if reqForm.HttpCaptureAddr == reqForm.HttpCaptureHttpsAddr {
		_self.fail(c, "http and https listen addr must differ")
		return
	}

	services.ConfigS.HttpCaptureAddr = reqForm.HttpCaptureAddr
	services.ConfigS.HttpCaptureHttpsAddr = reqForm.HttpCaptureHttpsAddr
	services.StoresConfig()

	if err := services.HttpCaptureS.Restart(); err != nil {
		//配置已保存，重启失败（如新地址被占用）时模块处于停止态，由管理员处理
		logger.Error("HttpCapture restart after settings change error: ", err)
		_self.fail(c, "settings saved but restart failed: "+err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("Http capture settings: %s / %s", reqForm.HttpCaptureAddr, reqForm.HttpCaptureHttpsAddr))

	_self.ok(c, gin.H{"Addr": services.ConfigS.HttpCaptureAddr, "HttpsAddr": services.ConfigS.HttpCaptureHttpsAddr})
}

// FindHttpSites 分页查询站点配置
func (_self *HttpApiCtrl) FindHttpSites(c *gin.Context) {
	var reqForm models.FindHttpSitesReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	pageData := services.HttpSiteS.ListByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LastUpdate",
		Direction: "DESC",
	}, reqForm.Host)

	_self.ok(c, gin.H{"pageData": pageData})
}

// SaveHttpSite 新增/更新站点配置（SiteId 为 0 或未命中表示新增），
// 模块运行中时自动重启监听使配置生效
func (_self *HttpApiCtrl) SaveHttpSite(c *gin.Context) {
	var reqForm models.HttpSite
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if err := services.HttpSiteS.ValidateSiteForm(&reqForm); err != nil {
		_self.fail(c, err.Error())
		return
	}

	entity, err := services.HttpSiteS.SaveOrUpdate(&reqForm)
	if err != nil {
		logger.Error("SaveHttpSite error: ", err)
		_self.fail(c, "save failed")
		return
	}

	if err := services.HttpCaptureS.Restart(); err != nil {
		logger.Error("HttpCapture restart after site save error: ", err)
		_self.fail(c, "site saved but restart failed: "+err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("Save http site: %s / %s / %s",
		reqForm.ListenType, reqForm.HostName, reqForm.SType))

	_self.ok(c, gin.H{"entity": entity})
}

// DeleteHttpSite 按主键删除站点配置，模块运行中时自动重启监听生效
func (_self *HttpApiCtrl) DeleteHttpSite(c *gin.Context) {
	var reqForm models.DelHttpSiteReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	result, err := services.HttpSiteS.Delete(reqForm.SiteId)
	if err != nil {
		logger.Error("DeleteHttpSite error: ", err)
		_self.fail(c, "delete failed")
		return
	}
	if !result {
		_self.fail(c, "site not found")
		return
	}

	if err := services.HttpCaptureS.Restart(); err != nil {
		logger.Error("HttpCapture restart after site delete error: ", err)
		_self.fail(c, "site deleted but restart failed: "+err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("Delete http site: %d", reqForm.SiteId))

	_self.ok(c, gin.H{"result": result})
}

// ListCertFiles 列出 sslcert 主目录下的全部文件（含子目录树），供站点编辑时在线选择证书。
// 整树一次返回且无路径参数：浏览范围由服务端固定为 sslcert，不存在目录穿越
func (_self *HttpApiCtrl) ListCertFiles(c *gin.Context) {
	_self.ok(c, gin.H{"tree": services.HttpSiteS.ListCertFiles()})
}

// FindHttpLogs 分页查询 HTTP 请求日志
func (_self *HttpApiCtrl) FindHttpLogs(c *gin.Context) {
	var reqForm models.FindHttpLogsReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	pageData := services.HttpLogS.ListByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LogTime",
		Direction: "DESC",
	}, reqForm.Host)

	_self.ok(c, gin.H{"pageData": pageData})
}

// DelHttpLog 按勾选记录删除请求日志（日志ID列表必填）
func (_self *HttpApiCtrl) DelHttpLog(c *gin.Context) {
	var reqForm models.DelHttpLogReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if len(reqForm.LogIds) == 0 {
		_self.fail(c, "log ids is required")
		return
	}

	rows, err := services.HttpLogS.DeleteByIds(reqForm.LogIds)
	if err != nil {
		logger.Error("DelHttpLog error: ", err)
		_self.fail(c, "delete failed")
		return
	}

	_self.ok(c, gin.H{"result": true, "rows": rows})
}

// ClearAllHttpLog 清空全部请求日志（超管权限）
func (_self *HttpApiCtrl) ClearAllHttpLog(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		logger.Warn("ClearAllHttpLog denied, super user required")
		_self.fail(c, "super user permission required")
		return
	}

	err := services.HttpLogS.ClearAll()

	userName := _self.GetUserName(c)
	logger.Warn("userName：", userName, " ClearAllHttpLog err：", err)
	_self.logOperation(c, "Clear all http logs")

	if err != nil {
		_self.fail(c, "clear failed")
		return
	}

	_self.ok(c, gin.H{"result": true})
}

// logOperation 记录用户操作日志（取当前登录用户）
func (_self *HttpApiCtrl) logOperation(c *gin.Context, logMsg string) {
	userName := _self.GetUserName(c)
	userId := int64(0)
	if sysUser := services.DbS.GetSysUserByUserName(userName); sysUser != nil {
		userId = sysUser.UserId
	}
	services.SysS.SysLog(userId, userName, models.LogTypeUserOperation, c.ClientIP(), logMsg)
}
