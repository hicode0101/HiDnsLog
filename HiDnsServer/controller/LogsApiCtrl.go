package controller

import (
	"HiDnsServer/logger"
	"HiDnsServer/services"
	"bufio"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type LogsApiCtrl struct {
	BaseAuthCtrl
	upgrader websocket.Upgrader
}

func (_self *LogsApiCtrl) RegisterRouter(router *gin.Engine) {
	router.GET("/ws/logs", _self.WsLogs)

	// WebSocket 升级器
	_self.upgrader = websocket.Upgrader{
		// 允许跨域（生产环境替换为你的前端域名）
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		ReadBufferSize:  1024,
		WriteBufferSize: 1024 * 1024,
	}
}

func (_self *LogsApiCtrl) CheckSuperUser(userName string) bool {

	//从数据库中查询用户权限
	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName)
	if sysUser == nil || sysUser.UserId == 0 {
		return false
	}

	return sysUser.SuperUser
}

func (_self *LogsApiCtrl) WsLogs(c *gin.Context) {

	// 1. 升级 HTTP 为 WebSocket
	ws, err := _self.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("WebSocket 升级失败:", err)
		return
	}
	defer ws.Close()

	logger.Debug("ws client connected：/ws/logs")
	//logger.Debug("User-Agent：", c.Request.Header["User-Agent"])
	//logger.Debug("Authorization：", c.GetHeader("Authorization"))

	token, ok := c.GetQuery("token")
	if !ok {
		_ = ws.WriteMessage(websocket.TextMessage, []byte("鉴权失败"))
		return
	}
	logger.Debug("token：", token)

	valid, claims := services.JwtAuthS.CheckToken(token)
	if !valid {
		logger.Warn("invalid token!")
		_ = ws.WriteMessage(websocket.TextMessage, []byte("鉴权失败"))
		return
	}
	logger.Debug("userName：", claims["sub"], " connect logs ws success")

	if !_self.CheckSuperUser(claims["sub"].(string)) {
		_ = ws.WriteMessage(websocket.TextMessage, []byte("Super 鉴权失败"))
		return
	}

	// 日志文件路径
	logFilePath := "./logs/http.log"

	vType, ok := c.GetQuery("vType")
	if vType == "DNS" {
		logFilePath = "./logs/dns.log"
	}

	// 先发送最后 100 行
	lastLines, err := _self.readLastNLines(logFilePath, 100)
	if err == nil {
		for _, line := range lastLines {
			_ = ws.WriteMessage(websocket.TextMessage, []byte(line))
		}
	}

	// 2. 打开日志文件
	file, err := os.Open(logFilePath)
	if err != nil {
		_ = ws.WriteMessage(websocket.TextMessage, []byte("ERROR: 无法打开日志文件: "+err.Error()))
		return
	}
	defer file.Close()

	// 3. 跳到文件末尾，只读取新增内容
	_, err = file.Seek(0, io.SeekEnd)
	if err != nil {
		_ = ws.WriteMessage(websocket.TextMessage, []byte("ERROR: 文件定位失败: "+err.Error()))
		return
	}

	// 4. 循环监听文件变化并推送
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 1024*1024) // 1MB 缓冲区，支持长日志
	scanner.Buffer(buf, 1024*1024)

	for {
		// 读取一行新日志
		if scanner.Scan() {
			line := scanner.Text()
			// 推送到前端
			if err := ws.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
				//logger.Error("客户端断开连接", err)
				return
			}
		} else {
			// 无新内容 → 等待 200ms 再重试
			time.Sleep(200 * time.Millisecond)
			// 重置扫描器，继续监听文件追加
			scanner = bufio.NewScanner(file)
			scanner.Buffer(buf, 1024*1024)
		}
	}
}

// 读取文件最后 N 行
func (_self *LogsApiCtrl) readLastNLines(filePath string, n int) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	lineCount := 0
	const chunkSize = 1024
	buf := make([]byte, chunkSize)
	offset, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}

	for offset > 0 && lineCount < n {
		if offset < chunkSize {
			buf = make([]byte, offset)
		}
		offset -= int64(len(buf))
		_, err := file.ReadAt(buf, offset)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}

		for i := len(buf) - 1; i >= 0; i-- {
			if buf[i] == '\n' {
				lineCount++
				if lineCount >= n {
					offset += int64(i) + 1
					break
				}
			}
		}
	}

	_, err = file.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}
