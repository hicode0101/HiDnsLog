package main

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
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
		c.Header("X-Server", "HiDnsLog Web")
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

	//模板与静态资源均来自 go:embed 嵌入资源（见 WebEmbed.go），单二进制交付
	router.SetHTMLTemplate(_self.parseEmbeddedTemplates(router))
	router.StaticFS("/static", http.FS(services.WebAssetS.Static))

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
	new(controller.HttpApiCtrl).RegisterRouter(router)
	new(controller.WsCtrl).RegisterRouter(router)
	new(controller.AgentApiCtrl).RegisterRouter(router)
}

// parseEmbeddedTemplates 解析嵌入的 SSR 模板（templates/ 下任意层级的 .html）。
// ParseFS 的模板名为文件基础名，与原 LoadHTMLGlob 行为一致，
// 控制器 c.HTML(..., "index.html") 的调用方式无需改动
func (_self *WebServer) parseEmbeddedTemplates(router *gin.Engine) *template.Template {
	tmpl := template.New("").Delims("{.{", "}.}").Funcs(router.FuncMap)

	//WalkDir 收集任意层级的 .html，避免 glob 模式把目录层级写死
	var tplFiles []string
	walkErr := fs.WalkDir(services.WebAssetS.Templates, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".html") {
			tplFiles = append(tplFiles, path)
		}
		return nil
	})
	if walkErr != nil {
		//模板来自编译期嵌入，读取失败说明二进制损坏，快速失败
		panic(walkErr)
	}

	return template.Must(tmpl.ParseFS(services.WebAssetS.Templates, tplFiles...))
}

// setupWebDist 托管嵌入的前端构建产物（go:embed web-src/dist，AGENTS.md 第 9 节）。
// 静态文件直接命中；未命中的前端路由统一回退 index.html（SPA 回退）；
// 产物未构建（仅嵌入 .embed-keep 占位）时跳过，欢迎页仍由 DefaultCtrl 的 SSR 模板提供
func (_self *WebServer) setupWebDist(router *gin.Engine) {

	if !services.WebAssetS.IsSpaMode() {
		logger.Info("Web dist not embedded, welcome page served by SSR template")
		return
	}
	distFS := services.WebAssetS.Dist

	//index.html 启动时读入内存作为 SPA 回退响应体；no-cache 防止旧页面引用已被清理的哈希资源
	indexHTML, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		logger.Error("Read embedded dist index error: ", err)
		return
	}

	router.NoRoute(func(c *gin.Context) {
		//API 与 WS 路径不做 SPA 回退，保持 JSON 404 语义
		reqPath := c.Request.URL.Path
		if strings.HasPrefix(reqPath, "/api/") || strings.HasPrefix(reqPath, "/agent/") || strings.HasPrefix(reqPath, "/ws/") {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
			return
		}

		//嵌入 FS 路径校验：fs.ValidPath 天然拒绝 ../、前导 / 等非法形态（防目录穿越）
		name := strings.TrimPrefix(reqPath, "/")
		if name != "" && !fs.ValidPath(name) {
			//非法路径（含 .. 等）直接 404，不做 SPA 回退
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
			return
		}

		//静态文件命中直接返回；目录或未命中路径回退 index.html
		if info, statErr := fs.Stat(distFS, name); statErr == nil && !info.IsDir() {
			//assets/ 为内容哈希文件名的构建产物，内容不可变，可放心长缓存
			if strings.HasPrefix(name, "assets/") {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			_self.serveEmbeddedFile(c.Writer, c.Request, distFS, name, info)
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	logger.Info("Web dist serving from embedded assets")
}

// serveEmbeddedFile 用 ServeContent 提供嵌入文件（自动推断 Content-Type、支持 Range 请求）
func (_self *WebServer) serveEmbeddedFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string, info fs.FileInfo) {
	f, openErr := fsys.Open(name)
	if openErr != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	//embed.FS 的文件实现了 io.ReadSeeker；其它 fs 实现兜底为整段拷贝
	if seeker, ok := f.(io.ReadSeeker); ok {
		http.ServeContent(w, r, info.Name(), info.ModTime(), seeker)
		return
	}
	io.Copy(w, f)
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
