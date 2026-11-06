package main

import (
	"fmt"
	"os"

	"HiDnsLog/constants"
	"HiDnsLog/services"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-service"
)

var (
	appName     = ""
	serviceName = ""
	AppCmdS     = new(AppCmd)
	AppS        *goservice.App
)

func init() {
	appName = services.ConfigS.AppName
	serviceName = services.ConfigS.ServiceName

	logger.Info("Ready to start ", serviceName)

	//服务进程工作目录
	workPath, _ := os.Getwd()

	var err error
	//配置服务的显示信息并注册业务任务
	AppS, err = goservice.New(
		goservice.WithName(serviceName),
		goservice.WithDisplayName(appName),
		goservice.WithDescription(services.ConfigS.ServiceDesc),
		goservice.WithWorkingDirectory(workPath),
		goservice.WithTask(AppCmdS),
	)
	if err != nil {
		logger.Error("", err)
		os.Exit(1)
	}
}

func main() {

	fmt.Println("-----------------------")
	fmt.Println(logger.BrightGreen.Format("HiDnsLog		" + constants.Version))
	fmt.Println(logger.BrightBlack.Format("[DNS Log Platform for WhiteHats]"))
	fmt.Println("-----------------------")

	defer func() {
		err := logger.Sync()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}()

	logger.Info("HiDnsLog starting ...")

	//支持的参数有 init , run , start , stop , restart , install , uninstall , status
	//无参数时等价于 run（前台运行）
	logger.Debug("arg：", os.Args[1:])

	//识别执行参数并分发命令
	err := AppS.Run(os.Args[1:])
	if err != nil {
		logger.Error("AppS.Run error: ", err)

		//主动、优雅退出
		os.Exit(1)
	}
}
