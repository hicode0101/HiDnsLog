<script setup lang="ts">
// HTTP 站点管理页：Tab 三页签布局——「HTTP 服务状态」（启停/统计/监听设置）+「站点配置」（增删改查）
// +「HTTP请求日志」（实时请求日志，复用 HttpLogPanel 面板组件）。
// 站点与监听配置保存后后端自动重启监听生效；启停开关持久化到 config.json
import { computed, h, onMounted, reactive, ref } from 'vue'
import {
  NCard, NDataTable, NForm, NFormItem, NInput, NButton, NSelect, NSwitch,
  NModal, NInputNumber, NTag, NTabs, NTabPane, NTooltip, NStatistic,
  NNumberAnimation, NDivider, NSpace, NInputGroup, NTree, NEmpty, NIcon, NAutoComplete, useDialog, useMessage
} from 'naive-ui'
import type { DataTableColumns, TreeOption, SelectOption } from 'naive-ui'
import { FolderOutline, DocumentOutline } from '@vicons/ionicons5'
import { useI18n } from 'vue-i18n'
import {
  findHttpSites, saveHttpSite, deleteHttpSite, listCertFiles,
  loadHttpStatus, startHttpService, stopHttpService, saveHttpSettings
} from '../api'
import type { HttpSite, PageData, CertFileNode } from '../types'
import { HTTP_LISTEN_TYPE_OPTIONS, HTTP_SITE_TYPE_OPTIONS, HTTP_REDIRECT_CODE_OPTIONS } from '../types'
import { formatTime } from '../utils/format'
import HttpLogPanel from '../components/HttpLogPanel.vue'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const isSuper = localStorage.getItem('isSuper') === 'true'

// ---------- 服务状态页签 ----------

const serviceStatus = reactive({
  Running: false,
  Module: 'off',
  Addr: '',
  HttpsAddr: '',
  HttpSiteCount: 0,
  HttpsSiteCount: 0,
  LogCount: 0
})
const statusLoading = ref(false)

//监听地址设置表单
const settingsForm = reactive({ Addr: '', HttpsAddr: '' })

const runTag = computed(() =>
  serviceStatus.Running
    ? { type: 'success' as const, text: t('httpSites.statusRunning') }
    : { type: 'error' as const, text: t('httpSites.statusStopped') }
)

async function loadStatus() {
  try {
    const resp = await loadHttpStatus()
    if (resp.code === 0) {
      Object.assign(serviceStatus, {
        Running: resp.Running,
        Module: resp.Module,
        Addr: resp.Addr,
        HttpsAddr: resp.HttpsAddr,
        HttpSiteCount: resp.HttpSiteCount,
        HttpsSiteCount: resp.HttpsSiteCount,
        LogCount: resp.LogCount
      })
      settingsForm.Addr = resp.Addr
      settingsForm.HttpsAddr = resp.HttpsAddr
    }
  } catch {
    /* ignore */
  }
}

function handleStart() {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: `${t('httpSites.startNotice1')}"${serviceStatus.Addr}" / "${serviceStatus.HttpsAddr}"${t('httpSites.startNotice2')}`,
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      statusLoading.value = true
      try {
        const resp = await startHttpService()
        if (resp.code === 0) {
          message.success(t('httpSites.startSuccess'))
        } else {
          message.error(`${t('httpSites.startFailed')}: ${resp.msg}`)
        }
      } finally {
        statusLoading.value = false
        loadStatus()
      }
    }
  })
}

function handleStop() {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: t('httpSites.stopNotice'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      statusLoading.value = true
      try {
        const resp = await stopHttpService()
        if (resp.code === 0) {
          message.success(t('httpSites.stopSuccess'))
        } else {
          message.error(`${t('httpSites.stopFailed')}: ${resp.msg}`)
        }
      } finally {
        statusLoading.value = false
        loadStatus()
      }
    }
  })
}

