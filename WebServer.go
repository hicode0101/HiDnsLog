package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"HiDnsLog/controller"
	"HiDnsLog/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
)

// WebServer Gin Web 服务器：中间件、模板、静态资源、SPA 托管、路由注册
type WebServer struct {
	BindAddr string
}

// StartWebServer 构建并运行 Web 服务器（阻塞）
func (_self *WebServer) StartWebServer() {

	router := gin.Default()

	//全局中间件：给所有响应添加 X-Server 头
	router.Use(func(c *gin.Context) {
		c.Header("X-Server", services.ConfigS.AppName+" Web")
		c.Next()
	})

	//CORS：控制台可能经反代或独立域名访问（与旧版一致放行全部来源）
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	corsConfig.MaxAge = 30 * time.Minute
	router.Use(cors.New(corsConfig))

	router.Delims("{.{", "}.}")
	router.SetFuncMap(template.FuncMap{
		"formatAsDate": _self.formatAsDate,
		"GetMapVal":    _self.GetMapVal,
	})
	router.LoadHTMLGlob("./templates/**/*")

	//静态资源目录
	router.Static("/static", "./static")

	_self.RegisteRouter(router)

	//前后端分离模式：web-src/dist 已构建时由后端托管前端产物并 SPA 回退（AGENTS.md 第 9 节）
	_self.setupWebDist(router)

	logger.Info("Web server starting on ", _self.BindAddr)

	//这里会阻塞
	err := router.Run(_self.BindAddr)
	if err != nil {
		logger.Error("Web server start error: ", err)
	}
}

// RegisteRouter 控制器自注册模式：逐个 RegisterRouter
func (_self *WebServer) RegisteRouter(router *gin.Engine) {
	new(controller.DefaultCtrl).RegisterRouter(router)
	new(controller.AuthCtrl).RegisterRouter(router)
	new(controller.SysApiCtrl).RegisterRouter(router)
	new(controller.DnsApiCtrl).RegisterRouter(router)
	new(controller.WsCtrl).RegisterRouter(router)
	new(controller.AgentApiCtrl).RegisterRouter(router)
}

// setupWebDist 托管前端构建产物 web-src/dist（AGENTS.md 第 9 节）。
// 静态文件直接命中；未命中的前端路由统一回退 index.html（SPA 回退）；
// 产物不存在（未构建/单体模式）时跳过，欢迎页仍由 DefaultCtrl 的 SSR 模板提供
func (_self *WebServer) setupWebDist(router *gin.Engine) {

	distDir := services.WebDistDir()
	if distDir == "" {
		return
	}

	absDist, err := filepath.Abs(distDir)
	if err != nil {
		logger.Error("Resolve web dist dir error: ", err)
		return
	}
	indexFile := filepath.Join(absDist, "index.html")

	router.NoRoute(func(c *gin.Context) {
		//API 与 WS 路径不做 SPA 回退，保持 JSON 404 语义
		reqPath := c.Request.URL.Path
		if strings.HasPrefix(reqPath, "/api/") || strings.HasPrefix(reqPath, "/agent/") || strings.HasPrefix(reqPath, "/ws/") {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
			return
		}

		//防目录穿越：仅允许 dist 目录内的文件被访问
		target := filepath.Clean(filepath.Join(absDist, reqPath))
		if target != absDist && !strings.HasPrefix(target, absDist+string(os.PathSeparator)) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
			return
		}
		//静态文件命中直接返回；目录或未命中路径回退 index.html
		if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
			c.File(target)
			return
		}
		c.File(indexFile)
	})

	logger.Info("Web dist serving from ", distDir)
}

func (_self *WebServer) formatAsDate(t time.Time) string {
	year, month, day := t.Date()
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}

func (_self *WebServer) GetMapVal(mapData map[string]interface{}, key string) interface{} {
	if val, ok := mapData[key]; ok {
		return val
	}
	return nil
}
