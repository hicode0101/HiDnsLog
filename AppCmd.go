package main

import (
	"context"

	"HiDnsLog/constants"
	"HiDnsLog/services"

	"github.com/hicode0101/go-logger"
	goservice "github.com/hicode0101/go-service"
)

// AppCmd 作为服务的业务任务，实现了 goservice 的 Task 接口
type AppCmd struct{}

// Init 可选：在 显式 init 命令 与 install 前被调用，实现必须满足幂等
func (_self *AppCmd) Init(app *goservice.App) error {
	logger.Info("AppCmd.Init...")
	return nil
}

// Run 启动服务时触发（前台运行与系统服务模式统一入口），需要阻塞执行，
// 收到停止信号（ctx 取消）后尽快返回。
// 业务主体：DNS 解析服务 + HTTP 捕获模块 + Web 控制台 三者并行运行
func (_self *AppCmd) Run(ctx context.Context) error {
	logger.Info("AppCmd.Run, serviceName: ", serviceName)

	//DNS 解析服务（UDP/TCP 同端口），内部已做监听失败兜底，不阻断其它模块
	services.DnsServerS.BindAddr = services.ConfigS.DnsServerAddr
	go services.DnsServerS.StartServer()

	//HTTP 捕获模块（后台站点管理，HttpCaptureModule=on 时自动拉起；控制台可运行时启停）
	go func() {
		if services.ConfigS.HttpCaptureModule != "on" {
			logger.Info("HttpCapture module is off, skip")
			return
		}
		if err := services.HttpCaptureS.Start(); err != nil {
			//监听失败不阻断其它模块（可用性优先，与 DNS 服务同策略）
			logger.Error("HttpCapture auto start error: ", err)
		}
	}()

	//Web 控制台
	webServer := &WebServer{BindAddr: services.ConfigS.WebServerAddr}
	go webServer.StartWebServer()

	logger.Info("HiDnsLog ", constants.Version, " started!")

	//阻塞运行，等待停止信号（Ctrl+C / SIGTERM / 服务停止）
	<-ctx.Done()

	logger.Info("App stopping ...")
	return nil
}

// Stop 停止服务时的最后清理钩子（ctx 取消后调用），不要有阻塞代码
func (_self *AppCmd) Stop() error {
	logger.Info("AppCmd.Stop, serviceName: ", serviceName)
	return nil
}