async function handleSaveSettings() {
  if (!settingsForm.Addr.trim() || !settingsForm.HttpsAddr.trim()) {
    message.warning(t('httpSites.settingsAddrRequired'))
    return
  }
  if (settingsForm.Addr.trim() === settingsForm.HttpsAddr.trim()) {
    message.warning(t('httpSites.settingsAddrSame'))
    return
  }

  statusLoading.value = true
  try {
    const resp = await saveHttpSettings(settingsForm.Addr.trim(), settingsForm.HttpsAddr.trim())
    if (resp.code === 0) {
      message.success(t('httpSites.settingsSaveSuccess'))
    } else {
      message.error(`${t('httpSites.settingsSaveFailed')}: ${resp.msg}`)
    }
  } finally {
    statusLoading.value = false
    loadStatus()
  }
}

// ---------- 站点配置页签 ----------

const formData = reactive({ host: '' })
const tableData = ref<HttpSite[]>([])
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

//编辑弹窗
const showModal = ref(false)
const editIsAdd = ref(true)
const editForm = reactive<HttpSite>(createEmptySite())

function createEmptySite(): HttpSite {
  return {
    SiteId: 0,
    HostName: '',
    ListenType: 'HTTP',
    SType: 'text',
    Static: { WebRoot: '', DefaultPage: 'index.html', ListDir: false },
    Text: { TextContent: 'OK', ContentType: 'text/plain', StatusCode: 200 },
    Redirect: { TargetUrl: 'https://', RedirectCode: 302, PreservePath: true, PreserveQuery: true },
    CertFile: '',
    KeyFile: '',
    NeedLog: true,
    Enabled: true
  }
}

const listenTypeOptions = HTTP_LISTEN_TYPE_OPTIONS
const redirectCodeOptions = HTTP_REDIRECT_CODE_OPTIONS

//站点类型下拉：文案显示中文、值保留英文代码（static/text/redirect）
const siteTypeOptions = computed(() =>
  HTTP_SITE_TYPE_OPTIONS.map((o) => ({ label: t(`httpSites.stypeLabel_${o.value}`), value: o.value }))
)

//站点类型值转中文文案（表格列展示用），未知值原样返回
const siteTypeLabel = (v: string) => (['static', 'text', 'redirect'].includes(v) ? t(`httpSites.stypeLabel_${v}`) : v)

//默认站点主机头（存储值）：同一监听（同协议同端口）下仅允许一个，保存时由后端校验
const HttpDefaultHostName = '<default>'

//默认站点开关：复用 HostName=<default> 兜底主机头存储，
//开启后主机头固定为 <default>，输入框禁用；关闭后清空由用户填写
const isDefaultSite = computed<boolean>({
  get: () => editForm.HostName === HttpDefaultHostName,
  set: (on) => {
    editForm.HostName = on ? HttpDefaultHostName : ''
  }
})

//站点类型下拉项：悬停显示该类型的用途说明
const renderSiteTypeLabel = (option: SelectOption) =>
  h(
    NTooltip,
    { trigger: 'hover', placement: 'right', style: 'max-width: 320px' },
    {
      trigger: () => h('span', null, String(option.label ?? '')),
      default: () => t(`httpSites.stypeTip_${option.value}`)
    }
  )

//Content-Type 常用建议：label 为选中后写入输入框的实际值（AutoComplete 选中写 label），
//菜单里经 render-label 显示为「用途（实际值）」；不过滤、聚焦即全量展示，可自行输入任意值
const contentTypeTips: Record<string, string> = {
  'text/plain; charset=utf-8': 'text',
  'application/json': 'json',
  'application/xml': 'xml'
}

const contentTypeOptions = computed(() => Object.keys(contentTypeTips).map((v) => ({ label: v, value: v })))

const renderContentTypeLabel = (option: SelectOption) => {
  const value = String(option.value ?? '')
  const tipKey = contentTypeTips[value]
  return h('span', null, tipKey ? `${t(`httpSites.contentTypeTip_${tipKey}`)}（${value}）` : value)
}

