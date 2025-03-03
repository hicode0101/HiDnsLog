package controller

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
)

type ApiCtrl struct {
}

func (_self *ApiCtrl) RegisteRouter(router *gin.Engine) {

	apiGroup := router.Group("/api")

	//JWT统一验证和拦截
	apiGroup.Use(_self.AuthIntercepter())

	apiGroup.POST("/Logout", _self.Logout)
	apiGroup.POST("/FindDnsLogs", _self.FindDnsLogs)
	apiGroup.POST("/FindDomainList", _self.FindDomainList)
	apiGroup.POST("/UpdateDomain", _self.UpdateDomain)
	apiGroup.POST("/DeleteDomain", _self.DeleteDomain)

	apiGroup.POST("/DelDnsLog", _self.DelDnsLog)
	apiGroup.POST("/ClearAllDnsLog", _self.ClearAllDnsLog)
	apiGroup.POST("/CountDnsLog", _self.CountDnsLog)

}

func (_self *ApiCtrl) AuthIntercepter() gin.HandlerFunc {
	return func(context *gin.Context) {

		// 从请求头中获取 Authorization 字段
		authHeader := context.GetHeader("Authorization")
		if authHeader == "" {
			logger.ErrorMsg("Authorization header is missing")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "Authorization header is missing"})
			context.Abort()
			return
		}
		// 检查 Authorization 字段格式是否为 "Bearer <token>"
		parts := utils.String.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.ErrorMsg("invalid authorization header format")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid authorization header format"})
			context.Abort()
			return
		}

		token := parts[1]
		valid, claims := services.JwtAuthS.CheckToken(token)
		if !valid {
			logger.ErrorMsg("invalid token：", token)
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
			context.Abort()
			return
		}

		// 将用户名存储到上下文，方便后续处理使用
		context.Set("username", claims["sub"])
		context.Next()
	}
}

func (_self *ApiCtrl) Logout(c *gin.Context) {
	body := c.Request.Body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		logger.Warn("Request Body empty.")
	} else {
		logger.Debug("Request Body：", string(bodyBytes))
	}

	var logoutForm models.LogoutForm
	err = utils.Json.FromJson(bodyBytes, &logoutForm)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求数据非法",
		})
		return
	}

	token := logoutForm.Token
	services.JwtAuthS.ExpireToken(token)
	logger.Debug("退出登录，token：", token)

	c.IndentedJSON(200, gin.H{
		"code": 0,
		"msg":  "success",
	})

}

func (_self *ApiCtrl) BindReqParam(c *gin.Context, reqForm interface{}) error {
	body := c.Request.Body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return err
	}

	err = utils.Json.FromJson(bodyBytes, reqForm)

	return err
}
func (_self *ApiCtrl) FindDnsLogs(c *gin.Context) {

	var reqForm models.FindDnsLogsForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("查询请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	domain := reqForm.Domain
	pageData := services.DbServicesS.ListDnsLogByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LogTime",
		Direction: "DESC",
	}, domain)

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}

func (_self *ApiCtrl) FindDomainList(c *gin.Context) {

	var reqForm models.FindDomainForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("查询请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	domain := reqForm.Domain
	dnsType := reqForm.DnsType
	pageData := services.DbServicesS.ListDomainDnsByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LastUpdate",
		Direction: "DESC",
	}, domain, dnsType)

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}

func (_self *ApiCtrl) DeleteDomain(c *gin.Context) {
	var reqForm models.DelDomainDnsForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	result := services.DbServicesS.DelDomainDns(reqForm.SubDomainName)
	//重新刷新缓存
	services.DnsServerS.LoadDomainDnsToMem()

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}
func (_self *ApiCtrl) UpdateDomain(c *gin.Context) {

	var reqForm models.DomainDns
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	entity := services.DbServicesS.AutoUpdateByDomainDns(&reqForm)
	//重新刷新缓存
	services.DnsServerS.LoadDomainDnsToMem()

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"entity": entity,
	})

}

func (_self *ApiCtrl) DelDnsLog(c *gin.Context) {
	var reqForm models.DelDnsLogForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	if utils.String.IsEmpty(reqForm.DomainNameKeyWord) {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请输入删除数据的过滤条件",
		})
		return
	}

	result := services.DbServicesS.DelDnsLog(reqForm.DomainNameKeyWord)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}

func (_self *ApiCtrl) ClearAllDnsLog(c *gin.Context) {

	result := services.DbServicesS.ClearAllDnsLog()

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}

func (_self *ApiCtrl) CountDnsLog(c *gin.Context) {

	result := services.DbServicesS.CountDnsLog()

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}
