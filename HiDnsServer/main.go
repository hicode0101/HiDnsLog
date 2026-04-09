package main

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/module"
	"HiDnsServer/services"
	"embed"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/kardianos/service"
)

var (
	appName     = ""
	serviceName = ""
	//go:embed console
	consoleFiles embed.FS
	AppCmdS      = new(AppCmd)

	httpServers  []*module.HttpServer
	httpsServers []*module.HttpsServer
)

func init() {

	appName = services.ConfigS.AppName
	serviceName = services.ConfigS.ServiceName

	logger.Info("Ready to start", serviceName)

	//Service 接口的主要方法 Run、Start、Stop、Restart、Install、Uninstall

	//配置服务的显示信息
	serviceConfig := &service.Config{
		Name:        serviceName,
		DisplayName: "HiDnsLog",
		Description: "HiDnsLog for WhiteHats",
	}

	//执行程序的路径，如果不设置，则为当前程序
	//serviceConfig.Executable = "/opt/StartUp.sh"
	//注册到服务中，启动时需要带的参数

	workPath, _ := os.Getwd()
	serviceConfig.WorkingDirectory = workPath

	serviceConfig.Arguments = []string{"run"}

	var err error
	AppCmdS.Serv, err = service.New(AppCmdS, serviceConfig)
	if err != nil {
		logger.Error("", err)
	}

	//slogger, err := AppCmdS.Serv.Logger(nil)
	//if err != nil {
	//	logger.Error("Service.Logger error", err)
	//} else {
	//	slogger.Warning("Service init")
	//}
}

/*
部署服务时，建议设置服务器的时区

设置时区
# sudo timedatectl set-timezone Asia/Shanghai

查看当前系统设置的时区（一般默认为 UTC）
# cat /etc/timezone
*/
func main() {

	flag.Parse()

	fmt.Println("-----------------------")
	fmt.Println(logger.BrightGreen.Format("HiDnsLog		" + constants.Version))
	fmt.Println(logger.BrightBlack.Format("[By HiCode0101]"))
	fmt.Println(logger.BrightBlack.Format("https://github.com/hicode0101/HiTools"))
	fmt.Println("-----------------------")

	defer logger.Sync()

	logger.Info("HiDnsLog starting ...")

	//支持的参数有 run , start ,  stop ,  restart ,  install ,  uninstall
	//fmt.Println(flag.Args())

	action := "run"
	args := flag.Args()
	if len(args) >= 1 {
		action = args[0]
	}

	logger.Debug("arg：", action)

	//识别执行参数
	AppCmdS.CmdHandler(action)

}

func runHttpModule() {
	if services.HttpConfigS.HttpModule != "on" {
		logger.HttpWarn("HttpModule 状态不为 on，不启动该模块！")
		return
	}

	for _, _webServer := range services.HttpConfigS.WebServers {
		if _webServer.ServerType == "HTTPS" {
			go runHttpsServer(_webServer)
		} else {
			//HTTP
			go runHttpServer(_webServer)
		}
	}
}

func runHttpServer(config *models.WebServer) {
	server := new(module.HttpServer)
	server.TargetServers = make(map[string]*models.TargetServer)
	server.Addr = config.ListenAddr

	for _, v := range config.RealServers {
		targetServer := new(models.TargetServer)

		targetServer.HostName = v.HostName
		targetServer.ServerHandler = getHandlerBySType(v)

		server.TargetServers[v.HostName] = targetServer

	}

	server.ReadyToWork()

	httpServers = append(httpServers, server)

	logger.HttpInfo("A http server starting on ", config.ListenAddr)

	err := server.StartServer()

	if err != nil {
		logger.Warn(err.Error())

	}

}

func runHttpsServer(config *models.WebServer) {

	server := new(module.HttpsServer)
	server.TargetServers = make(map[string]*models.TargetServer)
	server.TlsServers = make(map[string]*models.TlsServer)
	server.Addr = config.ListenAddr

	server.DefaultHandler = module.DefaultHandler()

	for _, v := range config.RealServers {

		targetServer := new(models.TargetServer)

		targetServer.HostName = v.HostName
		targetServer.ServerHandler = getHandlerBySType(v)

		server.TargetServers[v.HostName] = targetServer

		server.TlsServers[v.HostName] = &models.TlsServer{HostName: v.HostName, CertFile: v.CertFile, KeyFile: v.KeyFile}

	}

	server.ReadyToWork()

	httpsServers = append(httpsServers, server)

	logger.HttpInfo("A https server starting on ", config.ListenAddr)

	err := server.StartServer()

	if err != nil {
		logger.Warn(err.Error())
	}
}

func getHandlerBySType(v *models.RealServer) http.HandlerFunc {
	switch v.SType {
	case "redirect":
		return module.RedirectHandler(v.Redirect)
	case "static":
		return module.StaticV2Handler(v.Static)
	case "text":
		return module.TextHandler(v.Text)
	default:
		return module.DefaultHandler()
	}
}