const columns = computed<DataTableColumns<HttpSite>>(() => [
  { title: t('httpSites.colHost'), key: 'HostName', width: 220, ellipsis: { tooltip: true } },
  {
    title: t('httpSites.colListenType'),
    key: 'ListenType',
    width: 100,
    render: (row) =>
      h(NTag, { type: row.ListenType === 'HTTPS' ? 'warning' : 'info', size: 'small', bordered: false }, { default: () => row.ListenType })
  },
  { title: t('httpSites.colSType'), key: 'SType', width: 100, render: (row) => siteTypeLabel(row.SType) },
  {
    title: t('httpSites.colNeedLog'),
    key: 'NeedLog',
    width: 90,
    render: (row) => (row.NeedLog ? t('common.yes') : t('common.no'))
  },
  {
    title: t('httpSites.colEnabled'),
    key: 'Enabled',
    width: 90,
    render: (row) => (row.Enabled ? t('common.yes') : t('common.no'))
  },
  { title: t('httpSites.colLastUpdate'), key: 'LastUpdate', width: 180, render: (row) => formatTime(row.LastUpdate) },
  {
    title: t('common.operation'),
    key: 'operations',
    width: 160,
    render: (row) =>
      h('div', { style: 'display:flex;gap:8px' }, [
        h(
          NButton,
          { size: 'small', onClick: () => openEdit(row), disabled: !isSuper },
          { default: () => t('httpSites.edit') }
        ),
        h(
          NButton,
          { size: 'small', type: 'error', ghost: true, onClick: () => handleDelete(row), disabled: !isSuper },
          { default: () => t('httpSites.delete') }
        )
      ])
  }
])

async function loadData() {
  try {
    const resp = await findHttpSites(pagination.page, pagination.pageSize, formData.host.trim() || undefined)
    if (resp.code === 0) {
      const pageData = resp.pageData as PageData<HttpSite>
      tableData.value = pageData.Data || []
      pagination.itemCount = pageData.TotalRows
    }
  } catch {
    /* ignore */
  }
}

function handleSearch() {
  pagination.page = 1
  loadData()
}

function openAdd() {
  editIsAdd.value = true
  Object.assign(editForm, createEmptySite())
  showModal.value = true
}

function openEdit(row: HttpSite) {
  editIsAdd.value = false
  Object.assign(editForm, createEmptySite(), {
    SiteId: row.SiteId,
    HostName: row.HostName,
    ListenType: row.ListenType,
    SType: row.SType,
    Static: row.Static || { WebRoot: '', DefaultPage: 'index.html', ListDir: false },
    Text: row.Text || { TextContent: 'OK', ContentType: 'text/plain', StatusCode: 200 },
    //跳转状态码已收敛为仅 302：历史数据中的其它状态码在编辑时统一归一化
    Redirect: { ...(row.Redirect || { TargetUrl: 'https://', PreservePath: true, PreserveQuery: true }), RedirectCode: 302 },
    CertFile: row.CertFile,
    KeyFile: row.KeyFile,
    NeedLog: row.NeedLog,
    Enabled: row.Enabled
  })
  showModal.value = true
}

async function handleSave() {
  if (!editForm.HostName.trim()) {
    message.warning(t('httpSites.formHostRequired'))
    return
  }
  if (editForm.SType === 'static' && !editForm.Static?.WebRoot.trim()) {
    message.warning(t('httpSites.formWebRootRequired'))
    return
  }
  if (editForm.SType === 'text' && !editForm.Text?.TextContent) {
    message.warning(t('httpSites.formTextRequired'))
    return
  }
  if (editForm.SType === 'redirect' && !editForm.Redirect?.TargetUrl.trim()) {
    message.warning(t('httpSites.formTargetUrlRequired'))
    return
  }
  //HTTPS 站点：证书文件与私钥文件必填（后端同样校验）
  if (editForm.ListenType === 'HTTPS' && (!editForm.CertFile.trim() || !editForm.KeyFile.trim())) {
    message.warning(t('httpSites.formCertRequired'))
    return
  }

  const resp = await saveHttpSite({ ...editForm, HostName: editForm.HostName.trim() })
  if (resp.code === 0) {
    message.success(t('httpSites.saveSuccess'))
    showModal.value = false
    loadData()
    loadStatus()
  } else {
    message.error(`${t('httpSites.saveFailed')}: ${resp.msg}`)
  }
}

