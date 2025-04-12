package main

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"embed"
	"flag"
	"fmt"
	"github.com/kardianos/service"
	"os"
)

var (
	appName     = ""
	serviceName = ""
	//go:embed console
	consoleFiles embed.FS
	AppCmdS      = new(AppCmd)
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
