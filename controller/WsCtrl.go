package controller

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/hicode0101/go-logger"
)

// WebSocket 心跳与超时参数（前后端双端心跳检测，v2 核心需求）：
//   - 客户端每 WsPingInterval 发送 {"type":"ping"}，服务端回 {"type":"pong"}
//   - 服务端读超时 WsReadTimeout：窗口内未收到客户端任何消息（含心跳）即判定连接死亡并关闭
//   - 客户端在 WsClientAliveTimeout 内未收到服务端任何消息即主动断开重连
const (
	WsReadTimeout      = 60 * time.Second
	WsPingInterval     = 20 * time.Second
	WsWriteTimeout     = 10 * time.Second
	WsConsoleTailGap   = 500 * time.Millisecond
	WsSnapshotLogCount = 50
)

// WsCtrl WebSocket 控制器：
//   - GET /ws/dnslogs：DNS 解析日志实时推送（接入发快照，此后增量广播，带心跳）
//   - GET /ws/httplogs：HTTP 请求日志实时推送（同 dnslogs 语义）
//   - GET /ws/console：运行日志控制台 tail（超管，logs/app.log）
type WsCtrl struct {
	BaseAuthCtrl
	upgrader websocket.Upgrader
}

func (_self *WsCtrl) RegisterRouter(router *gin.Engine) {

	_self.upgrader = websocket.Upgrader{
		//允许跨域（控制台可能经反代访问）
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		ReadBufferSize:  1024,
		WriteBufferSize: 64 * 1024,
	}

	router.GET("/ws/dnslogs", _self.WsDnsLogs)
	router.GET("/ws/httplogs", _self.WsHttpLogs)
	router.GET("/ws/console", _self.WsConsole)
}

// authByQuery 从 URL 参数校验 JWT（WebSocket 无法自定义请求头，token 走 query）。
// 升级前完成鉴权：未授权直接 401，不建立连接（旧版先升级后鉴权，浪费资源）
func (_self *WsCtrl) authByQuery(c *gin.Context) (string, bool) {
	token := c.Query("token")
	if token == "" {
		return "", false
	}

	valid, claims := services.JwtAuthS.CheckToken(token)
	if !valid {
		return "", false
	}

	userName, _ := claims["sub"].(string)
	return userName, userName != ""
}

// WsDnsLogs DNS 解析日志实时推送端点
func (_self *WsCtrl) WsDnsLogs(c *gin.Context) {

	userName, ok := _self.authByQuery(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
		return
	}

	ws, err := _self.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("WebSocket upgrade error: ", err)
		return
	}

	client := &services.WsClient{Kind: services.WsKindDnsLog, Send: make(chan []byte, services.WsSendBuffer)}
	services.LogHubS.Register(client)

	logger.Info("WS dnslogs client connected: ", userName, " online: ", services.LogHubS.ClientCount())

	_self.serveClient(ws, client, func() {
		//接入快照：最近 50 条日志（时间正序），前端按序追加展示
		logs := services.DnsLogS.Latest(WsSnapshotLogCount)
		if payload := services.SnapshotEvent(logs); payload != nil {
			client.Send <- payload
		}
	})
}

// WsHttpLogs HTTP 请求日志实时推送端点（与 WsDnsLogs 同一协议，仅 kind 与快照源不同）
func (_self *WsCtrl) WsHttpLogs(c *gin.Context) {

	userName, ok := _self.authByQuery(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
		return
	}

	ws, err := _self.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("WebSocket upgrade error: ", err)
		return
	}

	client := &services.WsClient{Kind: services.WsKindHttpLog, Send: make(chan []byte, services.WsSendBuffer)}
	services.LogHubS.Register(client)

	logger.Info("WS httplogs client connected: ", userName, " online: ", services.LogHubS.ClientCount())

	_self.serveClient(ws, client, func() {
		//接入快照：最近 50 条日志（时间正序），前端按序追加展示
		logs := services.HttpLogS.Latest(WsSnapshotLogCount)
		if payload := services.SnapshotEvent(logs); payload != nil {
			client.Send <- payload
		}
	})
}

