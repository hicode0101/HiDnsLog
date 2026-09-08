package controller

import (
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AgentApiCtrl struct {
}

func (_self *AgentApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/agent/api")

	//JWT统一验证和拦截
	apiGroup.Use(_self.AuthIntercepter())

	apiGroup.GET("/domain", _self.QueryDomain)
	apiGroup.GET("/dnslogs", _self.QueryDnsLogs)

}

func (_self *AgentApiCtrl) AuthIntercepter() gin.HandlerFunc {
	return func(context *gin.Context) {

		// 从请求头中获取 Authorization 字段
		//authHeader := context.GetHeader("ApiKey")
		authHeader, _ := context.GetQuery("k")
		if utils.String.IsEmpty(authHeader) {
			logger.ErrorMsg("ApiKey is missing")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "ApiKey is missing"})
			context.Abort()
			return
		}
		// 检查 ApiKey 字段是否正确
		apiKey := services.ConfigS.ApiKey
		if utils.String.IsEmpty(apiKey) {
			logger.ErrorMsg("ApiKey has not been generated")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "ApiKey has not been generated"})
			context.Abort()
			return
		}

		if apiKey != authHeader {
			logger.ErrorMsg("ApiKey auth failed")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "ApiKey auth failed"})
			context.Abort()
			return
		}

		context.Next()
	}
}

func (_self *AgentApiCtrl) QueryDomain(c *gin.Context) {

	domain, _ := c.GetQuery("n")
	if utils.String.IsEmpty(domain) || !utils.String.IsDnsDomain(domain) {
		logger.ErrorMsg("查询请求参数非法")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	if !utils.String.EndsWith(domain, ".") {
		domain = domain + "."
	}

	domainDns := services.DbDnsServicesS.GetDomainDnsByName(domain)

	if domainDns == nil {
		c.IndentedJSON(200, gin.H{
			"code": 1,
			"msg":  "get domain info failed",
		})
		return
	}

	c.IndentedJSON(200, gin.H{
		"code":      0,
		"msg":       "success",
		"domainDns": domainDns,
	})

}

func (_self *AgentApiCtrl) QueryDnsLogs(c *gin.Context) {

	domain, _ := c.GetQuery("n")
	if utils.String.IsEmpty(domain) || !utils.String.IsDnsDomain(domain) {
		logger.ErrorMsg("查询请求参数非法")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	if !utils.String.EndsWith(domain, ".") {
		domain = domain + "."
	}

	listData := services.DbDnsServicesS.ListDnsLogByTop(domain, 5)

	if len(listData) == 0 {
		c.IndentedJSON(200, gin.H{
			"code": 1,
			"msg":  "get dns log failed",
		})
		return
	}

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"listData": listData,
	})

}