function handleDelete(row: HttpSite) {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: `${t('httpSites.delNotice1')}"${row.HostName}"${t('httpSites.delNotice2')}`,
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await deleteHttpSite(row.SiteId)
      if (resp.code === 0) {
        message.success(t('httpSites.delSuccess'))
        loadData()
        loadStatus()
      } else {
        message.error(`${t('httpSites.delFailed')}: ${resp.msg}`)
      }
    }
  })
}

// ---------- 证书在线选择（sslcert 主目录树） ----------

const showCertPicker = ref(false)
//当前选择器写入的目标输入框：证书文件 / 私钥文件
const certPickerTarget = ref<'CertFile' | 'KeyFile'>('CertFile')
const certTree = ref<CertFileNode[]>([])
const certSelectedKey = ref<string | null>(null)
//按 Path 建索引：确认选择时判断节点类型（目录不可作为证书）
const certNodeMap = new Map<string, CertFileNode>()

//CertFileNode 树转 NTree 数据源（key 用 sslcert 相对路径；目录/文件节点前置不同图标）
function toTreeOptions(nodes: CertFileNode[]): TreeOption[] {
  return nodes.map((node) => ({
    key: node.Path,
    label: node.Name,
    isLeaf: !node.IsDir,
    prefix: () =>
      h(
        NIcon,
        { size: 16, style: node.IsDir ? 'color: #f0a020' : 'color: #8f8f8f' },
        { default: () => h(node.IsDir ? FolderOutline : DocumentOutline) }
      ),
    children: node.Children ? toTreeOptions(node.Children) : undefined
  }))
}

const certTreeOptions = computed<TreeOption[]>(() => toTreeOptions(certTree.value))
const certSelectedKeys = computed<string[]>(() => (certSelectedKey.value ? [certSelectedKey.value] : []))

function indexCertNodes(nodes: CertFileNode[]) {
  for (const node of nodes) {
    certNodeMap.set(node.Path, node)
    if (node.Children) indexCertNodes(node.Children)
  }
}

async function openCertPicker(target: 'CertFile' | 'KeyFile') {
  certPickerTarget.value = target
  certSelectedKey.value = null
  certTree.value = []
  certNodeMap.clear()

  //每次打开都重新拉取，保证看到 sslcert 的最新内容
  const resp = await listCertFiles()
  if (resp.code === 0) {
    const tree = (resp.tree || []) as CertFileNode[]
    indexCertNodes(tree)
    certTree.value = tree
  }
  showCertPicker.value = true
}

//确认选择：仅允许文件节点，写入对应输入框（sslcert 相对路径，加载时由后端限定在该目录内解析）
function confirmCertPick() {
  const node = certSelectedKey.value ? certNodeMap.get(certSelectedKey.value) : null
  if (!node || node.IsDir) {
    message.warning(t('httpSites.certPickerNeedFile'))
    return
  }
  editForm[certPickerTarget.value] = node.Path
  showCertPicker.value = false
}

//双击节点：文件夹切换展开/收起（与点击展开箭头等效），文件直接选用
function handleCertNodeDblclick(option: TreeOption, event?: MouseEvent) {
  const node = certNodeMap.get(String(option.key))
  if (!node) {
    return
  }

  if (node.IsDir) {
    //双击文件夹 = 触发该节点展开箭头的点击，展开状态由 NTree 内部维护，保证与箭头操作一致；
    //nodeProps 挂在 content 上，switcher 是其兄弟节点，需先爬到 .n-tree-node 包装层
    const nodeEl = (event?.currentTarget as HTMLElement | null)?.closest(".n-tree-node")
    nodeEl?.querySelector(".n-tree-node-switcher")?.dispatchEvent(new MouseEvent("click", { bubbles: true }))
    return
  }

  editForm[certPickerTarget.value] = node.Path
  showCertPicker.value = false
}

