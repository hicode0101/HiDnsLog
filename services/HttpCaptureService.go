package services

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
)

// HttpCaptureService HTTP 捕获模块（配合 DNS 打点使用）：
// 依据后台站点配置（t_http_site，经 HttpSiteS 加载）在 HTTP/HTTPS 两个监听上
// 搭建响应站点，主机头支持 精确匹配 / 泛主机头（*.example.com） / <default> 默认站点，
// 站点形态支持 静态目录 / 固定文本 / 跳转 三种；
// 命中请求按站点 NeedLog 落库（t_http_log）并经 WS 实时推送。
//
// 生命周期：进程启动时 HttpCaptureModule=on 自动 Start；后台管理可运行时
// Start/Stop（开关持久化到 config.json）；站点与监听地址变更时自动 Restart。
// Start 同步绑定端口，绑定失败（端口占用等）直接把错误返回给调用方
type HttpCaptureService struct {
	mu        sync.Mutex
	running   bool
	servers   []*http.Server
	listeners []net.Listener
}

// httpSiteRoute 站点路由项：预构建 handler，请求路径零构造开销
type httpSiteRoute struct {
	site    *models.HttpSite
	handler http.Handler
}

// Start 启动 HTTP/HTTPS 两个监听（地址取 config.json，空串跳过该监听）。
// 模块已在运行时幂等返回 nil
func (_self *HttpCaptureService) Start() error {
	_self.mu.Lock()
	defer _self.mu.Unlock()

	if _self.running {
		return nil
	}

	//启用站点按监听类型分组，作为路由数据源快照
	sites := HttpSiteS.ListEnabled()
	httpSites := make([]*models.HttpSite, 0, len(sites))
	httpsSites := make([]*models.HttpSite, 0, len(sites))
	for _, site := range sites {
		if site.ListenType == HttpSiteListenHTTPS {
			httpsSites = append(httpsSites, site)
		} else {
			httpSites = append(httpSites, site)
		}
	}

	//同步绑定端口：把绑定错误（端口占用、无权限等）直接返回给调用方；
	//中途失败时释放已绑定的监听，不留半运行状态
	var servers []*http.Server
	var listeners []net.Listener

	if addr := strings.TrimSpace(ConfigS.HttpCaptureAddr); addr != "" {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			_self.closeListeners(listeners)
			return fmt.Errorf("http listen %s error: %w", addr, err)
		}
		listeners = append(listeners, ln)
		servers = append(servers, &http.Server{
			Handler: _self.buildSitesHandler(httpSites),
		})
	}

	if addr := strings.TrimSpace(ConfigS.HttpCaptureHttpsAddr); addr != "" {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			_self.closeListeners(listeners)
			return fmt.Errorf("https listen %s error: %w", addr, err)
		}
		listeners = append(listeners, ln)
		servers = append(servers, &http.Server{
			Handler:   _self.buildSitesHandler(httpsSites),
			TLSConfig: _self.buildTlsConfig(httpsSites),
		})
	}

	for i, server := range servers {
		_self.serve(server, listeners[i])
	}

	_self.servers = servers
	_self.listeners = listeners
	_self.running = true

	logger.Info("HttpCapture module started, http: ", ConfigS.HttpCaptureAddr,
		" https: ", ConfigS.HttpCaptureHttpsAddr, " sites: ", len(sites))
	return nil
}

// Stop 优雅停止全部监听：等待在途请求完成（超时兜底）
func (_self *HttpCaptureService) Stop() error {
	_self.mu.Lock()
	defer _self.mu.Unlock()

	if !_self.running {
		return nil
	}

	//优雅关闭：停止接新连接并等待在途请求完成
	ctx, cancel := context.WithTimeout(context.Background(), HttpCaptureStopTimeout)
	defer cancel()
	for _, server := range _self.servers {
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("HttpCapture server shutdown error: ", err)
		}
	}

	//超时强返时监听可能仍开着，这里兜底关闭（已关闭的 listener 返回错误忽略即可）
	_self.closeListeners(_self.listeners)

	_self.servers = nil
	_self.listeners = nil
	_self.running = false

	logger.Info("HttpCapture module stopped")
	return nil
}

// Restart 重启监听使站点/监听地址配置生效；未运行时不做任何事
func (_self *HttpCaptureService) Restart() error {
	if !_self.IsRunning() {
		return nil
	}

	if err := _self.Stop(); err != nil {
		return err
	}
	return _self.Start()
}

