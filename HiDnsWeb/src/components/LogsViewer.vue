<template>
  <div class="log-container">
    <!-- 工具栏 -->
    <div class="tool-bar">
      <!-- Logo 120*40 靠左 -->
      <div class="logo-box">
        <img src="@/assets/logo.png" alt="Logo" class="logo-img" />
      </div>

      <n-space>

        <n-select
            v-model:value="logType"
            :options="logTypeOptions"
            :style="{ width: '140px' }"
            @update:value="onLogTypeChange"
        />

        <n-button type="primary" @click="connectWS" :disabled="isConnected">
          {{t('LogsViewer.form.connectWS')}}
        </n-button>

        <!-- 断开连接 -->
        <n-button
            class="white-btn"
            @click="disconnectWS"
            :disabled="!isConnected"
        >
          {{t('LogsViewer.form.disconnectWS')}}
        </n-button>

        <!-- 清空日志 -->
        <n-button
            class="white-btn"
            @click="clearLogs"
            :disabled="logs.length === 0"
        >
          {{t('LogsViewer.form.clearLogs')}}
        </n-button>

        <!-- 开关 + 鼠标悬停提示 -->
        <n-tooltip trigger="hover">
          <template #trigger>
            <n-switch
                v-model:value="autoScroll"
                :disabled="!isConnected"
            />
          </template>
          <span>{{t('LogsViewer.form.autoScroll.tips')}}</span>
        </n-tooltip>

      </n-space>

      <div class="status">
        {{t('LogsViewer.form.status')}}：
        <n-tag :type="isConnected ? 'success' : 'default'">
          {{ isConnected ? t('LogsViewer.form.status-1') : t('LogsViewer.form.status-2') }}
        </n-tag>
      </div>
    </div>

    <!-- 日志区域 -->
    <div class="log-content" ref="logContentRef">
      <pre
          v-for="(log, index) in logs"
          :key="index"
          class="log-line"
          :class="getLogClass(log)"
      >{{ log }}</pre>
    </div>
  </div>
</template>

<script setup lang="ts">
import {ref, nextTick, onMounted} from 'vue'
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

// 日志类型
const logType = ref('HTTP')
const logTypeOptions = [
  { label: 'HTTP', value: 'HTTP' },
  { label: 'DNS', value: 'DNS' },
]

// 从本地读取 token
const getAuthToken = () => localStorage.getItem('jwtToken') || ''

const basePath = import.meta.env.VITE_APP_BASE_PATH;
const jwtToken = getAuthToken()
if (jwtToken && jwtToken.length <= 0) {
  window.open(basePath+'/login?r=4', '_self');

}

const wsBasePath = import.meta.env.VITE_WS_BASE_URL;

// WS 地址（带 vType 参数）
//const getWsUrl = () => `ws://localhost:8053/ws/logs?vType=${logType.value}`

// 拼接WS地址：vType + token
const getWsUrl = () => {
  const token = getAuthToken()
  return wsBasePath+`/ws/logs?vType=${logType.value}&token=${token}`
}

let socket: WebSocket | null = null
const isConnected = ref(false)
const logs = ref<string[]>([])
const autoScroll = ref(true)
const logContentRef = ref<HTMLElement | null>(null)

function sleep(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms))
}

// 切换日志类型
async function onLogTypeChange() {
  console.log("当前选择类型：", logType.value) // 调试输出
  clearLogs()
  disconnectWS()
  await sleep(3000)
  nextTick(() => {
    connectWS()
  })
}


// ======================
// 心跳包（3秒一次）
// ======================
let heartTimer: any = null
const startHeartbeat = () => {
  // 先清旧定时器
  if (heartTimer) clearInterval(heartTimer)

  // 每3秒发送一次心跳
  heartTimer = setInterval(() => {
    if (socket && socket.readyState === WebSocket.OPEN) {
      try {
        socket.send('ping') // 心跳内容
        //console.log('📤 发送心跳包')
      } catch (err) {
        console.log(err)
        addLog(t('LogsViewer.msg.HeartBeat.sendFail'))
        socket.close()
      }

    }
  }, 3000)
}

// 停止心跳
const stopHeartbeat = () => {
  if (heartTimer) {
    clearInterval(heartTimer)
    heartTimer = null
  }
}

// 连接
function connectWS() {
  if (socket) {
    //console.log("connectWS socket.close")
    socket.close()
    socket = null
  }


  const url = getWsUrl()

  socket = new WebSocket(url)

  socket.onopen = () => {
    //console.log("connectWS socket.onopen")
    isConnected.value = true
    startHeartbeat() // ✅ 连接成功 → 启动心跳
    addLog(`✅ connected to 【${logType.value}】logs`)
  }

  socket.onmessage = (event) => {
    // 如果后端返回心跳pong，可以不打印日志
    if (event.data === 'pong') {
      return
    }
    addLog(event.data)
  }

  socket.onclose = () => {
    isConnected.value = false
    stopHeartbeat() // ✅ 断开 → 停止心跳
    socket = null
    addLog(t('LogsViewer.msg.conn.close'))
  }

  socket.onerror = () => {
    isConnected.value = false
    stopHeartbeat() // ✅ 断开 → 停止心跳
    socket = null
    addLog(t('LogsViewer.msg.conn.error'))
  }
}

// 断开连接
function disconnectWS() {
  if (socket) {
    socket.close()
    isConnected.value = false
    stopHeartbeat() // ✅ 断开 → 停止心跳
    addLog(t('LogsViewer.msg.conn.disconn'))
  }
}

// 清空日志
function clearLogs() {
  logs.value = []
}

// 添加日志 + 自动滚动
function addLog(log: string) {
  logs.value.push(log)
  if (logs.value.length > 1000) {
    logs.value = logs.value.slice(-800)
  }

  if (autoScroll.value) {
    nextTick(() => {
      if (logContentRef.value) {
        logContentRef.value.scrollTop = logContentRef.value.scrollHeight
      }
    })
  }
}

// 日志高亮
function getLogClass(log: string) {
  if (log.includes('ERROR') || log.includes('err')) return 'log-error'
  if (log.includes('WARN') || log.includes('warning')) return 'log-warn'
  if (log.includes('✅') || log.includes('INFO')) return 'log-info'
  return ''
}

// 自动连接
connectWS()

onMounted(() => {
  //document.title = 'HiDnsLog 日志查看器';
  document.title = t('LogsViewer.form.title');
});

</script>

<style scoped>
.log-container {
  width: 100%;
  height: 90vh;
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  border-radius: 8px;
  overflow: hidden;
}

.tool-bar {
  padding: 12px 16px;
  background: #7d6f6f;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #333;
  gap: 16px;
}

/* 按钮白色+hover绿色 */
:deep(.white-btn) {
  color: #ffffff !important;
}
:deep(.white-btn:hover) {
  color: #00E600 !important;
}

.logo-box {
  width: 120px;
  height: 40px;
  display: flex;
  align-items: center;
}
.logo-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.status {
  color: #ccc;
}

.log-content {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
  color: #d4d4d4;
  font-family: "Consolas", "Monaco", monospace;
  font-size: 13px;
  line-height: 1.5;
}

.log-line {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
  padding: 2px 0;
}

:deep(.log-error) {
  color: #f44336;
}
:deep(.log-warn) {
  color: #ffc107;
}
:deep(.log-info) {
  color: #4caf50;
}
</style>