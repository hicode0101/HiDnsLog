<script setup lang="ts">
// HTTP 请求日志面板：嵌入 HTTP站点 页「HTTP请求日志」选项卡（原独立页面已移除）。
// 与 DNS 日志页同一套「分页查询 + WS 实时推送」模式，
// 实时刷新由 WebSocket 推送（/ws/httplogs），前后端双端心跳 + 断线自动重连
import { computed, h, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import {
  NDataTable, NForm, NFormItem, NInput, NButton, NSwitch, NTag, NTooltip, NIcon,
  NModal, NDescriptions, NDescriptionsItem, useDialog, useMessage
} from 'naive-ui'
import type { DataTableColumns, DataTableRowKey } from 'naive-ui'
import { EyeOutline } from '@vicons/ionicons5'
import { useI18n } from 'vue-i18n'
import { findHttpLogs, delHttpLog } from '../api'
import type { HttpLog, PageData } from '../types'
import { formatTime } from '../utils/format'
import { WsClient, type WsStatus } from '../utils/ws'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const formData = reactive({ host: '' })
const tableData = ref<HttpLog[]>([])
//勾选待删除的日志（行键为 LogId）
const checkedRowKeys = ref<DataTableRowKey[]>([])
const rowKey = (row: HttpLog) => row.LogId
const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50],
  onChange: (page: number) => {
    pagination.page = page
    //翻页即重置勾选，避免误删不在当前视野内的已选记录
    checkedRowKeys.value = []
    loadData()
  },
  onUpdatePageSize: (pageSize: number) => {
    pagination.pageSize = pageSize
    pagination.page = 1
    checkedRowKeys.value = []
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

const methodTagType = (method: string) => {
  switch (method) {
    case 'GET':
      return 'success' as const
    case 'POST':
      return 'info' as const
    case 'PUT':
      return 'warning' as const
    case 'DELETE':
      return 'error' as const
    default:
      return 'default' as const
  }
}

const columns = computed<DataTableColumns<HttpLog>>(() => [
  { type: 'selection' },
  { title: t('httpLogs.colTime'), key: 'LogTime', width: 180, render: (row) => formatTime(row.LogTime) },
  { title: t('httpLogs.colHost'), key: 'HostName', width: 220, ellipsis: { tooltip: true } },
  {
    //进入的监听：HTTP / HTTPS（历史数据为空串展示 -）
    title: t('httpLogs.colListenType'),
    key: 'ListenType',
    width: 80,
    render: (row) =>
      row.ListenType
        ? h(NTag, { type: row.ListenType === 'HTTPS' ? 'warning' : 'info', size: 'small', bordered: false }, { default: () => row.ListenType })
        : '-'
  },
  {
    title: t('httpLogs.colMethod'),
    key: 'Method',
    width: 100,
    render: (row) => h(NTag, { type: methodTagType(row.Method), size: 'small', bordered: false }, { default: () => row.Method })
  },
  { title: t('httpLogs.colPath'), key: 'Path', width: 260, ellipsis: { tooltip: true } },
  { title: t('httpLogs.colStatus'), key: 'StatusCode', width: 90 },
  { title: t('httpLogs.colRemoteAddr'), key: 'RemoteAddr', width: 150 },
  { title: t('httpLogs.colUserAgent'), key: 'UserAgent', ellipsis: { tooltip: true } },
  {
    //操作列：图标按钮弹出详情（表格内 UA 截断省略，详情弹窗完整展示）
    title: t('common.operation'),
    key: 'operations',
    width: 70,
    render: (row) =>
      h(NTooltip, null, {
        trigger: () =>
          h(
            NButton,
            { size: 'small', quaternary: true, circle: true, type: 'primary', onClick: () => openDetail(row) },
            { icon: () => h(NIcon, null, { default: () => h(EyeOutline) }) }
          ),
        default: () => t('httpLogs.detail')
      })
  }
])

//日志详情弹窗
const showDetail = ref(false)
const detailRow = ref<HttpLog | null>(null)

function openDetail(row: HttpLog) {
  detailRow.value = row
  showDetail.value = true
}

async function loadData() {
  try {
    const resp = await findHttpLogs(pagination.page, pagination.pageSize, formData.host.trim() || undefined)
    if (resp.code === 0) {
      const pageData = resp.pageData as PageData<HttpLog>
      tableData.value = pageData.Data || []
      pagination.itemCount = pageData.TotalRows
    }
  } catch {
    //网络错误忽略（401 已由请求封装统一处理）
  }
}

function handleSearch() {
  pagination.page = 1
  //重新查询即重置勾选
  checkedRowKeys.value = []
  loadData()
}

// ---------- WebSocket 实时刷新 ----------

function startLive() {
  if (wsClient) {
    return
  }

  wsClient = new WsClient({
    url: '/ws/httplogs',
    onMessage: (type, data) => {
      if (type === 'httplog') {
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
      return { type: 'success' as const, text: t('httpLogs.wsConnected') }
    case 'connecting':
      return { type: 'info' as const, text: t('httpLogs.wsConnecting') }
    case 'reconnecting':
      return { type: 'warning' as const, text: t('httpLogs.wsReconnect', { n: wsRetry.value }) }
    default:
      return { type: 'default' as const, text: t('httpLogs.wsDisconnected') }
  }
})

// 删除日志（按勾选记录；未勾选时提示）
function handleDelLogs() {
  if (checkedRowKeys.value.length === 0) {
    message.warning(t('httpLogs.clearCheck'))
    return
  }

  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: t('httpLogs.delConfirm', { n: checkedRowKeys.value.length }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await delHttpLog(checkedRowKeys.value.map((key) => Number(key)))
      if (resp.code === 0) {
        message.success(t('httpLogs.clearSuccess'))
        checkedRowKeys.value = []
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
  <n-form inline :show-feedback="false">
    <n-form-item :label="t('httpLogs.host')">
      <n-input v-model:value="formData.host" :placeholder="t('httpLogs.hostTips')" clearable style="width: 240px" @keyup.enter="handleSearch" />
    </n-form-item>
    <n-form-item>
      <n-button type="success" @click="handleSearch">{{ t('httpLogs.searchBtn') }}</n-button>
    </n-form-item>
    <n-form-item>
      <n-button type="error" @click="handleDelLogs">{{ t('httpLogs.clearBtn') }}</n-button>
    </n-form-item>
    <n-form-item>
      <n-switch v-model:value="liveMode" @update:value="handleLiveSwitch">
        <template #checked>{{ t('httpLogs.liveOn') }}</template>
        <template #unchecked>{{ t('httpLogs.liveOff') }}</template>
      </n-switch>
    </n-form-item>
    <n-form-item v-if="liveMode">
      <n-tag :type="wsStatusTag.type" size="small" round>{{ wsStatusTag.text }}</n-tag>
    </n-form-item>
  </n-form>

  <n-data-table
    remote
    :row-key="rowKey"
    :checked-row-keys="checkedRowKeys"
    @update:checked-row-keys="(keys: DataTableRowKey[]) => (checkedRowKeys = keys)"
    :columns="columns"
    :data="tableData"
    :pagination="pagination"
    :bordered="false"
    style="width: 100%"
  />

  <!-- 日志详情弹窗：逐项展示该条记录的全部字段；User-Agent 等长值自动换行，不截断 -->
  <n-modal v-model:show="showDetail" preset="card" :title="t('httpLogs.detailTitle')" style="width: 730px">
    <n-descriptions v-if="detailRow" bordered :column="1" label-placement="left" size="small">
      <n-descriptions-item :label="t('httpLogs.colLogId')">{{ detailRow.LogId }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colTime')">{{ formatTime(detailRow.LogTime) }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colHost')">{{ detailRow.HostName }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colMethod')">{{ detailRow.Method }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colPath')">
        <span class="detail-val">{{ detailRow.Path }}</span>
      </n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colProto')">{{ detailRow.Proto }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colListenType')">{{ detailRow.ListenType || '-' }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colStatus')">{{ detailRow.StatusCode }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colRemoteAddr')">{{ detailRow.RemoteAddr }}</n-descriptions-item>
      <n-descriptions-item :label="t('httpLogs.colUserAgent')">
        <span class="detail-val">{{ detailRow.UserAgent || '-' }}</span>
      </n-descriptions-item>
    </n-descriptions>
  </n-modal>
</template>

<style scoped>
/* 详情弹窗长值（路径 / User-Agent）：任意字符处换行，保证完整可见 */
.detail-val {
  word-break: break-all;
  white-space: pre-wrap;
}
</style>
