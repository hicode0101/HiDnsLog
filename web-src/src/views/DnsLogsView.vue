<script setup lang="ts">
// DNS 解析日志页（v2 核心改造）：实时刷新由旧版的 HTTP 轮询改为 WebSocket 推送，
// 前后端双端心跳检测 + 断线自动重连（见 utils/ws.ts）
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { NCard, NDataTable, NForm, NFormItem, NInput, NButton, NSwitch, NTag, useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { findDnsLogs, delDnsLog } from '../api'
import type { DnsLog, PageData } from '../types'
import { qTypeName, formatTime } from '../utils/format'
import { WsClient, type WsStatus } from '../utils/ws'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const formData = reactive({ domain: '' })
const tableData = ref<DnsLog[]>([])
const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50],
  onChange: (page: number) => {
    pagination.page = page
    loadData()
  },
  onUpdatePageSize: (pageSize: number) => {
    pagination.pageSize = pageSize
    pagination.page = 1
    loadData()
  }
})

//自动刷新开关（WS 实时推送）
const liveMode = ref(false)
const wsStatus = ref<WsStatus>('closed')
const wsRetry = ref(0)
let wsClient: WsClient | null = null
//WS 消息触发的防抖刷新句柄
let reloadDebounce: number | null = null

const columns = computed<DataTableColumns<DnsLog>>(() => [
  { title: t('dnsLogs.colDomain'), key: 'DomainName', width: 260, ellipsis: { tooltip: true } },
  { title: t('dnsLogs.colQType'), key: 'QType', width: 90, render: (row) => qTypeName(row.QType) },
  { title: t('dnsLogs.colRemoteAddr'), key: 'RemoteAddr', width: 160 },
  { title: t('dnsLogs.colLogTime'), key: 'LogTime', width: 180, render: (row) => formatTime(row.LogTime) },
  { title: t('dnsLogs.colLogDesc'), key: 'LogDesc', ellipsis: { tooltip: true } }
])

async function loadData() {
  try {
    const resp = await findDnsLogs(pagination.page, pagination.pageSize, formData.domain.trim() || undefined)
    if (resp.code === 0) {
      const pageData = resp.pageData as PageData<DnsLog>
      tableData.value = pageData.Data || []
      pagination.itemCount = pageData.TotalRows
    }
  } catch {
    //网络错误忽略（401 已由请求封装统一处理）
  }
}

function handleSearch() {
  pagination.page = 1
  loadData()
}

// ---------- WebSocket 实时刷新 ----------

function startLive() {
  if (wsClient) {
    return
  }

  wsClient = new WsClient({
    url: '/ws/dnslogs',
    onMessage: (type, data) => {
      if (type === 'dnslog') {
        //收到新日志：防抖刷新当前页，保持服务端分页为唯一事实
        if (reloadDebounce !== null) {
          clearTimeout(reloadDebounce)
        }
        reloadDebounce = window.setTimeout(() => {
          reloadDebounce = null
          loadData()
        }, 500)
      } else if (type === 'snapshot') {
        //接入快照：暂不直接渲染，统一走 loadData 保持分页一致
      }
    },
    onStatus: (status, retry) => {
      wsStatus.value = status
      wsRetry.value = retry
    }
  })

  wsClient.connect()
}

function stopLive() {
  if (wsClient) {
    wsClient.close()
    wsClient = null
  }
  wsStatus.value = 'closed'
  wsRetry.value = 0
}

function handleLiveSwitch(value: boolean) {
  if (value) {
    startLive()
  } else {
    stopLive()
  }
}

// WS 连接状态标签
const wsStatusTag = computed(() => {
  switch (wsStatus.value) {
    case 'connected':
      return { type: 'success' as const, text: t('dnsLogs.wsConnected') }
    case 'connecting':
      return { type: 'info' as const, text: t('dnsLogs.wsConnecting') }
    case 'reconnecting':
      return { type: 'warning' as const, text: t('dnsLogs.wsReconnect', { n: wsRetry.value }) }
    default:
      return { type: 'default' as const, text: t('dnsLogs.wsDisconnected') }
  }
})

// 删除日志（关键字必填，防止误清全表）
function handleDelLogs() {
  const keyword = formData.domain.trim()
  if (!keyword) {
    message.warning(t('dnsLogs.clearCheck'))
    return
  }

  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: `${t('dnsLogs.clearNotice1')}"${keyword}"${t('dnsLogs.clearNotice2')}`,
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await delDnsLog(keyword)
      if (resp.code === 0) {
        message.success(t('dnsLogs.clearSuccess'))
        loadData()
      } else {
        message.error(resp.msg)
      }
    }
  })
}

onMounted(() => {
  loadData()
  //默认开启实时刷新
  liveMode.value = true
  startLive()
})

onBeforeUnmount(() => {
  stopLive()
})
</script>

<template>
  <n-card :title="t('dnsLogs.title')" class="page-card">
    <n-form inline :show-feedback="false">
      <n-form-item :label="t('dnsLogs.domain')">
        <n-input v-model:value="formData.domain" :placeholder="t('dnsLogs.domainTips')" clearable style="width: 240px" @keyup.enter="handleSearch" />
      </n-form-item>
      <n-form-item>
        <n-button type="success" @click="handleSearch">{{ t('dnsLogs.searchBtn') }}</n-button>
      </n-form-item>
      <n-form-item>
        <n-button type="error" @click="handleDelLogs">{{ t('dnsLogs.clearBtn') }}</n-button>
      </n-form-item>
      <n-form-item>
        <n-switch v-model:value="liveMode" @update:value="handleLiveSwitch">
          <template #checked>{{ t('dnsLogs.liveOn') }}</template>
          <template #unchecked>{{ t('dnsLogs.liveOff') }}</template>
        </n-switch>
      </n-form-item>
      <n-form-item v-if="liveMode">
        <n-tag :type="wsStatusTag.type" size="small" round>{{ wsStatusTag.text }}</n-tag>
      </n-form-item>
    </n-form>

    <n-data-table
      remote
      :columns="columns"
      :data="tableData"
      :pagination="pagination"
      :bordered="false"
      style="width: 100%"
    />
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}
</style>
