package main

import (
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"flag"
	"fmt"
	"github.com/kardianos/service"
	"log"
	"os"
)

var (
	appName     = ""
	serviceName = ""
	AppCmdS     = new(AppCmd)
)

func init() {

	appName = services.ConfigS.AppName
	serviceName = services.ConfigS.ServiceName

	logger.Info("开始运行", serviceName)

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
		log.Fatal(err)
	}
	sLoger, err := AppCmdS.Serv.Logger(nil)
	if err != nil {
		logger.Error("Service.Logger error", err)
		sLoger.Error(err)
	}
}

func main() {

	fmt.Println("-----------------------")
	fmt.Println(logger.BrightGreen.Format("HiDnsLog	v1.0.5"))
	fmt.Println(logger.BrightBlack.Format("[By HiCode0101]"))
	fmt.Println("-----------------------")

	defer logger.Sync()

	logger.Debug("HiDnsLog starting ...")

	flag.Parse()

	//支持的参数有 run , start ,  stop ,  restart ,  install ,  uninstall
	fmt.Println(flag.Args())

	action := "run"
	args := flag.Args()
	if len(args) >= 1 {
		action = args[0]
	}

	defer logger.Sync()

	fmt.Println("----------", utils.Date.GetCurrentTime(), "----------")

	logger.Debug("arg：", action)

	//识别执行参数
	AppCmdS.CmdHandler(action)

}
