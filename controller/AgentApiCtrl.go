package controller

import (
	"net/http"

	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// AgentApiCtrl Agent API：供外部脚本/工具以 ApiKey 查询域名配置与解析日志。
// 鉴权走 URL 参数 k（与旧版兼容），数据读取缓存优先
type AgentApiCtrl struct {
}

func (_self *AgentApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/agent/api")

	//ApiKey 统一验证和拦截
	apiGroup.Use(_self.AuthIntercepter())

	apiGroup.GET("/domain", _self.QueryDomain)
	apiGroup.GET("/dnslogs", _self.QueryDnsLogs)
}

// AuthIntercepter ApiKey 拦截器：k 参数与 config.json 的 ApiKey 比对
func (_self *AgentApiCtrl) AuthIntercepter() gin.HandlerFunc {
	return func(context *gin.Context) {

		authKey, _ := context.GetQuery("k")
		if utils.String.IsEmpty(authKey) {
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "ApiKey is missing"})
			context.Abort()
			return
		}

		apiKey := services.ConfigS.ApiKey
		if utils.String.IsEmpty(apiKey) {
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "ApiKey has not been generated"})
			context.Abort()
			return
		}

		if apiKey != authKey {
			logger.Warn("Agent ApiKey auth failed")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "ApiKey auth failed"})
			context.Abort()
			return
		}

		context.Next()
	}
}

// QueryDomain 查询域名解析配置：缓存优先（配置常驻缓存，热路径不回源数据库）
func (_self *AgentApiCtrl) QueryDomain(c *gin.Context) {

	domain, _ := c.GetQuery("n")
	if utils.String.IsEmpty(domain) || !utils.String.IsDnsDomain(domain) {
		_self.fail(c, "invalid request params")
		return
	}

	domainDns := services.DomainDnsS.GetDomainDnsForAgent(domain)
	if domainDns == nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "get domain info empty"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "domainDns": domainDns})
}

// QueryDnsLogs 查询域名最近 5 条解析日志
func (_self *AgentApiCtrl) QueryDnsLogs(c *gin.Context) {

	domain, _ := c.GetQuery("n")
	if utils.String.IsEmpty(domain) || !utils.String.IsDnsDomain(domain) {
		_self.fail(c, "invalid request params")
		return
	}

	listData := services.DnsLogS.ListTopByDomain(domain, 5)
	if len(listData) == 0 {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "get dns log empty"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "listData": listData})
}

func (_self *AgentApiCtrl) fail(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, gin.H{"code": 1, "msg": msg})
}