//节点属性：挂双击事件
const certNodeProps = ({ option }: { option: TreeOption }) => ({
  onDblclick: (e: MouseEvent) => handleCertNodeDblclick(option, e)
})

onMounted(() => {
  loadStatus()
  loadData()
})
</script>

<template>
  <n-card class="page-card">
    <n-tabs type="line" animated default-value="service">
      <!-- ==================== 页签一：HTTP 服务状态 ==================== -->
      <n-tab-pane name="service" :tab="t('httpSites.statusTitle')" :display-directive="'show'">
        <!-- 状态与启停操作：左右分布，不再与统计挤在一行 -->
        <div class="status-row">
          <div class="status-main">
            <n-tag :type="runTag.type" size="large" round>{{ runTag.text }}</n-tag>
            <span class="status-hint">
              {{ serviceStatus.Running ? t('httpSites.statusHintRunning') : t('httpSites.statusHintStopped') }}
            </span>
          </div>
          <n-space>
            <n-button type="success" :loading="statusLoading" :disabled="!isSuper || serviceStatus.Running" @click="handleStart">
              {{ t('httpSites.startBtn') }}
            </n-button>
            <n-button type="error" :loading="statusLoading" :disabled="!isSuper || !serviceStatus.Running" @click="handleStop">
              {{ t('httpSites.stopBtn') }}
            </n-button>
          </n-space>
        </div>

        <!-- 统计指标（与快捷功能页同款数字动画统计） -->
        <n-space :size="64" style="margin: 28px 0 8px">
          <n-statistic :label="t('httpSites.statHttpSites')">
            <n-number-animation :from="0" :to="serviceStatus.HttpSiteCount" />
          </n-statistic>
          <n-statistic :label="t('httpSites.statHttpsSites')">
            <n-number-animation :from="0" :to="serviceStatus.HttpsSiteCount" />
          </n-statistic>
          <n-statistic :label="t('httpSites.statLogCount')">
            <n-number-animation :from="0" :to="serviceStatus.LogCount" />
          </n-statistic>
        </n-space>

        <!-- 监听设置：纵向表单 + 悬停帮助 -->
        <n-divider title-placement="left" style="margin-top: 32px">{{ t('httpSites.settingsTitle') }}</n-divider>

        <n-form label-placement="left" label-width="120" style="max-width: 660px">
          <n-form-item :label="t('httpSites.formAddr')">
            <n-tooltip trigger="hover" placement="top-start" :style="{ maxWidth: '480px' }">
              <template #trigger>
                <n-input v-model:value="settingsForm.Addr" :disabled="!isSuper" placeholder=":80" />
              </template>
              <div class="tip-line tip-title">{{ t('httpSites.addrHelpTitle') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpAll') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpIp') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpV6') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpEmpty') }}</div>
            </n-tooltip>
          </n-form-item>
          <n-form-item :label="t('httpSites.formHttpsAddr')">
            <n-tooltip trigger="hover" placement="top-start" :style="{ maxWidth: '480px' }">
              <template #trigger>
                <n-input v-model:value="settingsForm.HttpsAddr" :disabled="!isSuper" placeholder=":443" />
              </template>
              <div class="tip-line tip-title">{{ t('httpSites.addrHelpTitle') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpAll') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpIp') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpV6') }}</div>
              <div class="tip-line">{{ t('httpSites.addrHelpEmpty') }}</div>
            </n-tooltip>
          </n-form-item>
          <n-form-item :show-feedback="false">
            <n-button type="primary" :loading="statusLoading" :disabled="!isSuper" @click="handleSaveSettings">
              {{ t('httpSites.settingsSaveBtn') }}
            </n-button>
          </n-form-item>
        </n-form>
      </n-tab-pane>

      <!-- ==================== 页签二：站点配置 ==================== -->
      <n-tab-pane name="sites" :tab="t('httpSites.title')">
        <n-form inline :show-feedback="false">
          <n-form-item :label="t('httpSites.host')">
            <n-input v-model:value="formData.host" :placeholder="t('httpSites.hostTips')" clearable style="width: 240px" @keyup.enter="handleSearch" />
          </n-form-item>
          <n-form-item>
            <n-button type="success" @click="handleSearch">{{ t('httpSites.searchBtn') }}</n-button>
          </n-form-item>
          <n-form-item>
            <n-button type="primary" :disabled="!isSuper" @click="openAdd">{{ t('httpSites.addBtn') }}</n-button>
          </n-form-item>
        </n-form>

        <n-data-table remote :columns="columns" :data="tableData" :pagination="pagination" :bordered="false" style="width: 100%" />
      </n-tab-pane>

      <!-- ==================== 页签三：HTTP请求日志（保持挂载，切走后 WS 推送不中断） ==================== -->
      <n-tab-pane name="httplogs" :tab="t('httpLogs.title')" :display-directive="'show'">
        <HttpLogPanel />
      </n-tab-pane>
    </n-tabs>

    <!-- 新增/编辑弹窗 -->
    <!-- 遮罩不可点击关闭：避免输入一半误点遮罩导致数据丢失 -->
    <n-modal
      v-model:show="showModal"
      preset="card"
      :title="editIsAdd ? t('httpSites.editTitleAdd') : t('httpSites.editTitleEdit')"
      :mask-closable="false"
      :auto-focus="false"
      style="width: 600px"
    >
      <n-form label-placement="left" label-width="120">
        <n-form-item :label="t('httpSites.formHost')">
          <n-input
            v-model:value="editForm.HostName"
            :placeholder="t('httpSites.formHostTips')"
            :disabled="isDefaultSite"
          />
        </n-form-item>
        <n-form-item :label="t('httpSites.formIsDefault')">
          <n-switch v-model:value="isDefaultSite" />
          <span class="switch-hint">{{ t('httpSites.formIsDefaultTips') }}</span>
        </n-form-item>
        <n-form-item :label="t('httpSites.formListenType')">
          <n-select v-model:value="editForm.ListenType" :options="listenTypeOptions" />
        </n-form-item>
        <n-form-item :label="t('httpSites.formSType')">
          <n-select v-model:value="editForm.SType" :options="siteTypeOptions" :render-label="renderSiteTypeLabel" />
        </n-form-item>

        <!-- static 子表单 -->
        <template v-if="editForm.SType === 'static'">
          <n-form-item :label="t('httpSites.formWebRoot')">
            <n-input v-model:value="editForm.Static!.WebRoot" :placeholder="t('httpSites.formWebRootTips')" />
          </n-form-item>
          <n-form-item :label="t('httpSites.formDefaultPage')">
            <n-input v-model:value="editForm.Static!.DefaultPage" :placeholder="t('httpSites.formDefaultPageTips')" />
          </n-form-item>
          <n-form-item :label="t('httpSites.formListDir')">
            <n-switch v-model:value="editForm.Static!.ListDir" />
          </n-form-item>
        </template>

        <!-- text 子表单 -->
        <template v-if="editForm.SType === 'text'">
          <n-form-item :label="t('httpSites.formTextContent')">
            <n-input v-model:value="editForm.Text!.TextContent" type="textarea" :rows="3" />
          </n-form-item>
          <n-form-item :label="t('httpSites.formContentType')">
            <n-auto-complete
              v-model:value="editForm.Text!.ContentType"
              :options="contentTypeOptions"
              :render-label="renderContentTypeLabel"
              :get-show="() => true"
              :filter="() => true"
              blur-after-select
              placeholder="text/plain"
            />
          </n-form-item>
          <n-form-item :label="t('httpSites.formStatusCode')">
            <n-input-number v-model:value="editForm.Text!.StatusCode" :min="100" :max="599" style="width: 100%" />
          </n-form-item>
        </template>

        <!-- redirect 子表单 -->
        <template v-if="editForm.SType === 'redirect'">
          <n-form-item :label="t('httpSites.formTargetUrl')">
            <n-input v-model:value="editForm.Redirect!.TargetUrl" placeholder="https://example.com" />
          </n-form-item>
          <n-form-item :label="t('httpSites.formRedirectCode')">
            <n-select v-model:value="editForm.Redirect!.RedirectCode" :options="redirectCodeOptions" />
          </n-form-item>
          <n-form-item :label="t('httpSites.formPreservePath')">
            <n-switch v-model:value="editForm.Redirect!.PreservePath" />
          </n-form-item>
          <n-form-item :label="t('httpSites.formPreserveQuery')">
            <n-switch v-model:value="editForm.Redirect!.PreserveQuery" />
          </n-form-item>
        </template>

        <!-- HTTPS 证书（在线选择按钮：从 sslcert 主目录树中挑选） -->
        <template v-if="editForm.ListenType === 'HTTPS'">
          <n-form-item :label="t('httpSites.formCertFile')">
            <n-input-group>
              <n-input v-model:value="editForm.CertFile" :placeholder="t('httpSites.formCertFileTips')" />
              <n-button type="primary" ghost @click="openCertPicker('CertFile')">{{ t('httpSites.certPickerBtn') }}</n-button>
            </n-input-group>
          </n-form-item>
          <n-form-item :label="t('httpSites.formKeyFile')">
            <n-input-group>
              <n-input v-model:value="editForm.KeyFile" :placeholder="t('httpSites.formKeyFileTips')" />
              <n-button type="primary" ghost @click="openCertPicker('KeyFile')">{{ t('httpSites.certPickerBtn') }}</n-button>
            </n-input-group>
          </n-form-item>
        </template>

        <n-form-item :label="t('httpSites.formNeedLog')">
          <n-switch v-model:value="editForm.NeedLog" />
        </n-form-item>
        <n-form-item :label="t('httpSites.formEnabled')">
          <n-switch v-model:value="editForm.Enabled" />
        </n-form-item>
      </n-form>

      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 12px">
          <n-button @click="showModal = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" @click="handleSave">{{ t('httpSites.saveBtn') }}</n-button>
        </div>
      </template>
    </n-modal>

    <!-- 在线选择证书：整树列出程序目录 sslcert 下的文件与子目录，逐层展开；
         浏览与后续证书加载都锁定在 sslcert 目录内，无法越界（后端约束） -->
    <n-modal
      v-model:show="showCertPicker"
      preset="card"
      :title="t('httpSites.certPickerTitle')"
      style="width: 480px"
      :mask-closable="false"
    >
      <n-empty v-if="certTree.length === 0" :description="t('httpSites.certPickerEmpty')" style="padding: 40px 0" />
      <n-tree
        v-else
        block-line
        selectable
        :data="certTreeOptions"
        :selected-keys="certSelectedKeys"
        @update:selected-keys="(keys: (string | number)[]) => (certSelectedKey = keys.length ? String(keys[0]) : null)"
        :node-props="certNodeProps"
        :theme-overrides="{
          nodeColorHover: 'rgba(24, 160, 88, 0.14)',
          nodeColorPressed: 'rgba(24, 160, 88, 0.28)',
          nodeColorActive: 'rgba(24, 160, 88, 0.4)'
        }"
        style="max-height: 380px; overflow: auto"
      />

      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 12px">
          <n-button @click="showCertPicker = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" @click="confirmCertPick">{{ t('common.confirm') }}</n-button>
        </div>
      </template>
    </n-modal>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

/* 状态区：左右布局，左侧状态+说明、右侧启停按钮 */
.status-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.status-main {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-hint {
  color: #999;
  font-size: 13px;
}

/* 监听地址悬停帮助：多行排版 */
.tip-line {
  line-height: 1.9;
}

.tip-title {
  font-weight: 600;
  margin-bottom: 2px;
}

/* 开关右侧说明文字（默认站点） */
.switch-hint {
  margin-left: 10px;
  color: #999;
  font-size: 13px;
}
</style>
