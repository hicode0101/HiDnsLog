package controller

import (
	"net/http"
	"strings"

	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
)

// BaseAuthCtrl 控制台 API 的公共基类：JWT 拦截、超管校验、参数绑定
type BaseAuthCtrl struct{}

// ConsoleAuthIntercepter 控制台 JWT 统一验证和拦截：
// 从 Authorization: Bearer <token> 取 token 校验，用户名注入上下文
func (_self *BaseAuthCtrl) ConsoleAuthIntercepter() gin.HandlerFunc {
	return func(context *gin.Context) {

		authHeader := context.GetHeader("Authorization")
		if authHeader == "" {
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "Authorization header is missing"})
			context.Abort()
			return
		}

		//检查 Authorization 字段格式是否为 "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || strings.TrimSpace(parts[1]) == "" {
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid authorization header format"})
			context.Abort()
			return
		}

		valid, claims := services.JwtAuthS.CheckToken(strings.TrimSpace(parts[1]))
		if !valid {
			logger.Warn("Invalid token")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
			context.Abort()
			return
		}

		//将用户名存储到上下文，方便后续处理使用
		context.Set("userName", claims["sub"])

		//校验用户仍存在且未被禁用：禁用/删除用户后其已有 token 立即失效，
		//否则被禁用者可凭旧 token 继续操作到 token 自然过期（统一 401，前端自动跳登录页）
		if sysUser := services.DbS.GetSysUserByUserName(context.GetString("userName")); sysUser == nil || sysUser.Status == 0 {
			logger.Warn("User disabled or deleted, session rejected: ", context.GetString("userName"))
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "user disabled or deleted"})
			context.Abort()
			return
		}

		context.Next()
	}
}

// GetUserName 从上下文取当前登录用户名
func (_self *BaseAuthCtrl) GetUserName(c *gin.Context) string {
	userName, exist := c.Get("userName")
	if !exist {
		return ""
	}
	name, _ := userName.(string)
	return name
}

// CheckSuperUser 校验当前登录用户是否超级管理员
func (_self *BaseAuthCtrl) CheckSuperUser(c *gin.Context) bool {
	sysUser := services.DbS.GetSysUserByUserName(_self.GetUserName(c))
	if sysUser == nil || sysUser.UserId == 0 {
		return false
	}

	return sysUser.SuperUser
}

// BindJSON 绑定 JSON 请求体
func (_self *BaseAuthCtrl) BindJSON(c *gin.Context, req interface{}) error {
	return c.ShouldBindJSON(req)
}

// ok 统一成功响应
func (_self *BaseAuthCtrl) ok(c *gin.Context, data gin.H) {
	resp := gin.H{"code": 0, "msg": "success"}
	for k, v := range data {
		resp[k] = v
	}
	c.JSON(http.StatusOK, resp)
}

// fail 统一失败响应
func (_self *BaseAuthCtrl) fail(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, gin.H{"code": 1, "msg": msg})
}