// WsConsole 运行日志控制台端点：tail logs/app.log（超管权限）
func (_self *WsCtrl) WsConsole(c *gin.Context) {

	userName, ok := _self.authByQuery(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
		return
	}

	if !services.DbS.GetSysUserByUserName(userName).SuperUser {
		c.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "super user permission required"})
		return
	}

	ws, err := _self.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("WebSocket upgrade error: ", err)
		return
	}

	client := &services.WsClient{Kind: services.WsKindConsole, Send: make(chan []byte, services.WsSendBuffer)}
	services.LogHubS.Register(client)

	logger.Info("WS console client connected: ", userName, " online: ", services.LogHubS.ClientCount())

	//console 模式启动文件 tail 协程：读增量行投递到该客户端的 Send 通道
	logFilePath := resolveLogFilePath()
	tailStop := make(chan struct{})
	go tailLogFile(logFilePath, client, tailStop)

	_self.serveClient(ws, client, nil, tailStop)
}

// serveClient WS 会话主循环（dnslogs 与 console 共用）：
//   - 读协程：等客户端消息，收到 ping 回 pong 并顺带维持服务端读超时；
//     读超时未收到任何消息则判定连接死亡
//   - 写协程：独占写出（gorilla 不允许并发写连接），统一消费 Send 通道
//   - onReady：连接就绪后的钩子（如发送接入快照）
//
// 生命周期：读协程退出 → cleanup 注销并触发 done → 写协程退出。
// 注意 client.Send 永不 close（hub 广播与清理存在竞态，向已关闭通道
// 发送会 panic），写协程退出由 done 通道驱动
func (_self *WsCtrl) serveClient(ws *websocket.Conn, client *services.WsClient, onReady func(), tailStop ...chan struct{}) {

	done := make(chan struct{})

	//退出清理：停 tail、注销客户端、关闭连接；Send 不关闭（见上）
	cleanup := func() {
		for _, stop := range tailStop {
			select {
			case <-stop:
			default:
				close(stop)
			}
		}
		services.LogHubS.Unregister(client)
		_ = ws.Close()
		close(done)
		logger.Info("WS client disconnected, online: ", services.LogHubS.ClientCount())
	}

	//读协程：客户端消息 → 心跳应答；读超时即死亡
	go func() {
		defer cleanup()
		_ = ws.SetReadDeadline(time.Now().Add(WsReadTimeout))
		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				return
			}

			//任何客户端消息都证明连接存活，顺带刷新服务端读超时
			_ = ws.SetReadDeadline(time.Now().Add(WsReadTimeout))

			var frame struct {
				Type string `json:"type"`
			}
			if json.Unmarshal(msg, &frame) == nil && frame.Type == "ping" {
				//心跳应答
				select {
				case client.Send <- []byte(`{"type":"pong"}`):
				default:
				}
			}
		}
	}()

	//连接就绪钩子（快照）
	if onReady != nil {
		onReady()
	}

	//写协程：独占写出 Send 通道中的消息；并周期性发 Ping 控制帧探活，
	//对端死亡时写失败退出
	ticker := time.NewTicker(WsPingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return

		case payload, ok := <-client.Send:
			_ = ws.SetWriteDeadline(time.Now().Add(WsWriteTimeout))
			if !ok {
				return
			}
			if err := ws.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}

		case <-ticker.C:
			//服务端主动心跳探活：发 Ping 控制帧，客户端自动回 Pong
			_ = ws.SetWriteDeadline(time.Now().Add(WsWriteTimeout))
			if err := ws.WriteMessage(websocket.PingMessage, []byte("hb")); err != nil {
				return
			}
		}
	}
}

