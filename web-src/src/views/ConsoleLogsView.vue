<script setup lang="ts">
// 运行日志查看器（超管）：WebSocket 连接 /ws/console 实时 tail 运行日志，
// 带心跳与断线重连（复用 utils/ws.ts）
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { NCard, NButton, NSwitch, NTag, NSpace, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadDnsStats, changeDebugLog } from '../api'
import { WsClient, type WsStatus } from '../utils/ws'
import { escapeHtml } from '../utils/format'

const { t } = useI18n()
const message = useMessage()

const connected = ref(false)
const autoScroll = ref(true)
const logLines = ref<string[]>([])
const consoleBox = ref<HTMLElement | null>(null)

const isSuper = localStorage.getItem('isSuper') === 'true'
// 后端详细日志输出开关状态（挂到运行日志页，由快捷功能页迁入）
const debugLog = ref(false)

const wsStatus = ref<WsStatus>('closed')
const wsRetry = ref(0)

let wsClient: WsClient | null = null

const MAX_LINES = 2000

function statusTag() {
  switch (wsStatus.value) {
    case 'connected':
      return { type: 'success' as const, text: t('consoleLogs.statusConnected') }
    case 'connecting':
    case 'reconnecting':
      return { type: 'warning' as const, text: t('consoleLogs.statusReconnect', { n: wsRetry.value }) }
    default:
      return { type: 'default' as const, text: t('consoleLogs.statusDisconnected') }
  }
}

function handleConnect() {
  if (wsClient) {
    return
  }

  wsClient = new WsClient({
    url: '/ws/console',
    onMessage: (type, data) => {
      if (type === 'line' && typeof data === 'string') {
        logLines.value.push(data)
        //限制缓存行数，避免长连接内存膨胀
        if (logLines.value.length > MAX_LINES) {
          logLines.value.splice(0, logLines.value.length - MAX_LINES)
        }
        nextTick(() => {
          if (autoScroll.value && consoleBox.value) {
            consoleBox.value.scrollTop = consoleBox.value.scrollHeight
          }
        })
      }
    },
    onStatus: (status, retry) => {
      wsStatus.value = status
      wsRetry.value = retry
      connected.value = status === 'connected'
    }
  })

  wsClient.connect()
}

function handleDisconnect() {
  if (wsClient) {
    wsClient.close()
    wsClient = null
  }
  wsStatus.value = 'closed'
  connected.value = false
}

function handleClear() {
  logLines.value = []
}

// 切换后端详细日志输出；失败时回读真实状态，避免界面与后端不一致
async function handleDebugChange(value: boolean) {
  const resp = await changeDebugLog(value)
  if (resp.code === 0) {
    message.success(t('common.success'))
    debugLog.value = value
  } else {
    message.error(resp.msg || t('common.failed'))
    refreshDebugLog()
  }
}

// 读取当前详细日志开关状态（复用快捷功能的 stats 接口，无独立查询端点）
async function refreshDebugLog() {
  try {
    const resp = await loadDnsStats()
    if (resp.code === 0) {
      debugLog.value = resp.ConsoleDebugLog ?? false
    }
  } catch {
    /* ignore */
  }
}

onMounted(refreshDebugLog)

onBeforeUnmount(() => {
  handleDisconnect()
})
</script>

<template>
  <n-card :title="t('consoleLogs.title')" class="page-card">
    <n-space align="center" style="margin-bottom: 12px">
      <n-button v-if="!connected" type="success" @click="handleConnect">{{ t('consoleLogs.connectBtn') }}</n-button>
      <n-button v-else type="error" @click="handleDisconnect">{{ t('consoleLogs.disconnectBtn') }}</n-button>

      <n-button tertiary @click="handleClear">{{ t('consoleLogs.clearBtn') }}</n-button>

      <n-switch v-model:value="autoScroll">
        <template #checked>{{ t('consoleLogs.autoScrollTips') }}</template>
        <template #unchecked>{{ t('consoleLogs.autoScrollTips') }}</template>
      </n-switch>

      <n-switch :value="debugLog" :disabled="!isSuper" @update:value="handleDebugChange">
        <template #checked>{{ t('consoleLogs.debugLog') }}</template>
        <template #unchecked>{{ t('consoleLogs.debugLog') }}</template>
      </n-switch>

      <n-tag :type="statusTag().type" size="small" round>{{ statusTag().text }}</n-tag>
    </n-space>

    <div ref="consoleBox" class="console-box">
      <div v-for="(line, idx) in logLines" :key="idx" v-html="escapeHtml(line)"></div>
      <div v-if="logLines.length === 0" style="color: #5a6b7d">- {{ connected ? '...' : t('consoleLogs.connectFirst') }} -</div>
    </div>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}
</style>
