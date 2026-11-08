package services

import (
	"encoding/json"
	"sync"
	"time"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
)

// WS 客户端类型
const (
	WsKindDnsLog  = "dnslog"  //DNS 解析日志实时推送
	WsKindHttpLog = "httplog" //HTTP 请求日志实时推送
	WsKindConsole = "console" //运行日志控制台 tail
)

// WS 推送消息类型（服务端 → 客户端）
const (
	WsMsgDnsLog   = "dnslog"   //单条新日志
	WsMsgHttpLog  = "httplog"  //单条新 HTTP 请求日志
	WsMsgSnapshot = "snapshot" //接入快照
	WsMsgPong     = "pong"     //心跳应答
	WsMsgLine     = "line"     //console 单行日志
)

// WsSendBuffer 每个客户端发送缓冲区大小；
// 慢客户端缓冲打满时丢弃消息而不是阻塞广播（实时日志允许有损）
const WsSendBuffer = 128

// WsClient 一个 WebSocket 客户端连接。
// 所有出站消息统一经 Send channel 由 WsCtrl 的写 goroutine 发出——
// gorilla/websocket 不允许并发写同一连接（旧版 heartBeat 与日志 tail
// 双 goroutine 直接 WriteMessage 存在并发写缺陷），v2 以单写通道根治
type WsClient struct {
	Kind string
	Send chan []byte
}

// LogHubService WebSocket 消息枢纽：
// 维护在线客户端集合，向 dnslog 类客户端广播新增解析日志
type LogHubService struct {
	mu      sync.RWMutex
	clients map[*WsClient]struct{}
}

// Init 初始化客户端集合（在 InitServices.go 的 init() 中调用）
func (_self *LogHubService) Init() {
	_self.clients = make(map[*WsClient]struct{})
}

// Register 注册客户端
func (_self *LogHubService) Register(client *WsClient) {
	_self.mu.Lock()
	_self.clients[client] = struct{}{}
	_self.mu.Unlock()
}

// Unregister 注销客户端
func (_self *LogHubService) Unregister(client *WsClient) {
	_self.mu.Lock()
	delete(_self.clients, client)
	_self.mu.Unlock()
}

// ClientCount 在线客户端数量
func (_self *LogHubService) ClientCount() int {
	_self.mu.RLock()
	defer _self.mu.RUnlock()
	return len(_self.clients)
}

// BroadcastDnsLog 向所有 dnslog 客户端推送一条新解析日志
func (_self *LogHubService) BroadcastDnsLog(dnsLog *models.DnsLog) {
	if dnsLog == nil {
		return
	}

	payload, err := json.Marshal(map[string]interface{}{
		"type": WsMsgDnsLog,
		"data": dnsLog,
	})
	if err != nil {
		return
	}

	_self.sendToKind(WsKindDnsLog, payload)
}

// BroadcastHttpLog 向所有 httplog 客户端推送一条新 HTTP 请求日志
func (_self *LogHubService) BroadcastHttpLog(httpLog *models.HttpLog) {
	if httpLog == nil {
		return
	}

	payload, err := json.Marshal(map[string]interface{}{
		"type": WsMsgHttpLog,
		"data": httpLog,
	})
	if err != nil {
		return
	}

	_self.sendToKind(WsKindHttpLog, payload)
}

// BroadcastLine 向指定类型客户端推送一行文本（console 日志 tail 用）
func (_self *LogHubService) BroadcastLine(kind string, line string) {
	payload, err := json.Marshal(map[string]interface{}{
		"type": WsMsgLine,
		"data": line,
	})
	if err != nil {
		return
	}

	_self.sendToKind(kind, payload)
}

// sendToKind 向指定类型的所有客户端非阻塞投递，缓冲打满的慢客户端丢弃本条
func (_self *LogHubService) sendToKind(kind string, payload []byte) {
	_self.mu.RLock()
	targets := make([]*WsClient, 0, len(_self.clients))
	for client := range _self.clients {
		if client.Kind == kind {
			targets = append(targets, client)
		}
	}
	_self.mu.RUnlock()

	for _, client := range targets {
		select {
		case client.Send <- payload:
		default:
			//慢客户端缓冲打满，丢弃本条消息保证广播不阻塞
			logger.Debug("WsClient send buffer full, message dropped, kind: ", kind)
		}
	}
}

// SnapshotEvent 构造接入快照消息（最新日志列表，时间正序；
// 数据形态由调用方决定：DNS 日志 / HTTP 请求日志均传实体切片）
func SnapshotEvent(logs interface{}) []byte {
	payload, err := json.Marshal(map[string]interface{}{
		"type": WsMsgSnapshot,
		"data": logs,
		"ts":   time.Now().Unix(),
	})
	if err != nil {
		return nil
	}
	return payload
}
