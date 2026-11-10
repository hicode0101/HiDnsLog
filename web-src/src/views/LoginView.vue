<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { NCard, NForm, NFormItem, NInput, NButton, NSelect, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { login } from '../api'
import { SUPPORTED_LANGS, switchLang } from '../i18n'

const { t, locale } = useI18n()
const router = useRouter()
const message = useMessage()

const userName = ref('')
const passWord = ref('')
const submitting = ref(false)

const langOptions = SUPPORTED_LANGS.map((l) => ({ label: l.label, value: l.value }))

async function handleLogin() {
  if (!userName.value.trim()) {
    message.warning(t('login.usernameTips'))
    return
  }
  if (!passWord.value) {
    message.warning(t('login.passwordTips'))
    return
  }

  submitting.value = true
  try {
    const resp = await login(userName.value.trim(), passWord.value)
    if (resp.code === 0) {
      router.push('/dnslogs')
    } else if (resp.code === 3) {
      //账号锁定中：展示剩余等待分钟数
      const minutes = resp.leftMilsec ? Math.max(1, Math.ceil(resp.leftMilsec / 60000)) : 0
      message.error(minutes > 0 ? t('login.lockedTips', { n: minutes }) : t('login.locked'))
    } else if (resp.code === 2) {
      //账号被禁用（密码正确但 Status=0）
      message.error(t('login.disabled'))
    } else if (typeof resp.leftTime === 'number' && resp.leftTime > 0) {
      //未锁定：提示剩余可尝试次数（连续失败 10 次锁定 1 小时）
      message.error(t('login.leftTips', { n: resp.leftTime }))
    } else {
      message.error(t('login.failed'))
    }
  } catch {
    message.error(t('login.failed'))
  } finally {
    submitting.value = false
  }
}

function handleLangChange(value: string) {
  switchLang(value)
}
</script>

<template>
  <div class="login-page">
    <n-card class="login-card" :bordered="false">
      <div class="brand-logo large" style="text-align: center">
        Hi<span class="dns">Dns</span><span class="log">Log</span>
      </div>

      <h2 class="login-title">{{ t('login.title') }}</h2>

      <n-form @keyup.enter="handleLogin">
        <div class="field-label">{{ t('login.username') }}:</div>
        <n-input v-model:value="userName" :placeholder="t('login.usernameTips')" />

        <div class="field-label" style="margin-top: 14px">{{ t('login.password') }}:</div>
        <n-input v-model:value="passWord" type="password" show-password-on="click" :placeholder="t('login.passwordTips')" />

        <n-button type="primary" size="large" block style="margin-top: 20px" :loading="submitting" @click="handleLogin">
          {{ t('login.btn') }}
        </n-button>
      </n-form>

      <div class="login-lang">
        <span class="lang-label">{{ t('login.langLabel') }}:</span>
        <n-select :value="locale" :options="langOptions" size="small" style="width: 140px" @update:value="handleLangChange" />
      </div>
    </n-card>
  </div>
</template>

<style scoped>
.field-label {
  font-weight: 700;
  color: #333;
  margin-bottom: 8px;
  font-size: 14px;
}
</style>
