package controller

import (
	"HiDnsLog/constants"
	"HiDnsLog/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-utils/utils"
)

// DefaultCtrl 默认控制器：必备四端点（AGENTS.md 第 8 节）
type DefaultCtrl struct {
}

func (_self *DefaultCtrl) RegisterRouter(router *gin.Engine) {

	//SPA 模式（前端构建产物已嵌入二进制）下页面由前端 SPA 承载，
	//不注册 SSR 欢迎页，/ 由 WebServer 的 SPA 回退提供
	if !services.WebAssetS.IsSpaMode() {
		router.GET("/", _self.Index)
	}
	router.GET("/ping", _self.Ping)
	router.GET("/health", _self.Health)
	router.GET("/version", _self.Version)
}

// Index 欢迎页（SSR 模式：前端构建产物未嵌入时）
func (_self *DefaultCtrl) Index(c *gin.Context) {

	c.HTML(http.StatusOK, "index.html", gin.H{
		"AppName":   services.ConfigS.AppName,
		"Version":   constants.Version,
		"BuildTime": utils.Date.CurrentTime(),
	})
}

func (_self *DefaultCtrl) Ping(c *gin.Context) {
	c.String(200, "pong")
}

func (_self *DefaultCtrl) Health(c *gin.Context) {
	c.String(200, "ok")
}

func (_self *DefaultCtrl) Version(c *gin.Context) {
	c.String(200, constants.Version)
}
