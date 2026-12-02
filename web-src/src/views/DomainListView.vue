<script setup lang="ts">
// 域名解析配置页：增删改经后端 DomainDnsService 同步落库+缓存，配置即时生效
import { computed, h, onMounted, reactive, ref } from 'vue'
import {
  NCard, NDataTable, NForm, NFormItem, NInput, NButton, NSelect, NSwitch,
  NModal, NInputNumber, NAlert, NPopover, NTag, useDialog, useMessage
} from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { findDomains, saveDomain, deleteDomain } from '../api'
import type { DomainDns, PageData } from '../types'
import { DNS_TYPE_OPTIONS } from '../types'
import { formatTime } from '../utils/format'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const isSuper = localStorage.getItem('isSuper') === 'true'

const formData = reactive({ domain: '', needLog: null as boolean | null })
const tableData = ref<DomainDns[]>([])
//列头远程排序状态：空串表示未排序（走后端默认 LastUpdate DESC）
const sortState = reactive({ field: '', order: '' as '' | 'asc' | 'desc' })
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
const editForm = reactive<DomainDns>({
  SubDomainName: '',
  DnsType: 1,
  TargetAddr: '',
  TTL: 0,
  NeedLog: true
})

const dnsTypeOptions = DNS_TYPE_OPTIONS

//是否记录日志筛选下拉：null 表示全部
const needLogOptions = computed(() => [
  { label: t('common.yes'), value: true },
  { label: t('common.no'), value: false }
])

const columns = computed<DataTableColumns<DomainDns>>(() => [
  { title: t('domainList.colDomain'), key: 'SubDomainName', width: 240, ellipsis: { tooltip: true }, sorter: true },
  {
    title: t('domainList.colDnsType'),
    key: 'DnsType',
    width: 100,
    sorter: true,
    render: (row) => dnsTypeOptions.find((o) => o.value === row.DnsType)?.label || String(row.DnsType)
  },
  { title: t('domainList.colTarget'), key: 'TargetAddr', width: 240, ellipsis: { tooltip: true } },
  { title: t('domainList.colTTL'), key: 'TTL', width: 90 },
  {
    title: t('domainList.colNeedLog'),
    key: 'NeedLog',
    width: 100,
    sorter: true,
    render: (row) =>
      h(NTag, { type: row.NeedLog ? 'success' : 'default', size: 'small', bordered: false }, {
        default: () => (row.NeedLog ? t('common.yes') : t('common.no'))
      })
  },
  { title: t('domainList.colLastUpdate'), key: 'LastUpdate', width: 180, sorter: true, render: (row) => formatTime(row.LastUpdate) },
  {
    title: t('common.operation'),
    key: 'operations',
    width: 160,
    render: (row) =>
      h('div', { style: 'display:flex;gap:8px' }, [
        h(
          NButton,
          { size: 'small', onClick: () => openEdit(row), disabled: !isSuper },
          { default: () => t('domainList.edit') }
        ),
        h(
          NButton,
          { size: 'small', type: 'error', ghost: true, onClick: () => handleDelete(row), disabled: !isSuper },
          { default: () => t('domainList.delete') }
        )
      ])
  }
])

async function loadData() {
  try {
    const resp = await findDomains(pagination.page, pagination.pageSize, {
      domain: formData.domain.trim() || undefined,
      needLog: formData.needLog === null ? undefined : formData.needLog,
      sortField: sortState.field || undefined,
      sortOrder: sortState.order === 'asc' ? 'asc' : sortState.order === 'desc' ? 'desc' : undefined
    })
    if (resp.code === 0) {
      const pageData = resp.pageData as PageData<DomainDns>
      tableData.value = pageData.Data || []
      pagination.itemCount = pageData.TotalRows
    }
  } catch {
    /* ignore */
  }
}

//列头排序切换（远程排序）：三次点击为 升序 → 降序 → 取消，取消后回后端默认排序
function handleSorterChange(sorter: { columnKey?: string; order?: 'ascend' | 'descend' | false } | null) {
  if (!sorter || !sorter.columnKey || !sorter.order) {
    sortState.field = ''
    sortState.order = ''
  } else {
    sortState.field = sorter.columnKey
    sortState.order = sorter.order === 'ascend' ? 'asc' : 'desc'
  }
  pagination.page = 1
  loadData()
}

function handleSearch() {
  pagination.page = 1
  loadData()
}

function openAdd() {
  editIsAdd.value = true
  editForm.SubDomainName = ''
  editForm.DnsType = 1
  editForm.TargetAddr = ''
  //默认 TTL 为 0：解析器不缓存，配合随机子域名查询避免机房强制缓存漏打点
  editForm.TTL = 0
  editForm.NeedLog = true
  showModal.value = true
}

function openEdit(row: DomainDns) {
  editIsAdd.value = false
  editForm.SubDomainName = row.SubDomainName
  editForm.DnsType = row.DnsType
  editForm.TargetAddr = row.TargetAddr
  editForm.TTL = row.TTL
  editForm.NeedLog = row.NeedLog
  showModal.value = true
}

