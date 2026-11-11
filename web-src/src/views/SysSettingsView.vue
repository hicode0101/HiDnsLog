<script setup lang="ts">
// 系统设置页：管理员全局配置集合，按选项卡分区（当前含「验证码」选项卡，后续设置项可加新选项卡）
// 验证码选项卡：登录页图形验证码开关 + 类型（数字+字母 / 中文拼音注音字体）+ 效果预览
import { onMounted, ref } from 'vue'
import { NCard, NTabs, NTabPane, NSwitch, NRadioGroup, NRadio, NButton, NAlert, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadCaptchaSettings, saveCaptchaSettings, loadCaptcha } from '../api'

const { t } = useI18n()
const message = useMessage()

const isSuper = localStorage.getItem('isSuper') === 'true'

//表单状态：进入页面读取当前生效配置
const captchaEnabled = ref(false)
const captchaType = ref('alpha')
const saving = ref(false)

//效果预览：按当前已保存配置生成（改动未保存时不随表单变化，保存后自动刷新）
const previewImage = ref('')

async function refresh() {
  const resp = await loadCaptchaSettings()
  if (resp.code === 0) {
    captchaEnabled.value = resp.CaptchaEnabled === true
    captchaType.value = resp.CaptchaType || 'alpha'
  } else {
    message.error(resp.msg || t('common.failed'))
  }
}

async function refreshPreview() {
  try {
    const resp = await loadCaptcha()
    if (resp.code === 0) {
      previewImage.value = resp.image || ''
    }
  } catch {
    //预览失败保持旧图，可点击重试
  }
}

async function handleSave() {
  saving.value = true
  try {
    const resp = await saveCaptchaSettings(captchaEnabled.value, captchaType.value)
    if (resp.code === 0) {
      message.success(t('sysSettings.saveSuccess'))
      refreshPreview()
    } else {
      message.error(resp.msg || t('common.failed'))
    }
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await refresh()
  refreshPreview()
})
</script>

<template>
  <n-card :title="t('sysSettings.title')" class="page-card">
    <n-tabs type="line" animated :default-value="'captcha'">
      <!-- 验证码选项卡：登录页图形验证码相关配置 -->
      <n-tab-pane name="captcha" :tab="t('sysSettings.tabCaptcha')">
        <n-alert type="info" :show-icon="true" style="margin-bottom: 20px">{{ t('sysSettings.captchaNotice') }}</n-alert>

        <div class="cfg-item">
          <div class="cfg-head">
            <span class="cfg-label">{{ t('sysSettings.captchaSwitch') }}</span>
            <n-switch v-model:value="captchaEnabled" :disabled="!isSuper" />
          </div>
          <p class="cfg-tips">{{ t('sysSettings.captchaSwitchTips') }}</p>
        </div>

        <div class="cfg-item">
          <div class="cfg-head">
            <span class="cfg-label">{{ t('sysSettings.captchaType') }}</span>
            <n-radio-group v-model:value="captchaType" :disabled="!isSuper" name="captchaType">
              <n-radio value="alpha">{{ t('sysSettings.captchaTypeAlpha') }}</n-radio>
              <n-radio value="chinese">{{ t('sysSettings.captchaTypeChinese') }}</n-radio>
            </n-radio-group>
          </div>
          <p class="cfg-tips">{{ t('sysSettings.captchaTypeTips') }}</p>
        </div>

        <div class="cfg-item">
          <div class="cfg-head">
            <span class="cfg-label">{{ t('sysSettings.captchaPreview') }}</span>
            <n-button quaternary type="primary" size="small" @click="refreshPreview">{{ t('sysSettings.captchaPreviewRefresh') }}</n-button>
          </div>
          <div class="preview-row">
            <img v-if="previewImage" :src="previewImage" class="preview-img" alt="captcha preview" />
            <span v-else class="preview-img preview-loading" @click="refreshPreview">{{ t('common.loading') }}</span>
          </div>
          <p class="cfg-tips">{{ t('sysSettings.captchaPreviewTips') }}</p>
        </div>

        <n-button type="primary" :loading="saving" :disabled="!isSuper" @click="handleSave">{{ t('sysSettings.saveBtn') }}</n-button>
      </n-tab-pane>
    </n-tabs>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

.cfg-item {
  margin-bottom: 28px;
  max-width: 720px;
}

.cfg-head {
  display: flex;
  align-items: center;
  gap: 16px;
}

.cfg-label {
  font-weight: 600;
  font-size: 14px;
  color: #333;
  min-width: 96px;
}

.cfg-tips {
  color: #999;
  font-size: 12px;
  margin: 8px 0 0;
}

/* 预览图与登录页同款尺寸比例 */
.preview-row {
  margin-top: 4px;
}

.preview-img {
  height: 52px;
  border-radius: 4px;
  border: 1px solid #e5e7eb;
}

.preview-loading {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0 16px;
  color: #999;
  font-size: 12px;
  cursor: pointer;
}
</style>