// IsRunning 模块是否运行中
func (_self *HttpCaptureService) IsRunning() bool {
	_self.mu.Lock()
	defer _self.mu.Unlock()
	return _self.running
}

// serve 在独立 goroutine 中跑 Accept 循环；Stop 触发的 ErrServerClosed 不算错误
func (_self *HttpCaptureService) serve(server *http.Server, ln net.Listener) {
	go func() {
		var serveErr error
		if server.TLSConfig != nil {
			//证书全部来自 TLSConfig.GetCertificate 动态匹配，故传空串
			serveErr = server.ServeTLS(ln, "", "")
		} else {
			serveErr = server.Serve(ln)
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error("HttpCapture server error: ", serveErr)
		}
	}()
}

// closeListeners 关闭监听（已关闭的返回错误忽略）
func (_self *HttpCaptureService) closeListeners(listeners []net.Listener) {
	for _, ln := range listeners {
		_ = ln.Close()
	}
}

// buildSitesHandler 按启用站点构建主机头路由 handler：
// 精确匹配 → 泛主机头后缀匹配 → <default> 默认站点 → 内联 404。
// handler 闭包持有站点快照，配置变更经 Restart 整体重建
func (_self *HttpCaptureService) buildSitesHandler(sites []*models.HttpSite) http.Handler {
	exact := make(map[string]*httpSiteRoute)
	var wilds []*httpSiteRoute
	var defaultRoute *httpSiteRoute

	for _, site := range sites {
		route := &httpSiteRoute{site: site, handler: _self.buildSiteHandler(site)}
		if site.HostName == HttpSiteDefaultHost {
			defaultRoute = route
			continue
		}
		if strings.HasPrefix(site.HostName, "*.") {
			wilds = append(wilds, route)
			continue
		}
		exact[site.HostName] = route
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqHost := NormalizeHttpHostName(r.Host)

		w.Header().Set("X-Server", "HiDnsLog")

		route := exact[reqHost]
		if route == nil {
			//泛主机头：*.example.com 命中 xxx.example.com（HostName[1:] 即 ".example.com"）
			for _, wild := range wilds {
				if strings.HasSuffix(reqHost, wild.site.HostName[1:]) {
					route = wild
					break
				}
			}
		}
		if route == nil {
			route = defaultRoute
		}

		//包装 ResponseWriter 捕获状态码，供请求日志记录
		recorder := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		if route != nil {
			route.handler.ServeHTTP(recorder, r)
		} else {
			//未命中任何站点
			recorder.Header().Set("Content-Type", "text/html; charset=utf-8")
			recorder.WriteHeader(http.StatusNotFound)
			_, _ = recorder.Write([]byte(capture404Html))
		}

		//按站点开关记录请求日志：与 DNS 日志同语义（落库 + WS 广播）；
		//r.TLS 非 nil 表示请求经 HTTPS 监听进入，否则为 HTTP 监听
		if route != nil && route.site.NeedLog {
			listenType := HttpSiteListenHTTP
			if r.TLS != nil {
				listenType = HttpSiteListenHTTPS
			}
			HttpLogS.Save(reqHost, r.Method, r.URL.RequestURI(), r.Proto, listenType, clientIP(r), r.UserAgent(), recorder.code)
		}
	})
}

