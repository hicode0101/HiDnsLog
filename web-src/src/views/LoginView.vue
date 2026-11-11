<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { NCard, NForm, NFormItem, NInput, NButton, NSelect, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { login, loadAuthConfig, loadCaptcha } from '../api'
import { SUPPORTED_LANGS, switchLang } from '../i18n'

const { t, locale } = useI18n()
const router = useRouter()
const message = useMessage()

const userName = ref('')
const passWord = ref('')
const submitting = ref(false)

//图形验证码：是否开启与类型由后端配置实时决定（管理员功能→系统设置→验证码）
const captchaEnabled = ref(false)
const captchaType = ref('alpha')
const captchaId = ref('')
const captchaImage = ref('')
const captchaCode = ref('')

const langOptions = SUPPORTED_LANGS.map((l) => ({ label: l.label, value: l.value }))

//获取登录页配置：开启验证码时立即拉取一道验证码
onMounted(async () => {
  try {
    const resp = await loadAuthConfig()
    if (resp.code === 0) {
      captchaEnabled.value = resp.CaptchaEnabled === true
      captchaType.value = resp.CaptchaType || 'alpha'
      if (captchaEnabled.value) {
        refreshCaptcha()
      }
    }
  } catch {
    //配置获取失败按无验证码处理，登录接口仍会把关
  }
})

//获取一道新验证码：旧验证码已被消费或过期后也靠它刷新
async function refreshCaptcha() {
  captchaCode.value = ''
  try {
    const resp = await loadCaptcha()
    if (resp.code === 0) {
      captchaId.value = resp.captchaId || ''
      captchaImage.value = resp.image || ''
    }
  } catch {
    //图片加载失败时保留空图，用户可点击重试
  }
}

async function handleLogin() {
  if (!userName.value.trim()) {
    message.warning(t('login.usernameTips'))
    return
  }
  if (!passWord.value) {
    message.warning(t('login.passwordTips'))
    return
  }
  if (captchaEnabled.value && !captchaCode.value.trim()) {
    message.warning(t('login.captchaRequired'))
    return
  }

  submitting.value = true
  try {
    const resp = await login(userName.value.trim(), passWord.value, captchaId.value, captchaCode.value.trim())
    if (resp.code === 0) {
      router.push('/dnslogs')
    } else if (resp.code === 3) {
      //账号锁定中：展示剩余等待分钟数
      const minutes = resp.leftMilsec ? Math.max(1, Math.ceil(resp.leftMilsec / 60000)) : 0
      message.error(minutes > 0 ? t('login.lockedTips', { n: minutes }) : t('login.locked'))
    } else if (resp.code === 2) {
      //账号被禁用（密码正确但 Status=0）
      message.error(t('login.disabled'))
    } else if (resp.code === 4) {
      //验证码错误或已过期：刷新验证码重新输入
      message.error(t('login.captchaError'))
      refreshCaptcha()
    } else if (typeof resp.leftTime === 'number' && resp.leftTime > 0) {
      //未锁定：提示剩余可尝试次数（连续失败 10 次锁定 1 小时）
      message.error(t('login.leftTips', { n: resp.leftTime }))
      if (captchaEnabled.value) refreshCaptcha()
    } else {
      message.error(t('login.failed'))
      if (captchaEnabled.value) refreshCaptcha()
    }
  } catch {
    message.error(t('login.failed'))
    if (captchaEnabled.value) refreshCaptcha()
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

        <!-- 图形验证码：点击图片换一张；中文模式图中为带拼音标注的汉字 -->
        <template v-if="captchaEnabled">
          <div class="field-label" style="margin-top: 14px">{{ t('login.captcha') }}:</div>
          <div class="captcha-row">
            <n-input
              v-model:value="captchaCode"
              :placeholder="captchaType === 'chinese' ? t('login.captchaChineseTips') : t('login.captchaTips')"
              maxlength="16"
            />
            <img
              v-if="captchaImage"
              :src="captchaImage"
              class="captcha-img"
              :title="t('login.captchaRefresh')"
              alt="captcha"
              @click="refreshCaptcha"
            />
            <span v-else class="captcha-img captcha-loading" @click="refreshCaptcha">{{ t('common.loading') }}</span>
          </div>
        </template>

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

.captcha-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

/* 验证码图片：固定高度对齐输入框，点击可刷新 */
.captcha-img {
  height: 42px;
  flex-shrink: 0;
  border-radius: 4px;
  border: 1px solid #e5e7eb;
  cursor: pointer;
}

.captcha-loading {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0 12px;
  color: #999;
  font-size: 12px;
  white-space: nowrap;
}
</style>