async function handleSave() {
  if (!editForm.SubDomainName.trim()) {
    message.warning(t('domainList.formDomainTips'))
    return
  }
  if (!editForm.TargetAddr.trim()) {
    message.warning(t('domainList.targetEmpty'))
    return
  }

  const resp = await saveDomain({ ...editForm, SubDomainName: editForm.SubDomainName.trim() })
  if (resp.code === 0) {
    message.success(t('domainList.saveSuccess'))
    showModal.value = false
    loadData()
  } else {
    message.error(`${t('domainList.saveFailed')}: ${resp.msg}`)
  }
}

function handleDelete(row: DomainDns) {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: `${t('domainList.delNotice1')}"${row.SubDomainName}"${t('domainList.delNotice2')}`,
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await deleteDomain(row.SubDomainName)
      if (resp.code === 0) {
        message.success(t('domainList.delSuccess'))
        loadData()
      } else {
        message.error(`${t('domainList.delFailed')}: ${resp.msg}`)
      }
    }
  })
}

onMounted(() => {
  loadData()
})
</script>

<template>
  <n-card :title="t('domainList.title')" class="page-card">
    <n-form inline :show-feedback="false">
      <n-form-item :label="t('domainList.domain')">
        <n-input v-model:value="formData.domain" :placeholder="t('domainList.domainTips')" clearable style="width: 240px" @keyup.enter="handleSearch" />
      </n-form-item>
      <n-form-item :label="t('domainList.needLog')">
        <n-select v-model:value="formData.needLog" :options="needLogOptions" :placeholder="t('domainList.needLogTips')" clearable style="width: 160px" />
      </n-form-item>
      <n-form-item>
        <n-button type="success" @click="handleSearch">{{ t('domainList.searchBtn') }}</n-button>
      </n-form-item>
      <n-form-item>
        <n-button type="primary" :disabled="!isSuper" @click="openAdd">{{ t('domainList.addBtn') }}</n-button>
      </n-form-item>
    </n-form>

    <n-data-table remote :columns="columns" :data="tableData" :pagination="pagination" :bordered="false" style="width: 100%" @update:sorter="handleSorterChange" />

    <!-- 新增/编辑弹窗 -->
    <!-- 遮罩不可点击关闭：避免输入一半误点遮罩导致数据丢失 -->
    <n-modal v-model:show="showModal" preset="card" :title="editIsAdd ? t('domainList.editTitleAdd') : t('domainList.editTitleEdit')" :mask-closable="false" style="width: 560px">
      <n-alert type="info" :show-icon="true" style="margin-bottom: 16px">{{ t('domainList.editNotice') }}</n-alert>

      <n-form label-placement="left" label-width="110">
        <n-form-item :label="t('domainList.formDomain')">
          <n-input v-model:value="editForm.SubDomainName" :placeholder="t('domainList.formDomainTips')" :disabled="!editIsAdd" />
        </n-form-item>
        <n-form-item :label="t('domainList.formDnsType')">
          <n-select v-model:value="editForm.DnsType" :options="dnsTypeOptions" />
        </n-form-item>
        <n-form-item :label="t('domainList.formTTL')">
          <n-input-number v-model:value="editForm.TTL" :min="0" :max="604800" style="width: 100%" :placeholder="t('domainList.formTTLTips')" />
          <!-- TTL 帮助：点击问号图标浮出单位/范围/0 值含义，比悬停提示更易发现和回看 -->
          <n-popover trigger="click" placement="top-end" :width="280">
            <template #trigger>
              <span class="help-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M11 18h2v-2h-2v2zm1-16C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8zm0-14c-2.21 0-4 1.79-4 4h2c0-1.1.9-2 2-2s2 .9 2 2c0 2-3 1.75-3 5h2c0-2.25 3-2.5 3-5 0-2.21-1.79-4-4-4z" />
                </svg>
              </span>
            </template>
            <div class="help-line">{{ t('domainList.ttlHelpUnit') }}</div>
            <div class="help-line">{{ t('domainList.ttlHelpRange') }}</div>
            <div class="help-line">{{ t('domainList.ttlHelpZero') }}</div>
            <div class="help-line">{{ t('domainList.ttlHelpForceCache') }}</div>
          </n-popover>
        </n-form-item>
        <n-form-item :label="t('domainList.formTarget')">
          <n-input v-model:value="editForm.TargetAddr" type="textarea" :rows="4" :placeholder="t('domainList.formTargetTips')" />
        </n-form-item>
        <n-form-item :label="t('domainList.formNeedLog')">
          <n-switch v-model:value="editForm.NeedLog" />
        </n-form-item>
      </n-form>

      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 12px">
          <n-button @click="showModal = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" @click="handleSave">{{ t('domainList.saveBtn') }}</n-button>
        </div>
      </template>
    </n-modal>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

/* TTL 帮助问号图标：悬停变主题绿，提示可点击 */
.help-icon {
  display: inline-flex;
  align-items: center;
  margin-left: 8px;
  color: #999;
  cursor: pointer;
  flex-shrink: 0;
  transition: color 0.2s;
}

.help-icon:hover {
  color: #18a058;
}

.help-icon svg {
  width: 16px;
  height: 16px;
  fill: currentColor;
}

.help-line {
  line-height: 1.7;
}

.help-line + .help-line {
  margin-top: 4px;
}
</style>
