package module

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"context"
	"fmt"
	"net/http"
	"strings"
)

type HttpServer struct {
	server         *http.Server
	Addr           string
	TargetServers  map[string]*models.TargetServer
	DefaultHandler http.Handler
	Web404Handler  http.Handler
}

func (_self *HttpServer) ReadyToWork() {

	_self.DefaultHandler = DefaultHandler()
	_self.Web404Handler = Web404Handler()

}

func (_self *HttpServer) HandleAllRequest(w http.ResponseWriter, r *http.Request) {

	logger.HttpDebug("Req：", fmt.Sprint("http://", r.Host, r.RequestURI), " [", r.Method, "] ", r.Proto, " Ip：", GetRemoteIP(r))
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

	} else if wildServer, okWild := _self.FindByWildHost(reqHost); okWild {
		//如果符合泛主机头
		wildServer.ServerHandler.ServeHTTP(w, r)
		return

	} else if defaultServer, okDefault := _self.TargetServers["<default>"]; okDefault {
		//如果配置了默认站点
		defaultServer.ServerHandler.ServeHTTP(w, r)
		return

	} else {
		//都没有匹配到的时候，显示的默认页面
		//_self.DefaultHandler.ServeHTTP(w, r)
		_self.Web404Handler.ServeHTTP(w, r)

	}

}

func (_self *HttpServer) FindByWildHost(reqHost string) (*models.TargetServer, bool) {
	//支持 泛域名 主机头
	for k, v := range _self.TargetServers {
		if utils.String.EndsWith(reqHost, fmt.Sprint(".", k)) {
			return v, true
		}
	}

	return nil, false
}

func (_self *HttpServer) StartServer() error {

	//
	//_self.server = &http.Server{Addr: _self.Addr, Handler: http.HandlerFunc(_self.ForceHttps)}
	_self.server = &http.Server{Addr: _self.Addr, Handler: http.HandlerFunc(_self.HandleAllRequest)}
	//_self.server = &http.Server{Addr: _self.Addr, ErrorLog: errLog, Handler: http.HandlerFunc(_self.HandleAllRequest)}

	return _self.server.ListenAndServe()
}

func (_self *HttpServer) StopServer() error {

	return _self.server.Shutdown(context.Background())
}