// buildSiteHandler 按站点配置构造 handler（静态/文本/跳转三种形态）
func (_self *HttpCaptureService) buildSiteHandler(site *models.HttpSite) http.Handler {
	switch site.SType {
	case HttpSiteTypeText:
		textConfig := site.Text
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if textConfig.ContentType != "" {
				w.Header().Set("Content-Type", textConfig.ContentType)
			}
			statusCode := textConfig.StatusCode
			if statusCode == 0 {
				statusCode = http.StatusOK
			}
			w.WriteHeader(statusCode)
			_, _ = w.Write([]byte(textConfig.TextContent))
		})

	case HttpSiteTypeRedirect:
		redirectConfig := site.Redirect
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			targetURL := redirectConfig.TargetUrl

			//保留原始请求路径
			if redirectConfig.PreservePath {
				targetURL = strings.TrimSuffix(targetURL, "/") + r.URL.Path
			}
			//保留原始请求查询参数
			if redirectConfig.PreserveQuery && r.URL.RawQuery != "" {
				if strings.Contains(targetURL, "?") {
					targetURL += "&" + r.URL.RawQuery
				} else {
					targetURL += "?" + r.URL.RawQuery
				}
			}

			code := redirectConfig.RedirectCode
			if code == 0 {
				code = http.StatusFound
			}
			http.Redirect(w, r, targetURL, code)
		})

	default:
		//static：静态目录站点
		staticConfig := site.Static
		webRoot := staticConfig.WebRoot
		if webRoot == "" {
			webRoot = "./html"
		}
		fileServer := http.FileServer(http.Dir(webRoot))
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//根路径访问默认首页
			if staticConfig.DefaultPage != "" && (r.URL.Path == "" || r.URL.Path == "/") {
				r.URL.Path = "/" + staticConfig.DefaultPage
			}
			//ListDir=false 时目录访问一律 404（防目录列举）
			if !staticConfig.ListDir && isDirectoryPath(webRoot, r.URL.Path) {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			fileServer.ServeHTTP(w, r)
		})
	}
}

// buildTlsConfig HTTPS 监听的 TLS 配置：按站点加载证书，SNI 动态匹配 + 默认证书兜底
func (_self *HttpCaptureService) buildTlsConfig(sites []*models.HttpSite) *tls.Config {
	certMap := make(map[string]*tls.Certificate)
	var defaultCert *tls.Certificate

	for _, site := range sites {
		if site.CertFile == "" || site.KeyFile == "" {
			continue
		}
		//证书路径限定在 sslcert 主目录内解析（与在线选择共用约束，拒绝越界路径）
		certPath, err := ResolveCertFilePath(site.CertFile)
		if err != nil {
			logger.Error("Resolve cert path error: ", err, " host: ", site.HostName)
			continue
		}
		keyPath, err := ResolveCertFilePath(site.KeyFile)
		if err != nil {
			logger.Error("Resolve key path error: ", err, " host: ", site.HostName)
			continue
		}
		cert, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			logger.Error("Load tls cert error: ", err, " host：", site.HostName)
			continue
		}
		certMap[site.HostName] = &cert
		logger.Info("Cert loaded: ", site.HostName)
	}

	//默认证书：sslcert/default.crt|key（未命中 SNI 时兜底）
	if cert, err := tls.LoadX509KeyPair(
		resolveDataPath("./"+HttpCertDirName+"/default.crt"),
		resolveDataPath("./"+HttpCertDirName+"/default.key"),
	); err == nil {
		defaultCert = &cert
	} else {
		logger.Warn("Default cert load failed, https sites without matched SNI will fail: ", err)
	}

	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		GetCertificate: func(info *tls.ClientHelloInfo) (*tls.Certificate, error) {
			if cert, ok := certMap[strings.ToLower(info.ServerName)]; ok {
				return cert, nil
			}
			if defaultCert != nil {
				return defaultCert, nil
			}
			return nil, fmt.Errorf("cert not found for SNI: %s", info.ServerName)
		},
	}
}

// statusRecorder 包装 ResponseWriter 捕获响应状态码（HTTP 请求日志用）
type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (_self *statusRecorder) WriteHeader(code int) {
	_self.code = code
	_self.ResponseWriter.WriteHeader(code)
}

// isDirectoryPath 探测 URL 路径是否指向 WebRoot 内的目录（ListDir=false 时用于拒绝目录列举）
func isDirectoryPath(webRoot string, urlPath string) bool {
	//前置 "/" 让 path.Clean 锚定根，杜绝 ".." 越界（与 net/http 内部同款手法）
	cleaned := path.Clean("/" + urlPath)
	if cleaned == "/" {
		return true
	}

	info, err := os.Stat(filepath.Join(webRoot, filepath.FromSlash(cleaned)))
	return err == nil && info.IsDir()
}

// clientIP 提取客户端真实 IP（处理反向代理/CDN 场景）
func clientIP(req *http.Request) string {
	//优先从 X-Forwarded-For 头获取（若前端有CDN/负载均衡）
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.Split(xff, ",")[0]
	}
	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	ip, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}
	return ip
}

// capture404Html 未命中站点时返回的默认 404 页面（内联，避免外部文件依赖）
var capture404Html = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>404 Not Found</title></head>
<body><center><h1>404 Not Found</h1><hr>HiDnsLog</center></body></html>`
