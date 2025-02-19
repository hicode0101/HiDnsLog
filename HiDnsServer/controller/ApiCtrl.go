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

	apiGroup.Use(_self.AuthIntercepter())

	apiGroup.POST("/Logout", _self.Logout)
	apiGroup.POST("/FindDnsLogs", _self.FindDnsLogs)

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

func (_self *ApiCtrl) FindDnsLogs(c *gin.Context) {

	pageData := services.DbServicesS.ListDnsLogByPage(models.PageParam{
		PIndex: 1,
		PSize:  10,
	}, "")

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}
