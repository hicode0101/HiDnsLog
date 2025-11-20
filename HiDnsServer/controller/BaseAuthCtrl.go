package controller

import (
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseAuthCtrl struct{}

func (_self *BaseAuthCtrl) ConsoleAuthIntercepter() gin.HandlerFunc {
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
			logger.Warn("invalid token：", token)
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
			context.Abort()
			return
		}

		// 将用户名存储到上下文，方便后续处理使用
		context.Set("userName", claims["sub"])
		context.Next()
	}
}

func (_self *BaseAuthCtrl) CheckSuperUser(c *gin.Context) bool {
	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		return false
	}

	//从数据库中查询用户权限
	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		return false
	}

	return sysUser.SuperUser
}

func (_self *BaseAuthCtrl) BindReqParam(c *gin.Context, reqForm interface{}) error {
	body := c.Request.Body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return err
	}

	err = utils.Json.FromJson(bodyBytes, reqForm)

	return err
}
