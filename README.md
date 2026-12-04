<div align="center">

# HiDnsLog

**面向白帽子的 DNS 解析日志平台 · DNS Log Platform for WhiteHats**

[![Version](https://img.shields.io/badge/version-v2.0.0-blue)](#-快速开始)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org)
[![Build](https://img.shields.io/badge/CGO_ENABLED-0-success)](#-快速开始)
[![Database](https://img.shields.io/badge/SQLite-WAL-003B57?logo=sqlite&logoColor=white)](https://sqlite.org)
[![Platform](https://img.shields.io/badge/Platform-Windows%2010%2B%20%7C%20macOS%20%7C%20Linux-blue)](https://github.com/hicode0101/HiDnsLog)

**一次打点，实时回显**：把测试目标的出网流量（DNS / HTTP）转化为可视化情报，
用于漏洞验证、盲打检测（Blind SSRF / RCE / XXE / SQLi 带外注入）与资产指纹收集。

</div>

---

## 🎯 项目简介

HiDnsLog 是一个**单二进制、零外部依赖**的 DNS 解析日志平台，专为渗透测试与漏洞挖掘场景设计：

- 在权威 NS 服务器上托管你的域名，任何指向 `*.your-domain.com` 的解析请求都会被完整记录；
- 内置 **HTTP 捕获模块**，可在 80/443 端口按主机头搭建响应站点，配合 DNS 打点回显 HTTP 出网行为；
- 自带 **Web 控制台**（Vue 3 + Naive UI），解析日志经 WebSocket 实时推送，中英双语界面；
- 数据落 SQLite（纯 Go 驱动，`CGO_ENABLED=0` 静态编译），域名配置常驻内存缓存，查询热路径零数据库开销。

> ⚠️ **仅供授权的安全测试与安全研究使用**，请遵守当地法律法规，勿用于非法用途。

---

## 🖼 界面预览

| | |
|:---:|:---:|
| **DNS 解析日志 · WebSocket 实时推送** | **域名解析 · 配置增删改查即时生效** |
| ![DNS解析日志](docs/ScreenShot/HiDnsLog-1.png) | ![域名解析配置](docs/ScreenShot/HiDnsLog-2.png) |
| **HTTP 站点 · HTTP 请求日志** | **服务日志 · DNS-后端日志在线 tail** |
| ![HTTP请求日志](docs/ScreenShot/HiDnsLog-3.png) | ![DNS-后端日志](docs/ScreenShot/HiDnsLog-4.png) |

---

## ✨ 功能特性

### DNS 解析服务

| 特性 | 说明 |
|------|------|
| 🌐 UDP / TCP 双协议 | 同端口同时监听，TCP 支持长连接多查询与大报文 |
| 📇 多记录类型 | 支持 `A` / `AAAA` / `CNAME` / `MX` / `TXT` / `NS`，按查询类型规范应答 |
| 🔤 泛域名匹配 | `*.example.com` 命中任意子域，多级泛域名按**最长后缀**优先 |
| 🔁 多目标轮询 | 单条记录可配置多个解析目标，按查询轮询返回 |
| 🧭 权威 NS 应答 | NS 记录按配置应答；托管域名的未配置子域返回 `MyNS` 权威 NS，引导用户将域名 NS 指向本服务器 |
| ↪️ 上游转发 | 未命中本地域名时转发上游（轮询 + 故障切换），可开关、可缓存 |
| 📦 RFC 合规 | EDNS0 回写、UDP 截断置 TC、NODATA 语义、QR=1 报文过滤（防日志投毒） |

### HTTP 捕获模块

- 后台可视化：控制台「HTTP站点」页可**启动 / 停止服务**（开关持久化到 config.json，进程重启自动恢复）、配置 HTTP / HTTPS 监听地址；
- 站点配置存 SQLite（`t_http_site`），增删改即时生效（模块运行中自动重启监听）；
- 支持 **HTTP / HTTPS** 站点，HTTPS 走 **SNI 动态证书匹配** + 默认证书兜底；
- 主机头路由：精确匹配 → 泛主机头（`*.example.com`）→ `<default>` 默认站点；
- 三种站点形态：**static**（静态目录，支持默认页 / 禁止目录列举）/ **text**（固定文本与状态码）/ **redirect**（跳转，可保留路径与查询参数）；
- 请求日志：命中站点（`NeedLog`）的请求落库 `t_http_log` 并经 WebSocket 实时推送，「HTTP站点-HTTP请求日志」选项卡分页检索；每条日志记录进入的监听类型（`ListenType`，HTTP / HTTPS，按 `r.TLS` 判定），列表标签 + 详情弹窗均可见；
- 自动识别 `X-Forwarded-For` / `X-Real-IP`，反代 / CDN 场景下记录客户端真实 IP。

### Web 控制台

- 📡 **实时日志**：DNS 解析日志经 WebSocket 推送（接入快照 + 增量 + 双端心跳 + 断线指数退避重连）；
- 🛠 **域名配置**：增删改查即时生效（落库 + 缓存增量同步，无需重启）；
- ⚡ **快捷功能**：日志统计、转发开关、调试日志开关一键切换；
- 🖥 **DNS-后端日志**：超管可在线 tail 后端运行日志（支持文件轮转），归「服务日志」菜单（HTTP请求日志已并入 HTTP站点 页签）；
- 📊 **服务器信息**：CPU / 内存 / Swap / 磁盘实时采集（gopsutil）；
- 🌏 **中英双语**：`zh-CN` / `en-US` 一键切换；
- 👥 **多用户**：超管 / 普通用户分级，操作日志全量审计。

### 工程化

- 🚀 **单二进制交付**：Web 资源（前端产物 / SSR 模板 / 静态资源）经 `go:embed` 全量打包进主程序，SPA 回退，未构建前端时自动回落 SSR 欢迎页；
- ⚙️ **系统服务化**：`install / start / stop / restart / uninstall / status` 全命令支持（Windows 服务 / systemd / launchd）；
- 🧹 **日志自清理**：DNS 日志与系统日志按保留天数定期清理（默认 30 天，每 6 小时执行一轮）；
- 🔑 **ApiKey 自动生成**：首次启动安全随机生成，供外部 Agent / 脚本调用查询 API。

---

## 🧠 工作原理

```mermaid
flowchart LR
    subgraph Target["🎯 目标主机"]
        P["漏洞触发点<br/>SSRF / RCE / XXE ..."]
    end

    subgraph HiDnsLog["🛰 HiDnsLog 服务端"]
        DNS["DNS 解析服务<br/>UDP/TCP :53"]
        HC["HTTP 捕获模块<br/>:80 / :443"]
        WS["Web 控制台<br/>Gin :8053"]
        CACHE[("域名配置缓存<br/>常驻内存")]
        DB[("SQLite<br/>data/hidns.db")]
        HUB["WS 消息枢纽"]
    end

    subgraph Client["👨‍💻 白帽子浏览器"]
        UI["Vue 3 控制台"]
    end

    P -- "DNS 查询 abc.your-domain.com" --> DNS
    P -- "HTTP 请求 http://abc.your-domain.com" --> HC
    DNS -- "命中配置：记录来源 IP + 域名 + 类型" --> DB
    HC -- "记录主机头 / 路径 / 来源 IP" --> DB
    DNS <--> CACHE
    DB --> HUB -- "WebSocket 实时推送" --> UI
    WS --> CACHE & DB
```

DNS 查询处理流水线（`DnsServerService.ProcessDnsMsg`）：

```
请求进入 → 报文合法性过滤（nil / QR=1 / 非 QUERY）
        → NS 查询特判：精确配置的 NS 记录按配置应答；托管域名未配置子域返回权威 NS（MyNS）
        → 域名配置缓存匹配（精确 → 泛域名最长后缀）
             ├─ 命中：按 NeedLog 记录日志（落库 + WS 广播）并构造应答
             └─ 未命中：按转发开关 → 转发上游（TTL 应答缓存）/ NXDOMAIN / SERVFAIL
```

---

## 🚀 快速开始

### 环境要求

- Go ≥ 1.26（后端，`CGO_ENABLED=0` 纯 Go 编译，无 cgo 依赖）
- Node.js ≥ 18（仅构建前端时需要）

### 构建与运行

```bash
# 1. 一键构建（前端 + 后端）
./build_win.sh      # Windows  → HiDnsLog.exe
./build_linux.sh    # Linux    → HiDnsLog（linux/amd64）

# 或手动构建
cd web-src && npm install && npm run build && cd ..
CGO_ENABLED=0 go build -o HiDnsLog.exe .

# 2. 前台运行
./HiDnsLog.exe run
```

浏览器访问 <http://127.0.0.1:8053>，默认账号 **`hidns` / `123456`**
（首次登录后请立即在 **其它功能 → 修改密码** 中修改）。

> **Web 资源已打包进二进制**：`go:embed` 在编译期把 `templates/`、`static/`、`web-src/dist/` 全量嵌入主程序，
> 运行时不依赖磁盘上的这些目录；改动前端后需重新执行构建，让新产物进入二进制。
>
> 未构建前端时（`web-src/dist` 仅有 `.embed-keep` 占位文件、无 `index.html`），`/` 自动回落到 SSR 欢迎页，API 与 DNS 服务不受影响。

### 前端热更开发

```bash
cd web-src && npm run dev
# 访问 http://localhost:5173
# /api /agent /static /ws 自动代理到 Go 后端（后端地址读取 config.json 的 WebServerAddr）
```

### 系统服务

```bash
./HiDnsLog.exe install     # 注册系统服务（服务名取 config.json 的 ServiceName，需管理员权限）
./HiDnsLog.exe start
./HiDnsLog.exe stop
./HiDnsLog.exe restart
./HiDnsLog.exe uninstall
./HiDnsLog.exe status      # 查看运行状态
```

---

## 📖 使用流程

```mermaid
sequenceDiagram
    participant W as 👨‍💻 白帽子
    participant H as 🛰 HiDnsLog
    participant R as 🌍 域名注册商
    participant T as 🎯 测试目标

    W->>H: 1. 启动服务，登录控制台
    W->>R: 2. 将域名 NS 记录指向 MyNS（ns1/ns2.your-ns.com）
    W->>H: 3. 控制台添加解析记录（如 *.dns.your-domain.com，开启 NeedLog）
    W->>T: 4. 在测试点注入 payload（如 abc.dns.your-domain.com）
    T->>H: 5. 目标出网发起 DNS 查询 / HTTP 请求
    H-->>W: 6. WebSocket 实时收到日志（来源 IP / 域名 / 类型 / 时间）
    W->>H: 7. 也可通过 Agent API 脚本化拉取结果
```

**典型应用场景**

- 🔓 **盲注验证**：SQLi / XXE / SSRF / RCE 的带外（OOB）数据回显
- 🕸 **SSRF 探测**：区分「无出网」与「仅 DNS 出网」两种网络环境
- 📨 **邮件安全**：通过 MX / TXT 记录接收交互数据
- 🧪 **资产测绘**：验证目标对特定域名的解析行为

---

## ⚙️ 配置说明

### config.json（主配置）

| 键 | 类型 | 说明 |
|----|------|------|
| `AppName` / `ServiceName` / `ServiceDesc` | string | 应用名 / 系统服务名 / 服务描述 |
| `WebServerAddr` | string | Web 控制台监听地址，默认 `:8053` |
| `DnsServerAddr` | string | DNS 服务监听地址（UDP/TCP 同端口），默认 `:53` |
| `MyNS` | []string | 权威 NS 名称列表，引导用户将域名 NS 指向本服务器 |
| `KeyLen` | int | ApiKey 长度（首次启动自动生成时使用） |
| `ApiKey` | string | Agent API 密钥，为空时首次启动自动生成并回写 |
| `NeedDnsForward` | bool | 未命中本地域名时是否转发上游 |
| `DnsForwardTo` | []object | 上游 DNS 列表（`DnsServer` + `DnsPort`），轮询 + 故障切换 |
| `DnsForwardCache` | bool | 转发应答 TTL 缓存开关（按应答最小 TTL 失效，钳制 30s~600s） |
| `ConsoleDebugLog` | bool | 后端详细日志开关（控制台可在线切换） |
| `LogRetentionDays` | int | DNS / HTTP / 系统日志保留天数（≤0 时默认 30） |
| `HttpCaptureModule` | string | HTTP 捕获模块开关：`"on"` 时随主程序自动启动；控制台启停会改写此键 |
| `HttpCaptureAddr` | string | HTTP 捕获监听地址，默认 `:80`（留空禁用该监听） |
| `HttpCaptureHttpsAddr` | string | HTTPS 捕获监听地址，默认 `:443`（留空禁用该监听） |
| `CaptchaEnabled` | bool | 登录页图形验证码开关（控制台「管理员功能→系统设置→验证码」可在线切换） |
| `CaptchaType` | string | 验证码类型：`"alpha"` 数字+字母；`"chinese"` 中文（拼音注音字体渲染） |
| `DbType` | string | 数据库类型：`"sqlite"`（默认，可留空）/ `"mysql"` / `"postgres"`，切换后重启生效 |
| `DbUrl` | string | mysql/postgres 的标准连接 DSN，必填；`DbType=sqlite` 时不识别该参数 |

### 数据库切换（SQLite / MySQL / PostgreSQL）

数据库仅由 `config.json` 的 `DbType` + `DbUrl` 两个参数控制。默认 SQLite（零配置，数据库文件固定为 `data/hidns.db`，不识别 `DbUrl`，自动开启 WAL）。要切换到 MySQL 或 PostgreSQL，配置 `DbType` 与 `DbUrl`（标准 DSN 格式）后重启即可——首次启动会自动建表（主键统一为 int64，对应 MySQL `bigint`）并写入默认超管与兜底站点种子，当前控制台「管理员功能→系统设置→常规」可查看当前数据库类型与连接目标（DSN 脱敏展示）。

MySQL 示例：

```json
{
    "DbType": "mysql",
    "DbUrl": "root:你的密码@tcp(127.0.0.1:3306)/hidns?charset=utf8mb4&parseTime=True&loc=Local"
}
```

PostgreSQL 示例：

```json
{
    "DbType": "postgres",
    "DbUrl": "postgres://postgres:你的密码@127.0.0.1:5432/hidns?sslmode=disable"
}
```

说明：
1. 重启服务后生效；`DbUrl` 支持关键字等号形式（如 `host=127.0.0.1 port=5432 user=postgres password=你的密码 dbname=hidns sslmode=disable TimeZone=Asia/Shanghai`）或 URL 形式。
2. MySQL 的 DSN 必须带 `parseTime=True`（时间字段扫描需要）；建议同时带 `charset=utf8mb4&loc=Local`。
3. 切换数据库不会迁移旧数据：SQLite 的 `data/hidns.db` 与 MySQL / PostgreSQL 库表相互独立，切换前请按需自行导出。

### HTTP 捕获模块（站点配置）

站点配置存 SQLite `t_http_site` 表，在控制台「HTTP站点」页管理（原 http.json 已废弃）。字段语义：

首次初始化（站点表为空时）自动插入默认兜底站点：主机头 `<default>`、监听类型 `HTTP`、text 站点（响应 `OK` / `text/plain` / 状态码 200），不记录请求日志、默认启用。

| 字段 | 说明 |
|------|------|
| `HostName` | 主机头：精确域名 / `*.example.com` 泛主机头 / `<default>` 兜底站点（每个监听各一个） |
| `ListenType` | `HTTP` / `HTTPS`，决定站点归属哪个监听；唯一键为 `(ListenType, HostName)` |
| `SType` | `static`（WebRoot/DefaultPage/ListDir）/ `text`（TextContent/ContentType/StatusCode）/ `redirect`（TargetUrl/RedirectCode/PreservePath/PreserveQuery） |
| `CertFile` / `KeyFile` | HTTPS 站点证书（SNI 匹配），相对 `sslcert` 主目录的路径，**必填**：成对填写，证书/私钥文件须放在 `sslcert` 目录下且真实存在（`sslcert` 目录不存在时程序启动自动创建）。站点编辑弹窗提供「选择」按钮在线挑选（树形逐层展开），保存校验与运行时加载都限定在 `sslcert` 目录内（拒绝绝对路径与 `..` 越界）；SNI 未命中时由 `sslcert/default.crt\|key` 兜底 |
| `NeedLog` | 是否记录该站点请求到 `t_http_log`（未命中任何站点的请求不记录） |
| `Enabled` | 禁用的站点不参与路由匹配 |

---

## 🖥 Web 控制台

| 页面 | 权限 | 说明 |
|------|------|------|
| 登录页 | 公开 | JWT 登录，连续失败 10 次锁定 1 小时，实时提示剩余尝试次数；可开启图形验证码（答案一次性有效，5 分钟过期，校验先于账密比对防爆破） |
| DNS解析日志 | 登录用户 | WebSocket 实时推送 + 分页检索 + 勾选记录批量删除 |
| 域名解析 | 登录用户 | 解析配置增删改查，配置即时生效（无需重启） |
| HTTP站点 | 登录用户 | 三页签：服务状态（启停/监听地址设置，超管）+ 站点配置（增删改查，保存后自动重启监听生效）+ HTTP请求日志（WebSocket 实时推送 + 分页检索 + 勾选记录批量删除 + 单条详情弹窗，User-Agent 完整展示） |
| 快捷功能 | 登录用户 | 日志统计、清空所有 DNS 日志 / 清空所有 HTTP 请求日志（超管）、转发开关、NS / 上游配置一览、API 接口配置（KeyLen 调整 / ApiKey 重新生成） |
| DNS-后端日志（原「运行日志」，位于「服务日志」菜单） | 超管 | 在线 tail `logs/app.log`，接入回读最近 50 行，支持轮转；含后端详细日志输出开关 |
| 用户管理 | 超管 | 用户增删改查与启用/禁用（唯一超管受保护；禁用用户无法登录、会话即时失效） |
| 操作日志（原「系统日志」） | 超管 | 登录 / 操作审计日志分页查询 |
| 系统设置（位于「管理员功能」菜单） | 超管 | 验证码选项卡：登录页图形验证码开关 + 类型（数字+字母 / 中文拼音注音字体），带效果预览，保存后即时生效 |
| 服务器信息 | 登录用户 | CPU / 内存 / Swap / 磁盘实时状态 |
| 修改密码 | 登录用户 | 修改当前用户密码 |
| 帮助 | 登录用户 | DNS 解析验证命令速查（dig / nslookup，example.com 示例） |
| 关于 | 登录用户 | 版本信息、中英文切换 |

---

## 📡 端点清单

### 控制台 API（JWT 鉴权）

| 路由 | 方法 | 权限 | 说明 |
|------|------|------|------|
| `/` | GET | - | 欢迎页（前端产物已嵌入时为 SPA，否则 SSR 欢迎页） |
| `/ping` `/health` `/version` | GET | - | 存活探针 / 健康检查 / 版本号 |
| `/api/auth/login` | POST | - | 登录（失败 10 次锁定 1 小时，响应携带剩余次数） |
| `/api/auth/logout` | POST | - | 退出（token 进黑名单） |
| `/api/dns/logs` | POST | 登录 | 分页查询 DNS 解析日志 |
| `/api/dns/logs/delete` | POST | 登录 | 按日志ID批量删除勾选的日志（ID 列表必填） |
| `/api/dns/logs/clear` | POST | 超管 | 清空全部日志 |
| `/api/dns/domains` | POST | 登录 | 分页查询域名解析配置 |
| `/api/dns/domains/save` | POST | 登录 | 新增 / 更新配置（落库 + 缓存同步） |
| `/api/dns/domains/delete` | POST | 登录 | 删除配置（落库 + 缓存同步） |
| `/api/dns/stats` | POST | 登录 | 快捷功能页统计与开关状态 |
| `/api/dns/settings/forward` | POST | 超管 | 切换上游转发开关（热生效） |
| `/api/dns/settings/debug` | POST | 超管 | 切换调试日志开关（热生效） |
| `/api/dns/settings/keylen` | POST | 超管 | 修改 ApiKey 长度（1 ~ 128，仅影响下次重新生成） |
| `/api/dns/settings/apikey/regen` | POST | 超管 | 重新生成 ApiKey（crypto/rand 安全随机，旧 Key 立即失效） |
| `/api/http/status` | POST | 登录 | HTTP 捕获模块状态（运行/监听地址/站点数/日志数） |
| `/api/http/start` | POST | 登录 | 启动捕获服务（开关持久化） |
| `/api/http/stop` | POST | 登录 | 停止捕获服务（开关持久化） |
| `/api/http/settings` | POST | 超管 | 修改 HTTP/HTTPS 监听地址（运行中自动重启生效） |
| `/api/http/sites` | POST | 登录 | 分页查询站点配置 |
| `/api/http/sites/save` | POST | 登录 | 新增 / 更新站点（运行中自动重启监听生效） |
| `/api/http/sites/delete` | POST | 登录 | 删除站点（按 SiteId） |
| `/api/http/certs/list` | POST | 登录 | 整树列出 `sslcert` 主目录下的文件与子目录（在线选择证书；浏览范围固定在该目录内） |
| `/api/http/logs` | POST | 登录 | 分页查询 HTTP 请求日志 |
| `/api/http/logs/delete` | POST | 登录 | 按日志ID批量删除勾选的请求日志（ID 列表必填） |
| `/api/http/logs/clear` | POST | 超管 | 清空全部 HTTP 请求日志 |
| `/api/sys/info` | POST | 登录 | 版本号与当前用户 |
| `/api/sys/serverinfo` | POST | 登录 | CPU / 内存 / 磁盘信息 |
| `/api/sys/changepwd` | POST | 登录 | 修改当前用户密码 |
| `/api/sys/users` | POST | 超管 | 系统用户分页列表 |
| `/api/sys/user/save` | POST | 超管 | 新增 / 编辑用户（UserId=0 新增；编辑可改用户名/昵称/密码，密码留空不修改；新增一律普通管理员，唯一超管不可编辑） |
| `/api/sys/user/delete` | POST | 超管 | 删除用户（唯一超管不可删除） |
| `/api/sys/user/status` | POST | 超管 | 启用 / 禁用用户（唯一超管不可禁用；禁用后登录被拒、已有会话立即失效） |
| `/api/sys/syslogs` | POST | 超管 | 系统日志分页列表 |

### WebSocket

| 路由 | 鉴权 | 说明 |
|------|------|------|
| `/ws/dnslogs?token=` | JWT | DNS 日志实时推送（快照 + 增量 + 心跳） |
| `/ws/httplogs?token=` | JWT | HTTP 请求日志实时推送（协议同 /ws/dnslogs，消息类型 `httplog`） |
| `/ws/console?token=` | JWT + 超管 | 运行日志 tail（接入回读 50 行） |

### Agent API（ApiKey 鉴权，供外部脚本调用）

| 路由 | 说明 |
|------|------|
| `/agent/api/domain?k=<ApiKey>&n=<域名>` | 查询域名解析配置（缓存优先） |
| `/agent/api/dnslogs?k=<ApiKey>&n=<域名>` | 查询域名最近 5 条解析日志 |

---

## 🔌 WebSocket 协议（/ws/dnslogs 与 /ws/httplogs）

```
服务端 → 客户端:
  {"type":"snapshot","data":[...50 条最新日志...]}   # 接入快照（时间正序）
  {"type":"dnslog","data":{...单条新日志...}}        # 实时增量（/ws/dnslogs）
  {"type":"httplog","data":{...单条新日志...}}       # 实时增量（/ws/httplogs）
  {"type":"pong"}                                   # 心跳应答
  Ping 控制帧                                       # 服务端探活（浏览器自动应答）

客户端 → 服务端:
  {"type":"ping","ts":...}                          # 每 20s 心跳
```

**双端心跳与断线重连**

| 参数 | 值 | 说明 |
|------|-----|------|
| 客户端心跳间隔 | 20s | 定时发送 `{"type":"ping"}` |
| 服务端读超时 | 60s | 窗口内未收到客户端任何消息即判定连接死亡 |
| 客户端存活窗口 | 45s | 未收到服务端任何消息主动断开 |
| 重连退避 | 1s → 30s | 指数退避自动重连，连接状态实时展示在页面 |

实现细节：升级前完成 JWT 校验（未授权直接 401，不建立连接）；所有出站消息经单一发送通道写出（规避 gorilla/websocket 并发写缺陷）；慢客户端缓冲打满时丢弃消息，保证广播不阻塞。

---

## 🗄 缓存设计（核心）

```mermaid
flowchart TD
    A["控制台增删改域名"] --> B["① SQLite 落库<br/>（成功才继续）"]
    B --> C["② DomainCacheService.Upsert / Remove<br/>增量同步，内存索引即时更新"]
    C -.->|配置即时生效| D["DNS 查询热路径<br/>只读缓存 · 绝不回源数据库"]
    E["启动基线 / 人工兜底 LoadAll"] --> C
```

- **域名配置缓存**（`DomainCacheService`）：精确 map + 泛域名后缀索引双表结构，RWMutex 快照读，写后整体替换引用；每次修改**先写数据库、紧接着增量同步缓存**，保证缓存永远与数据库一致。
- **通用缓存**（`go-cache`）：登录失败锁定（TTL 自动过期）与上游转发应答缓存（按应答最小 TTL 失效，30s~600s 钳制）。
- **数据库**：SQLite + GORM（纯 Go 驱动），WAL 模式 + `busy_timeout` 缓解并发写锁冲突。

---

## 🔐 安全设计

| 机制 | 实现 |
|------|------|
| 登录防爆破 | 连续失败 **10 次**锁定 **1 小时**；锁定过期计数重置；用户不存在与密码错误响应一致（防用户名枚举）；每次失败响应携带剩余次数 |
| JWT 认证 | 签名密钥**每次启动随机生成**（重启即全量失效）；HS256 + 算法白名单校验（防 alg 混淆）；有效期 24h |
| Token 主动失效 | 退出登录 token 进黑名单，黑名单项过期后自动清理 |
| 权限分级 | 超管 / 普通用户；清空日志、用户管理、操作日志、运行日志、全局开关均要求超管 |
| WS 鉴权 | 升级握手前完成 token 校验，未授权 401 不建连 |
| 日志投毒防护 | 拒绝 QR=1 响应报文；NS 查询仅对托管域名返回权威应答 |
| Agent 鉴权 | ApiKey 比对，首次启动安全随机生成（crypto/rand） |
| 路径安全 | 嵌入资源路径经 `fs.ValidPath` 校验（`..` 等非法路径直接 404）；API / WS 路径不做 SPA 回退 |
| 操作审计 | 登录 / 配置变更 / 全局开关等操作全量写入系统日志（含来源 IP） |

---

## 📁 项目结构

```
HiDnsLog/
├── main.go                   # 程序入口：版本 banner + 子命令分发
├── AppCmd.go                 # 服务化任务接口（Init/Run/Stop）：DNS + HTTP 捕获 + Web 三模块并行
├── WebEmbed.go               # go:embed 声明：templates/static/web-src/dist 编译期嵌入（注入 WebAssetS）
├── WebServer.go              # Gin 引擎：中间件/模板/静态资源/SPA 托管/路由注册（资源来自嵌入）
├── config.json               # 唯一应用配置（ApiKey 首次启动自动生成；含 HTTP 捕获开关与监听地址）
├── build_win.sh / build_linux.sh
├── constants/
│   └── Version.go            # v2.0.0
├── models/                   # 纯数据结构（Config/DomainDns/DnsLog/HttpSite/HttpLog/SysUser/SysLog/Page...）
├── services/
│   ├── InitServices.go       # init() 全局单例装配（ConfigS→WebAssetS→CacheS→DbS→JwtAuthS→业务S）
│   ├── Configs.go            # LoadConfig / StoresConfig / ReLoadConfig / resolveDataPath
│   ├── WebAssets.go          # 嵌入 Web 资源容器（WebAssetS：模板/静态/前端产物 + SPA 模式判定）
│   ├── DnsServerService.go   # ★ DNS 服务核心（UDP/TCP、NS 特判、转发+TTL缓存、RFC 合规）
│   ├── DomainCacheService.go # ★ 域名配置缓存（精确+泛域名最长后缀索引，增量同步）
│   ├── DomainDnsService.go   # ★ 域名配置业务：DB 写 + 缓存同步（保证缓存永远最新）
│   ├── DnsLogService.go      # DNS 日志：同步落库 + WS 广播
│   ├── HttpSiteService.go    # HTTP 站点配置业务：CRUD + 表单校验（t_http_site）
│   ├── HttpLogService.go     # HTTP 请求日志：同步落库 + WS 广播（t_http_log）
│   ├── HttpCaptureService.go # ★ HTTP 捕获模块：启停/重启、主机头路由、static/text/redirect、SNI 多证书
│   ├── LogHubService.go      # WS 消息枢纽（客户端注册/广播）
│   ├── CacheService.go       # go-cache 门面：登录失败锁定 + 转发应答缓存
│   ├── DbService.go          # SQLite(GORM) 连接/迁移/默认管理员/通用分页
│   ├── JwtAuthService.go     # JWT（随机密钥 + 黑名单）
│   ├── SysService.go         # 服务器信息采集 / 日志定期清理
│   └── Validates.go          # 域名与解析目标校验
├── controller/
│   ├── DefaultCtrl.go        # / /ping /health /version（必备四端点）
│   ├── AuthCtrl.go           # /api/auth/login /api/auth/logout
│   ├── DnsApiCtrl.go         # /api/dns/*（日志 + 域名配置 CRUD，含缓存同步）
│   ├── HttpApiCtrl.go        # /api/http/*（服务启停/设置 + 站点 CRUD + 请求日志）
│   ├── SysApiCtrl.go         # /api/sys/*（用户/系统日志/服务器信息/改密）
│   ├── WsCtrl.go             # /ws/dnslogs /ws/httplogs /ws/console（心跳 + 快照 + tail）
│   └── AgentApiCtrl.go       # /agent/api/*（ApiKey 鉴权，缓存优先查询）
├── web-src/                  # 前端：Vue 3 + Naive UI + TypeScript + Vite
│   └── src/
│       ├── i18n/             # ★ zh-CN.json / en-US.json（每种语言独立文件）
│       ├── layouts/AdminLayout.vue  # ★ 上下结构：顶部菜单 + 内容区
│       ├── utils/ws.ts       # ★ WS 客户端：心跳检测 + 断线自动重连（指数退避）
│       ├── components/       # HttpLogPanel HTTP请求日志面板（嵌入 HTTP站点 页签）
│       └── views/            # 登录/DNS解析日志/域名解析/HTTP站点(含请求日志页签)/快捷功能/用户/操作日志/DNS-后端日志(控制台)/服务器信息/改密/帮助/关于
├── templates/default/        # 单体模式 SSR 欢迎页（编译期嵌入，dist 缺失时回退）
├── static/                   # 静态资源（编译期嵌入）
├── sslcert/                  # HTTPS 捕获默认证书（default.crt/key）
├── data/                     # SQLite 数据库（自动创建，gitignore）
└── logs/                     # 运行日志（自动创建，gitignore）
```

---

## 🧰 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.26 · Gin · miekg/dns · gorilla/websocket · gopsutil |
| 数据 | SQLite（go-sqlite 纯 Go 驱动）+ GORM · go-cache |
| 认证 | JWT（golang-jwt/v5）· MD5 口令 · ApiKey |
| 前端 | Vue 3 · Naive UI · TypeScript · Vite · vue-router · vue-i18n |
| 服务化 | go-service（Windows 服务 / systemd / launchd 统一抽象） |
| 基础库 | go-logger · go-utils（hicode0101 组件套件） |

---

## 📐 规范偏离

| 偏离点 | 原因 |
|--------|------|
| `router.LoadHTMLGlob` / `router.Static` 改为 `SetHTMLTemplate(ParseFS)` / `StaticFS(http.FS)` | 应需求以 `go:embed` 将 Web 资源打包进主程序；嵌入文件系统无法走磁盘路径版 API，模板名与响应行为保持不变 |
| `web-src/dist/` 的 gitignore 规则由整体忽略改为忽略内容（`dist/*`）并保留 `.embed-keep` 占位 | `go:embed` 模式匹配不到文件会直接编译失败；占位文件保证未构建前端的全新克隆也能 `go build`，构建产物本身依旧不入库 |

---

<div align="center">

**HiDnsLog** · 让每一次出网都有迹可循

⭐ 觉得有用的话，点个 Star 支持一下吧

</div>