// resolveLogFilePath 运行日志文件路径
func resolveLogFilePath() string {
	if _, err := os.Stat("./logs/app.log"); err == nil {
		return "./logs/app.log"
	}
	if _, err := os.Stat("../logs/app.log"); err == nil {
		return "../logs/app.log"
	}
	return "./logs/app.log"
}

// tailLogFile 增量 tail 运行日志文件：
// 首次接入回读最近 ConsoleHistoryLines 行作为历史，此后只推增量；
// 检测到文件被截断/轮转时重置偏移重新读取。
// 相比旧版每 200ms 重建 bufio.Scanner 的做法，这里复用缓冲并正确处理轮转
func tailLogFile(filePath string, client *services.WsClient, stop chan struct{}) {
	offset := int64(0)
	started := false

	buf := make([]byte, 64*1024)

	for {
		select {
		case <-stop:
			return
		default:
		}

		file, err := os.Open(filePath)
		if err != nil {
			//文件尚未生成：等待后重试
			time.Sleep(WsConsoleTailGap)
			continue
		}

		info, err := file.Stat()
		if err != nil {
			_ = file.Close()
			time.Sleep(WsConsoleTailGap)
			continue
		}

		//首次接入：回读最近历史行，再从文件末尾开始推增量
		if !started {
			started = true
			offset = info.Size()
			sendHistory(file, offset, client)
		} else if info.Size() < offset {
			//文件被截断或轮转（新文件小于已读偏移）：从头读
			offset = 0
		}

		if info.Size() > offset {
			//跳到未读偏移读取增量
			if _, err := file.Seek(offset, 0); err == nil {
				chunk, readErr := file.Read(buf)
				if chunk > 0 {
					//按行拆分投递（最后一行可能不完整，偏移只推进到换行处）
					text := string(buf[:chunk])
					lastNewline := -1
					for i := len(text) - 1; i >= 0; i-- {
						if text[i] == '\n' {
							lastNewline = i
							break
						}
					}
					if lastNewline >= 0 {
						for _, line := range splitLines(text[:lastNewline+1]) {
							services.LogHubS.BroadcastLine(services.WsKindConsole, line)
						}
						offset += int64(lastNewline + 1)
					}
				}
				if readErr != nil {
					//忽略非 EOF 读取错误，下一轮重试
					_ = readErr
				}
			}
		}

		_ = file.Close()
		time.Sleep(WsConsoleTailGap)
	}
}

// ConsoleHistoryLines console 接入时回读的历史行数
const ConsoleHistoryLines = 50

// sendHistory 接入时回读文件末尾最近 N 行历史（按行经 hub 推送）
func sendHistory(file *os.File, size int64, client *services.WsClient) {
	const maxHistoryBytes = int64(128 * 1024)

	start := size - maxHistoryBytes
	if start < 0 {
		start = 0
	}

	buf := make([]byte, size-start)
	if _, err := file.ReadAt(buf, start); err != nil && len(buf) == 0 {
		return
	}

	text := string(buf)
	//首个换行之前的内容可能是半行，丢弃
	if start > 0 {
		if idx := strings.Index(text, "\n"); idx >= 0 {
			text = text[idx+1:]
		} else {
			return
		}
	}

	lines := splitLines(text)
	if len(lines) > ConsoleHistoryLines {
		lines = lines[len(lines)-ConsoleHistoryLines:]
	}
	for _, line := range lines {
		services.LogHubS.BroadcastLine(services.WsKindConsole, line)
	}
}

// splitLines 按换行拆分并去除行尾 \r
func splitLines(text string) []string {
	lines := make([]string, 0, 16)
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			line := text[start:i]
			line = trimCR(line)
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, trimCR(text[start:]))
	}
	return lines
}

func trimCR(line string) string {
	if len(line) > 0 && line[len(line)-1] == '\r' {
		return line[:len(line)-1]
	}
	return line
}
