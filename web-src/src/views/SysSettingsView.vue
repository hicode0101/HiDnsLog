<script setup lang="ts">
// 系统设置页：管理员全局配置集合，按选项卡分区（常规：数据库信息只读展示；验证码：登录验证码配置）
import { onMounted, ref, watch } from 'vue'
import { NCard, NTabs, NTabPane, NSwitch, NRadioGroup, NRadio, NButton, NAlert, NTag, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadCaptchaSettings, saveCaptchaSettings, previewCaptcha, loadDbInfo } from '../api'

const { t } = useI18n()
const message = useMessage()

const isSuper = localStorage.getItem('isSuper') === 'true'

//表单状态：进入页面读取当前生效配置
const captchaEnabled = ref(false)
const captchaType = ref('alpha')
const saving = ref(false)

//效果预览：跟随表单当前选择的验证码类型实时生成（保存设置后才对登录页生效）
const previewImage = ref('')

//数据库连接信息（只读，常规选项卡展示）
const dbType = ref('sqlite')
const dbTarget = ref('')

async function refresh() {
  const resp = await loadCaptchaSettings()
  if (resp.code === 0) {
    captchaEnabled.value = resp.CaptchaEnabled === true
    captchaType.value = resp.CaptchaType || 'alpha'
  } else {
    message.error(resp.msg || t('common.failed'))
  }
}

async function refreshDbInfo() {
  try {
    const resp = await loadDbInfo()
    if (resp.code === 0) {
      dbType.value = resp.DbType || 'sqlite'
      dbTarget.value = resp.DbTarget || ''
    }
  } catch {
    //展示性信息，失败静默
  }
}

async function refreshPreview() {
  try {
    const resp = await previewCaptcha(captchaType.value)
    if (resp.code === 0) {
      previewImage.value = resp.image || ''
    }
  } catch {
    //预览失败保持旧图，可点击重试
  }
}

//切换验证码类型时立即刷新效果图（仅预览，需保存设置才真正生效）
watch(captchaType, () => {
  refreshPreview()
})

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
  refreshDbInfo()
  await refresh()
  refreshPreview()
})
</script>

<template>
  <n-card :title="t('sysSettings.title')" class="page-card">
    <n-tabs type="line" animated default-value="general">
      <!-- 常规选项卡：数据库等基础信息（只读） -->
      <n-tab-pane name="general" :tab="t('sysSettings.tabGeneral')">
        <div class="cfg-item">
          <div class="cfg-head">
            <span class="cfg-label">{{ t('sysSettings.dbType') }}</span>
            <n-tag type="info" size="small">{{ dbType }}</n-tag>
          </div>
          <p class="cfg-tips">{{ t('sysSettings.dbTypeTips') }}</p>
        </div>

        <div class="cfg-item">
          <div class="cfg-head">
            <span class="cfg-label">{{ t('sysSettings.dbTarget') }}</span>
          </div>
          <p class="db-target">{{ dbTarget || '-' }}</p>
        </div>
      </n-tab-pane>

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

/* 数据库连接目标：等宽字体便于核对 DSN / 文件路径 */
.db-target {
  background: #f6f8fa;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 10px 14px;
  font-family: Consolas, Monaco, 'Courier New', monospace;
  font-size: 13px;
  color: #333;
  word-break: break-all;
  margin: 4px 0 0;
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
