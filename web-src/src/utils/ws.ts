// WebSocket 客户端（核心需求）：
//   - 心跳检测：定时发送 {"type":"ping"}，期待 {"type":"pong"} 或任何服务端消息
//   - 断线自动重连：连接断开或心跳超时后按退避策略自动重连（1s 起，指数退避，上限 30s）
//   - 状态回调：connected / connecting / reconnecting / closed，供页面展示连接状态

export type WsStatus = 'connected' | 'connecting' | 'reconnecting' | 'closed'

// 心跳间隔：与后端 WsPingInterval 保持一致节奏
const PING_INTERVAL = 20000
// 存活判定：窗口内未收到服务端任何消息即判定连接死亡，主动断开重连
const ALIVE_TIMEOUT = 45000
// 重连退避：基数与上限
const RECONNECT_BASE_MS = 1000
const RECONNECT_MAX_MS = 30000

export interface WsClientOptions {
  //WS 端点路径，如 /ws/dnslogs
  url: string
  //收到业务消息回调（心跳 pong 不会回调）
  onMessage: (type: string, data: any) => void
  //连接状态变化回调
  onStatus?: (status: WsStatus, retryCount: number) => void
}

export class WsClient {
  private ws: WebSocket | null = null
  private url: string
  private onMessage: (type: string, data: any) => void
  private onStatus?: (status: WsStatus, retryCount: number) => void

  private pingTimer: number | null = null
  private aliveTimer: number | null = null
  private reconnectTimer: number | null = null

  private manualClosed = false
  private retryCount = 0

  constructor(options: WsClientOptions) {
    this.url = options.url
    this.onMessage = options.onMessage
    this.onStatus = options.onStatus
  }

  // 建立连接（已连接时忽略）
  connect(): void {
    if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
      return
    }

    this.manualClosed = false
    this.setStatus(this.retryCount > 0 ? 'reconnecting' : 'connecting')

    //token 经 URL 参数传递（WebSocket 无法自定义请求头）
    const token = localStorage.getItem('jwtToken') || ''
    const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
    const fullUrl = `${proto}://${window.location.host}${this.url}?token=${encodeURIComponent(token)}`

    const ws = new WebSocket(fullUrl)
    this.ws = ws

    ws.onopen = () => {
      this.retryCount = 0
      this.setStatus('connected')
      this.startHeartbeat()
    }

    ws.onmessage = (event) => {
      //任何服务端消息都证明连接存活，刷新存活判定窗口
      this.touchAlive()

      try {
        const frame = JSON.parse(event.data)
        //心跳应答不透传给业务
        if (frame.type === 'pong' || frame.type === 'ping') {
          return
        }
        this.onMessage(frame.type, frame.data)
      } catch {
        //非 JSON 消息忽略
      }
    }

    ws.onclose = () => {
      this.stopHeartbeat()
      this.ws = null
      if (!this.manualClosed) {
        this.scheduleReconnect()
      } else {
        this.setStatus('closed')
      }
    }

    ws.onerror = () => {
      //error 后通常伴随 close，由 onclose 统一处理重连
    }
  }

  // 主动关闭（不再自动重连）
  close(): void {
    this.manualClosed = true
    this.stopHeartbeat()
    this.clearReconnectTimer()
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
    this.setStatus('closed')
  }

  // 发送文本消息（连接未就绪时忽略）
  send(data: unknown): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(data))
    }
  }

  // ---------- 内部：心跳 ----------

  private startHeartbeat(): void {
    this.stopHeartbeat()

    //定时发送心跳
    this.pingTimer = window.setInterval(() => {
      this.send({ type: 'ping', ts: Date.now() })
    }, PING_INTERVAL)

    //启动存活判定窗口
    this.touchAlive()
  }

  private stopHeartbeat(): void {
    if (this.pingTimer !== null) {
      clearInterval(this.pingTimer)
      this.pingTimer = null
    }
    if (this.aliveTimer !== null) {
      clearTimeout(this.aliveTimer)
      this.aliveTimer = null
    }
  }

  // 刷新存活窗口：窗口内未收到任何服务端消息则主动断开（触发重连）
  private touchAlive(): void {
    if (this.aliveTimer !== null) {
      clearTimeout(this.aliveTimer)
    }
    this.aliveTimer = window.setTimeout(() => {
      //服务端失联，主动断开，onclose 将调度重连
      if (this.ws) {
        try {
          this.ws.close()
        } catch {
          /* ignore */
        }
      }
    }, ALIVE_TIMEOUT)
  }

  // ---------- 内部：断线重连 ----------

  private scheduleReconnect(): void {
    this.clearReconnectTimer()

    this.retryCount++
    this.setStatus('reconnecting')

    //指数退避：1s, 2s, 4s ... 上限 30s
    const delay = Math.min(RECONNECT_BASE_MS * Math.pow(2, this.retryCount - 1), RECONNECT_MAX_MS)
    this.reconnectTimer = window.setTimeout(() => {
      this.connect()
    }, delay)
  }

  private clearReconnectTimer(): void {
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
  }

  private setStatus(status: WsStatus): void {
    if (this.onStatus) {
      this.onStatus(status, this.retryCount)
    }
  }
}
