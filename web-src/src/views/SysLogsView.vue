<script setup lang="ts">
// 系统日志页（超管）
import { computed, h, onMounted, reactive, ref } from 'vue'
import { NCard, NDataTable, NForm, NFormItem, NInput, NButton, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { findSysLogs } from '../api'
import type { SysLog, PageData } from '../types'
import { formatTime } from '../utils/format'

const { t } = useI18n()

const formData = reactive({ keyWord: '' })
const tableData = ref<SysLog[]>([])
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

const logTypeNames: Record<number, string> = {
  0: 'sysLogs.logType0',
  1: 'sysLogs.logType1',
  2: 'sysLogs.logType2',
  3: 'sysLogs.logType3'
}

const columns = computed<DataTableColumns<SysLog>>(() => [
  { title: t('sysLogs.colLogId'), key: 'LogId', width: 90 },
  { title: t('sysLogs.colUserName'), key: 'UserName', width: 140 },
  {
    title: t('sysLogs.colLogType'),
    key: 'LogType',
    width: 110,
    render: (row) =>
      h(NTag, { size: 'small', bordered: false, type: row.LogType === 3 ? 'error' : 'info' }, { default: () => t(logTypeNames[row.LogType] || 'common.unknown') })
  },
  { title: t('sysLogs.colLogDesc'), key: 'LogDesc', ellipsis: { tooltip: true } },
  { title: t('sysLogs.colIpAddr'), key: 'IpAddr', width: 150 },
  { title: t('sysLogs.colLogTime'), key: 'LogTime', width: 180, render: (row) => formatTime(row.LogTime) }
])


async function loadData() {
  const resp = await findSysLogs(pagination.page, pagination.pageSize, formData.keyWord.trim() || undefined)
  if (resp.code === 0) {
    const pageData = resp.pageData as PageData<SysLog>
    tableData.value = pageData.Data || []
    pagination.itemCount = pageData.TotalRows
  }
}

function handleSearch() {
  pagination.page = 1
  loadData()
}

onMounted(loadData)
</script>

<template>
  <n-card :title="t('sysLogs.title')" class="page-card">
    <n-form inline :show-feedback="false">
      <n-form-item :label="t('sysLogs.keyWord')">
        <n-input v-model:value="formData.keyWord" :placeholder="t('sysLogs.keyWordTips')" clearable style="width: 240px" @keyup.enter="handleSearch" />
      </n-form-item>
      <n-form-item>
        <n-button type="success" @click="handleSearch">{{ t('sysLogs.searchBtn') }}</n-button>
      </n-form-item>
    </n-form>

    <n-data-table remote :columns="columns" :data="tableData" :pagination="pagination" :bordered="false" style="width: 100%" />
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}
</style>
