package services

import (
	"HiDnsLog/models"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"crypto/tls"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// HttpCaptureService HTTP 捕获模块（配合 DNS 打点使用）：
// 依据 http.json 在 80/443 等端口搭建响应站点，主机头支持
// 精确匹配 / 泛主机头（*.example.com） / <default> 默认站点，
// 站点形态支持 静态目录 / 固定文本 / 跳转 三种，访问日志走 go-logger
type HttpCaptureService struct {
	mu          sync.Mutex
	httpServers []*http.Server
	tlsConfig   *tls.Config
}

// Start 启动 HTTP 捕获模块（HttpModule != "on" 时直接跳过）
func (_self *HttpCaptureService) Start() {
	httpConfig := _self.loadConfig()
	if httpConfig == nil || httpConfig.HttpModule != "on" {
		logger.Info("HttpCapture module is off, skip")
		return
	}

	for _, webServer := range httpConfig.WebServers {
		if strings.EqualFold(webServer.ServerType, "HTTPS") {
			go _self.startHttpsServer(webServer)
		} else {
			go _self.startHttpServer(webServer)
		}
	}
}

// loadConfig 加载 http.json；文件缺失时视为模块关闭
func (_self *HttpCaptureService) loadConfig() *models.HttpConfig {
	configPath := resolveDataPath("http.json")
	configData, err := os.ReadFile(configPath)
	if err != nil {
		logger.Info("Read http.json error: ", err, " (http capture module disabled)")
		return nil
	}

	httpConfig := new(models.HttpConfig)
	if err := utils.Json.FromJson(configData, httpConfig); err != nil {
		logger.Error("Parse http.json error: ", err)
		return nil
	}

	return httpConfig
}

// buildHandler 按站点配置构造 handler（仅静态/文本/跳转三种）
func (_self *HttpCaptureService) buildHandler(realServer *models.HttpRealServer) http.Handler {
	switch realServer.SType {
	case "text":
		textConfig := realServer.Text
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

	case "redirect":
		redirectConfig := realServer.Redirect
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
		webRoot := realServer.Static.WebRoot
		if webRoot == "" {
			webRoot = "./html"
		}
		return http.FileServer(http.Dir(webRoot))
	}
}

// buildMux 按主机头构建路由：精确匹配 → 泛主机头后缀匹配 → <default> 默认站点 → 404
func (_self *HttpCaptureService) buildMux(webServer *models.HttpWebServer) http.Handler {
	targetServers := make(map[string]*models.HttpRealServer)
	var wildServers []*models.HttpRealServer
	var defaultServer *models.HttpRealServer

	for _, realServer := range webServer.RealServers {
		if strings.HasPrefix(realServer.HostName, "*") {
			wildServers = append(wildServers, realServer)
			continue
		}
		if realServer.HostName == "<default>" {
			defaultServer = realServer
			continue
		}
		targetServers[strings.ToLower(realServer.HostName)] = realServer
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("HTTP capture: ", fmt.Sprint("http://", r.Host, r.RequestURI), " [", r.Method, "] Ip：", clientIP(r))

		reqHost := strings.ToLower(r.Host)
		if strings.Contains(reqHost, ":") {
			reqHost = strings.Split(reqHost, ":")[0]
		}

		w.Header().Set("X-Server", "HiDnsLog")

		if realServer, ok := targetServers[reqHost]; ok {
			_self.buildHandler(realServer).ServeHTTP(w, r)
			return
		}

		//泛主机头：*.example.com 命中 xxx.example.com
		for _, wildServer := range wildServers {
			suffix := strings.ToLower(wildServer.HostName[1:]) // * → .example.com
			if strings.HasSuffix(reqHost, suffix) {
				_self.buildHandler(wildServer).ServeHTTP(w, r)
				return
			}
		}

		if defaultServer != nil {
			_self.buildHandler(defaultServer).ServeHTTP(w, r)
			return
		}

		//未命中任何站点
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(capture404Html))
	})
}

// startHttpServer 启动一个 HTTP 捕获站点
func (_self *HttpCaptureService) startHttpServer(webServer *models.HttpWebServer) {
	server := &http.Server{
		Addr:    webServer.ListenAddr,
		Handler: _self.buildMux(webServer),
	}

	logger.Info("HTTP capture server on port [", webServer.ListenAddr, "]")
	_self.mu.Lock()
	_self.httpServers = append(_self.httpServers, server)
	_self.mu.Unlock()

	if err := server.ListenAndServe(); err != nil {
		logger.Error("HTTP capture server error: ", err)
	}
}

// startHttpsServer 启动一个 HTTPS 捕获站点：SNI 动态证书匹配 + 默认证书兜底
func (_self *HttpCaptureService) startHttpsServer(webServer *models.HttpWebServer) {
	certMap := make(map[string]*tls.Certificate)
	var defaultCert *tls.Certificate

	for _, realServer := range webServer.RealServers {
		if realServer.CertFile == "" || realServer.KeyFile == "" {
			continue
		}
		cert, err := tls.LoadX509KeyPair(resolveDataPath(realServer.CertFile), resolveDataPath(realServer.KeyFile))
		if err != nil {
			logger.Error("Load tls cert error: ", err, " host：", realServer.HostName)
			continue
		}
		certMap[strings.ToLower(realServer.HostName)] = &cert
		logger.Info("Cert loaded: ", realServer.HostName)
	}

	//默认证书：sslcert/default.crt|key（未命中 SNI 时兜底）
	if cert, err := tls.LoadX509KeyPair(resolveDataPath("./sslcert/default.crt"), resolveDataPath("./sslcert/default.key")); err == nil {
		defaultCert = &cert
	} else {
		logger.Warn("Default cert load failed, https sites without matched SNI will fail: ", err)
	}

	tlsConfig := &tls.Config{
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

	server := &http.Server{
		Addr:      webServer.ListenAddr,
		Handler:   _self.buildMux(webServer),
		TLSConfig: tlsConfig,
	}

	logger.Info("HTTPS capture server on port [", webServer.ListenAddr, "]")
	_self.mu.Lock()
	_self.httpServers = append(_self.httpServers, server)
	_self.mu.Unlock()

	//ListenAndServeTLS 传空串：证书全部来自 TLSConfig.GetCertificate 动态匹配
	if err := server.ListenAndServeTLS("", ""); err != nil {
		logger.Error("HTTPS capture server error: ", err)
	}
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
