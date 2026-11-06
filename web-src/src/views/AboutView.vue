<script setup lang="ts">
// 关于页
import { computed, onMounted, ref } from 'vue'
import { NCard, NList, NListItem, NSelect, NTag } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadSysInfo } from '../api'
import { getLangSetting, switchLang } from '../i18n'

const { t } = useI18n()

const version = ref('-')
// 当前浏览器语言（原始值，仅展示）
const browserLang = navigator.language || '-'
// 当前界面语言设置：auto / zh-CN / en-US
const uiLang = ref<string>(getLangSetting())

// 语言选项：跟随浏览器 + 两种支持语言（语言名按惯例固定显示原生写法）
const langOptions = computed(() => [
  { label: t('about.langAuto'), value: 'auto' },
  { label: 'English', value: 'en-US' },
  { label: '简体中文', value: 'zh-CN' }
])

function handleLangChange(value: string) {
  uiLang.value = value
  switchLang(value)
}

onMounted(async () => {
  try {
    const resp = await loadSysInfo()
    if (resp.code === 0) {
      version.value = resp.ApiServerVersion || '-'
    }
  } catch {
    /* ignore */
  }
})
</script>

<template>
  <n-card :title="t('about.title')" class="page-card">
    <div class="brand-logo" style="font-size: 36px; margin-bottom: 16px">
      Hi<span class="dns">Dns</span><span class="log">Log</span>
    </div>

    <p class="desc">{{ t('about.desc') }}</p>

    <n-list bordered>
      <n-list-item>
        <span class="label">{{ t('about.version') }}:</span>
        <n-tag type="success" size="small">{{ version }}</n-tag>
      </n-list-item>
      <n-list-item>
        <div class="row">
          <span class="label">{{ t('about.browserLang') }}:</span>
          <n-tag size="small">{{ browserLang }}</n-tag>
          <span class="hint">{{ t('about.langAutoTip') }}</span>
        </div>
      </n-list-item>
      <n-list-item>
        <div class="row">
          <span class="label">{{ t('about.uiLang') }}:</span>
          <n-select
            :value="uiLang"
            :options="langOptions"
            size="small"
            style="width: 200px"
            @update:value="handleLangChange"
          />
          <span class="hint">{{ t('about.langChangeTip') }}</span>
        </div>
      </n-list-item>
    </n-list>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

.desc {
  color: #555;
  margin-bottom: 16px;
  line-height: 1.7;
}

.label {
  font-weight: 600;
  margin-right: 8px;
  flex-shrink: 0;
}

.row {
  display: flex;
  align-items: center;
}

.hint {
  color: #999;
  font-size: 12px;
  margin-left: 12px;
}
</style>
