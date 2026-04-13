package module

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type HttpsServer struct {
	server         *http.Server
	Addr           string
	TargetServers  map[string]*models.TargetServer
	DefaultHandler http.Handler
	TlsServers     map[string]*models.TlsServer
	defaultCert    *tls.Certificate
	certMap        map[string]*tls.Certificate
}

func (_self *HttpsServer) ReadyToWork() {
	//
	_self.DefaultHandler = DefaultHandler()

	//
	_self.certMap = make(map[string]*tls.Certificate)
	_self.LoadTlsCertFiles()
	//
	_self.LoadDefaultTlsCert()

}

func (_self *HttpsServer) LoadDefaultTlsCert() {
	defaultCertFile := "./sslcert/default.crt"
	defaultKeyFile := "./sslcert/default.key"
	cert, err := tls.LoadX509KeyPair(defaultCertFile, defaultKeyFile)
	if err != nil {
		logger.HttpError("load tls server error:", err)
		logger.HttpWarn("default cert load failed：", " cert files：", defaultCertFile, defaultKeyFile)
	} else {
		_self.defaultCert = &cert
		logger.HttpDebug("default cert load success：", " cert files：", defaultCertFile, defaultKeyFile, " Issued：", cert.Leaf.NotBefore, " Expired：", cert.Leaf.NotAfter)
	}

	logger.HttpInfo("----------------------------------------")
}

func (_self *HttpsServer) LoadTlsCertFiles() {
	//加载域名对应的证书
	for _, tlsServer := range _self.TlsServers {
		cert, err := tls.LoadX509KeyPair(tlsServer.CertFile, tlsServer.KeyFile)
		if err != nil {
			logger.HttpError("load tls server error:", err)
			logger.HttpWarn("cert load failed：", tlsServer.HostName, " cert files：", tlsServer.CertFile, tlsServer.KeyFile)
		} else {
			_self.certMap[tlsServer.HostName] = &cert
			logger.HttpDebug("cert load success：", tlsServer.HostName, " cert files：", tlsServer.CertFile, tlsServer.KeyFile, " Issued：", cert.Leaf.NotBefore, " Expired：", cert.Leaf.NotAfter)
		}

	}
}

func (_self *HttpsServer) HandleAllRequest(w http.ResponseWriter, r *http.Request) {
	logger.HttpDebug("Req：", fmt.Sprint("https://", r.Host, r.RequestURI), " [", r.Method, "] ", r.Proto, " Ip：", GetRemoteIP(r))
	logger.HttpDebug("User-Agent：", r.Header.Get("User-Agent"))
	logger.HttpInfo("----------------------------------------")

	//
	reqHost := r.Host
	if strings.Contains(reqHost, ":") {
		reqHost = strings.Split(reqHost, ":")[0]
	}

	w.Header().Set("X-Server", "HiDnsLog Server")
	//
	if targetServer, ok := _self.TargetServers[reqHost]; ok {

		targetServer.ServerHandler.ServeHTTP(w, r)
		return

	} else {
		//默认页面
		_self.DefaultHandler.ServeHTTP(w, r)
	}

}

func (_self *HttpsServer) GetCertificate(info *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if cert, ok := _self.certMap[info.ServerName]; ok {
		return cert, nil
	} else {
		if _self.defaultCert != nil {
			return _self.defaultCert, nil
		}
		//logger.Warn("HttpsServer cert not found:", info.ServerName)
		return nil, errors.New("HttpsServer cert not found:" + info.ServerName)
	}
}

func (_self *HttpsServer) _StartServer() error {

	//
	//_self.server = &http.Server{Addr: _self.Addr, Handler: http.HandlerFunc(_self.HandleAllRequest)}

	//return _self.server.ListenAndServeTLS(_self.CertFile, _self.KeyFile)
	return nil
}

func (_self *HttpsServer) StartServer() error {

	//
	tlsConfig := &tls.Config{
		// 动态证书匹配回调
		GetCertificate: _self.GetCertificate,
		// 生产级优化：指定 TLS 版本（禁用老旧版本）
		MinVersion: tls.VersionTLS12,
		MaxVersion: tls.VersionTLS13,
		// 配置加密套件（优先选择安全套件）
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
			// 兼容层：AES-CBC（仅用于老旧客户端，风险略高，尽量少用）
			//tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256,
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
		},
		// 椭圆曲线偏好（优先选择高性能的 ECC 曲线）
		CurvePreferences: []tls.CurveID{
			tls.CurveP256,
			tls.CurveP384,
			tls.X25519,
		},
	}

	_self.server = &http.Server{
		Addr:         _self.Addr,
		Handler:      http.HandlerFunc(_self.HandleAllRequest),
		TLSConfig:    tlsConfig,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	//通过 GetCertificate 动态使用证书文件时，下面的 certfile 参数可以传空
	return _self.server.ListenAndServeTLS("", "")

}

func (_self *HttpsServer) StopServer() error {

	return _self.server.Shutdown(context.Background())
}
