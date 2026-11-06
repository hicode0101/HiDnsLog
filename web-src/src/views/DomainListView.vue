<script setup lang="ts">
// 域名解析配置页：增删改经后端 DomainDnsService 同步落库+缓存，配置即时生效
import { computed, h, onMounted, reactive, ref } from 'vue'
import {
  NCard, NDataTable, NForm, NFormItem, NInput, NButton, NSelect, NSwitch,
  NModal, NInputNumber, NAlert, useDialog, useMessage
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

const formData = reactive({ domain: '' })
const tableData = ref<DomainDns[]>([])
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
  TTL: 600,
  NeedLog: true
})

const dnsTypeOptions = DNS_TYPE_OPTIONS

const columns = computed<DataTableColumns<DomainDns>>(() => [
  { title: t('domainList.colDomain'), key: 'SubDomainName', width: 240, ellipsis: { tooltip: true } },
  {
    title: t('domainList.colDnsType'),
    key: 'DnsType',
    width: 100,
    render: (row) => dnsTypeOptions.find((o) => o.value === row.DnsType)?.label || String(row.DnsType)
  },
  { title: t('domainList.colTarget'), key: 'TargetAddr', width: 240, ellipsis: { tooltip: true } },
  { title: t('domainList.colTTL'), key: 'TTL', width: 90 },
  {
    title: t('domainList.colNeedLog'),
    key: 'NeedLog',
    width: 100,
    render: (row) => (row.NeedLog ? t('common.yes') : t('common.no'))
  },
  { title: t('domainList.colLastUpdate'), key: 'LastUpdate', width: 180, render: (row) => formatTime(row.LastUpdate) },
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
    const resp = await findDomains(pagination.page, pagination.pageSize, formData.domain.trim() || undefined)
    if (resp.code === 0) {
      const pageData = resp.pageData as PageData<DomainDns>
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
  editForm.SubDomainName = ''
  editForm.DnsType = 1
  editForm.TargetAddr = ''
  editForm.TTL = 600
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
      <n-form-item>
        <n-button type="success" @click="handleSearch">{{ t('domainList.searchBtn') }}</n-button>
      </n-form-item>
      <n-form-item>
        <n-button type="primary" :disabled="!isSuper" @click="openAdd">{{ t('domainList.addBtn') }}</n-button>
      </n-form-item>
    </n-form>

    <n-data-table remote :columns="columns" :data="tableData" :pagination="pagination" :bordered="false" style="width: 100%" />

    <!-- 新增/编辑弹窗 -->
    <n-modal v-model:show="showModal" preset="card" :title="editIsAdd ? t('domainList.editTitleAdd') : t('domainList.editTitleEdit')" style="width: 560px">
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
</style>
