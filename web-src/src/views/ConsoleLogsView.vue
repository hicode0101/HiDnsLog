<script setup lang="ts">
// 运行日志查看器（超管）：WebSocket 连接 /ws/console 实时 tail 运行日志，
// 带心跳与断线重连（复用 utils/ws.ts）
import { nextTick, onBeforeUnmount, ref } from 'vue'
import { NCard, NButton, NSwitch, NTag, NSpace, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { WsClient, type WsStatus } from '../utils/ws'
import { escapeHtml } from '../utils/format'

const { t } = useI18n()
const message = useMessage()

const connected = ref(false)
const autoScroll = ref(true)
const logLines = ref<string[]>([])
const consoleBox = ref<HTMLElement | null>(null)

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
