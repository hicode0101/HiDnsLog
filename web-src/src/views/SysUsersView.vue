<script setup lang="ts">
// 系统用户页（超管）：添加/编辑/删除/禁用启用。
// 约束：超级用户全局仅一个——新增一律普通管理员，唯一超控行不可编辑/删除/禁用；
// 被禁用用户无法登录，且已有会话经后端拦截立即失效
import { computed, h, onMounted, reactive, ref } from 'vue'
import { NCard, NDataTable, NForm, NFormItem, NInput, NButton, NTag, NModal, useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { findSysUsers, saveSysUser, deleteSysUser, changeSysUserStatus } from '../api'
import type { SysUser, PageData } from '../types'
import { formatTime } from '../utils/format'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const isSuper = localStorage.getItem('isSuper') === 'true'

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

//编辑弹窗
const showModal = ref(false)
const editIsAdd = ref(true)
const editForm = reactive({
  UserId: 0,
  UserName: '',
  NickName: '',
  PassWord: ''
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
  { title: t('sysUsers.colLastUpdate'), key: 'LastUpdate', width: 180, render: (row) => formatTime(row.LastUpdate) },
  {
    title: t('common.operation'),
    key: 'operations',
    width: 220,
    render: (row) =>
      h('div', { style: 'display:flex;gap:8px' }, [
        h(
          NButton,
          { size: 'small', onClick: () => openEdit(row), disabled: !isSuper || row.SuperUser },
          { default: () => t('sysUsers.editBtn') }
        ),
        h(
          NButton,
          {
            size: 'small',
            type: row.Status === 1 ? 'warning' : 'success',
            ghost: true,
            onClick: () => handleChangeStatus(row),
            disabled: !isSuper || row.SuperUser
          },
          { default: () => (row.Status === 1 ? t('sysUsers.disableBtn') : t('sysUsers.enableBtn')) }
        ),
        h(
          NButton,
          { size: 'small', type: 'error', ghost: true, onClick: () => handleDelete(row), disabled: !isSuper || row.SuperUser },
          { default: () => t('sysUsers.deleteBtn') }
        )
      ])
  }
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

function openAdd() {
  editIsAdd.value = true
  editForm.UserId = 0
  editForm.UserName = ''
  editForm.NickName = ''
  editForm.PassWord = ''
  showModal.value = true
}

function openEdit(row: SysUser) {
  editIsAdd.value = false
  editForm.UserId = row.UserId
  editForm.UserName = row.UserName
  editForm.NickName = row.NickName
  editForm.PassWord = ''
  showModal.value = true
}

async function handleSave() {
  if (!editForm.UserName.trim()) {
    message.warning(t('sysUsers.userNameEmpty'))
    return
  }
  if (!editForm.NickName.trim()) {
    message.warning(t('sysUsers.nickNameEmpty'))
    return
  }
  //新增时密码必填；编辑时留空表示不修改
  if (editIsAdd.value && !editForm.PassWord) {
    message.warning(t('sysUsers.passEmpty'))
    return
  }

  const resp = await saveSysUser({
    UserId: editForm.UserId,
    UserName: editForm.UserName.trim(),
    NickName: editForm.NickName.trim(),
    PassWord: editForm.PassWord || undefined
  })
  if (resp.code === 0) {
    message.success(t('sysUsers.saveSuccess'))
    showModal.value = false
    loadData()
  } else {
    message.error(`${t('sysUsers.saveFailed')}: ${resp.msg}`)
  }
}

function handleDelete(row: SysUser) {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: `${t('sysUsers.delNotice1')}"${row.UserName}"${t('sysUsers.delNotice2')}`,
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await deleteSysUser(row.UserId)
      if (resp.code === 0) {
        message.success(t('sysUsers.delSuccess'))
        loadData()
      } else {
        message.error(`${t('sysUsers.delFailed')}: ${resp.msg}`)
      }
    }
  })
}

//禁用前二次确认（禁用后该用户无法登录、会话立即失效）；启用无破坏性，直接执行
function handleChangeStatus(row: SysUser) {
  if (row.Status === 1) {
    dialog.warning({
      maskClosable: false,
      title: t('common.tips'),
      content: `${t('sysUsers.disableNotice1')}"${row.UserName}"${t('sysUsers.disableNotice2')}`,
      positiveText: t('common.confirm'),
      negativeText: t('common.cancel'),
      onPositiveClick: async () => {
        await doChangeStatus(row, 0)
      }
    })
    return
  }

  doChangeStatus(row, 1)
}

async function doChangeStatus(row: SysUser, status: number) {
  const resp = await changeSysUserStatus(row.UserId, status)
  if (resp.code === 0) {
    message.success(t('sysUsers.statusSuccess'))
    loadData()
  } else {
    message.error(`${t('sysUsers.statusFailed')}: ${resp.msg}`)
  }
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
      <n-form-item>
        <n-button type="primary" :disabled="!isSuper" @click="openAdd">{{ t('sysUsers.addBtn') }}</n-button>
      </n-form-item>
    </n-form>

    <n-data-table remote :columns="columns" :data="tableData" :pagination="pagination" :bordered="false" style="width: 100%" />

    <!-- 新增/编辑弹窗：遮罩不可点击关闭，避免输入一半误操作丢失数据 -->
    <n-modal v-model:show="showModal" preset="card" :title="editIsAdd ? t('sysUsers.editTitleAdd') : t('sysUsers.editTitleEdit')" :mask-closable="false" style="width: 480px">
      <n-form label-placement="left" label-width="110">
        <n-form-item :label="t('sysUsers.formUserName')">
          <n-input v-model:value="editForm.UserName" :placeholder="t('sysUsers.formUserNameTips')" />
        </n-form-item>
        <n-form-item :label="t('sysUsers.formNickName')">
          <n-input v-model:value="editForm.NickName" :placeholder="t('sysUsers.formNickNameTips')" />
        </n-form-item>
        <n-form-item :label="t('sysUsers.formPassword')">
          <n-input
            v-model:value="editForm.PassWord"
            type="password"
            show-password-on="click"
            :placeholder="editIsAdd ? t('sysUsers.formPasswordAddTips') : t('sysUsers.formPasswordEditTips')"
          />
        </n-form-item>
      </n-form>
      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 12px">
          <n-button @click="showModal = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" @click="handleSave">{{ t('sysUsers.saveBtn') }}</n-button>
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
