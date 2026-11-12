package models

// Config 应用配置结构体，json tag 与 config.json 键严格一致（PascalCase）。
// 新增配置项的唯一路径：此处加字段 → config.json 加键 → 业务代码经 services.ConfigS 访问
type Config struct {
	AppName     string `json:"AppName"`
	ServiceName string `json:"ServiceName"`
	ServiceDesc string `json:"ServiceDesc"`
	//控制台 Web 监听地址，例如 ":8053"
	WebServerAddr string `json:"WebServerAddr"`
	//DNS 服务监听地址（UDP/TCP 同端口），例如 ":53"
	DnsServerAddr string `json:"DnsServerAddr"`
	//本服务器权威 NS 名称，用于引导用户把域名 NS 指向本服务器
	MyNS []string `json:"MyNS"`
	//ApiKey 长度（首次运行自动生成时使用）
	KeyLen int `json:"KeyLen"`
	//Agent API 访问密钥，为空时首次启动自动生成
	ApiKey string `json:"ApiKey"`
	//控制台调试日志开关
	ConsoleDebugLog bool `json:"ConsoleDebugLog"`
	//未命中本地域名时是否转发给上游 DNS
	NeedDnsForward bool `json:"NeedDnsForward"`
	//上游 DNS 服务器列表（轮询 + 故障切换）
	DnsForwardTo []*DnsUpstream `json:"DnsForwardTo"`
	//是否缓存上游转发应答（按记录 TTL 失效）
	DnsForwardCache bool `json:"DnsForwardCache"`
	//DNS 日志/系统日志保留天数，超过自动清理，<=0 时默认 30 天
	LogRetentionDays int `json:"LogRetentionDays"`
	//HTTP 捕获模块开关："on" 时进程启动自动拉起，后台 start/stop 同步改写此开关
	HttpCaptureModule string `json:"HttpCaptureModule"`
	//HTTP 捕获模块 HTTP 监听地址，例如 ":80"
	HttpCaptureAddr string `json:"HttpCaptureAddr"`
	//HTTP 捕获模块 HTTPS 监听地址，例如 ":443"
	HttpCaptureHttpsAddr string `json:"HttpCaptureHttpsAddr"`
	//登录页图形验证码开关（管理员功能→系统设置→验证码 可调整）
	CaptchaEnabled bool `json:"CaptchaEnabled"`
	//验证码类型："alpha" 数字+字母；"chinese" 中文（拼音注音字体渲染）
	CaptchaType string `json:"CaptchaType"`
	//数据库类型："sqlite"（默认，可留空）/ "mysql" / "postgres"；切换后重启生效
	DbType string `json:"DbType"`
	//mysql/postgres 连接 DSN（标准格式）；DbType=sqlite 时不识别该参数
	DbUrl string `json:"DbUrl"`
}

// DnsUpstream 上游 DNS 服务器
type DnsUpstream struct {
	DnsServer string `json:"DnsServer"`
	DnsPort   string `json:"DnsPort"`
}
