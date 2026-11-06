<script setup lang="ts">
// 系统用户页（超管）
import { computed, h, onMounted, reactive, ref } from 'vue'
import { NCard, NDataTable, NForm, NFormItem, NInput, NButton, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { findSysUsers } from '../api'
import type { SysUser, PageData } from '../types'
import { formatTime } from '../utils/format'

const { t } = useI18n()

const formData = reactive({ keyWord: '' })
const tableData = ref<SysUser[]>([])
const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  onChange: (page: number) => {
    pagination.page = page
    loadData()
  }
})

const columns = computed<DataTableColumns<SysUser>>(() => [
  { title: t('sysUsers.colUserId'), key: 'UserId', width: 90 },
  { title: t('sysUsers.colUserName'), key: 'UserName', width: 160 },
  { title: t('sysUsers.colNickName'), key: 'NickName', width: 160 },
  {
    title: t('sysUsers.colStatus'),
    key: 'Status',
    width: 100,
    render: (row) =>
      h(NTag, { type: row.Status === 1 ? 'success' : 'error', size: 'small' }, { default: () => (row.Status === 1 ? t('sysUsers.statusEnabled') : t('sysUsers.statusDisabled')) })
  },
  {
    title: t('sysUsers.colSuperUser'),
    key: 'SuperUser',
    width: 100,
    render: (row) =>
      h(NTag, { type: row.SuperUser ? 'warning' : 'default', size: 'small' }, { default: () => (row.SuperUser ? t('common.yes') : t('common.no')) })
  },
  { title: t('sysUsers.colCreateTime'), key: 'CreateTime', width: 180, render: (row) => formatTime(row.CreateTime) },
  { title: t('sysUsers.colLastUpdate'), key: 'LastUpdate', width: 180, render: (row) => formatTime(row.LastUpdate) }
])


async function loadData() {
  const resp = await findSysUsers(pagination.page, pagination.pageSize, formData.keyWord.trim() || undefined)
  if (resp.code === 0) {
    const pageData = resp.pageData as PageData<SysUser>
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
  <n-card :title="t('sysUsers.title')" class="page-card">
    <n-form inline :show-feedback="false">
      <n-form-item :label="t('sysUsers.keyWord')">
        <n-input v-model:value="formData.keyWord" :placeholder="t('sysUsers.keyWordTips')" clearable style="width: 240px" @keyup.enter="handleSearch" />
      </n-form-item>
      <n-form-item>
        <n-button type="success" @click="handleSearch">{{ t('sysUsers.searchBtn') }}</n-button>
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
