<script setup lang="ts">
// 修改密码页
import { ref } from 'vue'
import { NCard, NForm, NFormItem, NInput, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { changePwd, loadSysInfo } from '../api'
import { useMessage } from 'naive-ui'

const { t } = useI18n()
const message = useMessage()

const userName = ref('-')
const currPassword = ref('')
const newPassword = ref('')
const rePassword = ref('')
const submitting = ref(false)

loadSysInfo().then((resp) => {
  if (resp.code === 0 && resp.UserName) {
    userName.value = resp.UserName
  }
})

async function handleSubmit() {
  if (!currPassword.value) {
    message.warning(t('changePwd.currPwdTips'))
    return
  }
  if (!newPassword.value) {
    message.warning(t('changePwd.newPwdTips'))
    return
  }
  if (newPassword.value !== rePassword.value) {
    message.warning(t('changePwd.notMatch'))
    return
  }

  submitting.value = true
  try {
    const resp = await changePwd(currPassword.value, newPassword.value)
    if (resp.code === 0) {
      message.success(t('changePwd.success'))
      currPassword.value = ''
      newPassword.value = ''
      rePassword.value = ''
    } else {
      message.error(`${t('changePwd.failed')}: ${resp.msg}`)
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-card :title="t('changePwd.title')" class="page-card" style="max-width: 560px">
    <n-form label-placement="left" label-width="130">
      <n-form-item :label="t('changePwd.username')">
        <n-input :value="userName" disabled />
      </n-form-item>
      <n-form-item :label="t('changePwd.currPwd')">
        <n-input v-model:value="currPassword" type="password" show-password-on="click" :placeholder="t('changePwd.currPwdTips')" />
      </n-form-item>
      <n-form-item :label="t('changePwd.newPwd')">
        <n-input v-model:value="newPassword" type="password" show-password-on="click" :placeholder="t('changePwd.newPwdTips')" />
      </n-form-item>
      <n-form-item :label="t('changePwd.rePwd')">
        <n-input v-model:value="rePassword" type="password" show-password-on="click" :placeholder="t('changePwd.rePwdTips')" @keyup.enter="handleSubmit" />
      </n-form-item>
    </n-form>

    <div style="display: flex; justify-content: flex-end">
      <n-button type="primary" :loading="submitting" @click="handleSubmit">{{ t('changePwd.btn') }}</n-button>
    </div>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}
</style>
