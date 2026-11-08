package services

import (
	"time"
)

// 登录安全策略（防恶意爆破用户名/密码）：
// 连续失败 10 次立即锁定 1 小时，锁定窗口内禁止登录；
// 登录成功清空失败计数；锁定过期后计数重置，重新计满 10 次才会再次锁定。
// 相比旧版（首次失败起 1 小时窗口内计满即锁、时间差手工计算，且提示文案的
// "剩余次数 10" 与实际阈值 5 相互矛盾），这里以"第 10 次失败时刻"为起点
// 锁定 1 小时，语义清晰且与提示一致
const (
	LoginMaxFail      = 10
	LoginLockDuration = time.Hour
)

// HTTP 捕获模块常量（站点形态/监听类型与原 http.json 取值保持一致）
const (
	//HttpSiteDefaultHost 兜底站点主机头：未命中任何站点时响应它
	HttpSiteDefaultHost = "<default>"
	//监听类型：站点归属 HTTP 或 HTTPS 监听
	HttpSiteListenHTTP  = "HTTP"
	HttpSiteListenHTTPS = "HTTPS"
	//站点形态：静态目录 / 固定文本 / 跳转
	HttpSiteTypeStatic   = "static"
	HttpSiteTypeText     = "text"
	HttpSiteTypeRedirect = "redirect"
	//HttpCertDirName 证书主目录：在线选择与证书加载都限定在该目录内（程序根目录下）
	HttpCertDirName = "sslcert"
	//HttpCaptureStopTimeout 停止监听时等待在途请求完成的超时
	HttpCaptureStopTimeout = 3 * time.Second
)
