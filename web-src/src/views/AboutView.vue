<script setup lang="ts">
// 关于页
import { onMounted, ref } from 'vue'
import { NCard, NList, NListItem, NTag } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadSysInfo } from '../api'

const { t } = useI18n()

const backendVersion = ref('-')

onMounted(async () => {
  try {
    const resp = await loadSysInfo()
    if (resp.code === 0) {
      backendVersion.value = resp.ApiServerVersion || '-'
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
        <span class="label">{{ t('about.backendVer') }}:</span>
        <n-tag type="success" size="small">{{ backendVersion }}</n-tag>
      </n-list-item>
      <n-list-item>
        <span class="label">{{ t('about.frontendVer') }}:</span>
        <n-tag type="success" size="small">v2.0.0</n-tag>
      </n-list-item>
      <n-list-item>
        <span class="label">{{ t('about.stack') }}:</span>
        <n-tag size="small" style="margin-right: 6px">Go / Gin</n-tag>
        <n-tag size="small" style="margin-right: 6px">GORM + SQLite</n-tag>
        <n-tag size="small" style="margin-right: 6px">go-cache</n-tag>
        <n-tag size="small" style="margin-right: 6px">Vue 3</n-tag>
        <n-tag size="small" style="margin-right: 6px">Naive UI</n-tag>
        <n-tag size="small" style="margin-right: 6px">WebSocket</n-tag>
      </n-list-item>
    </n-list>

    <h3 style="margin: 20px 0 8px">{{ t('about.features') }}</h3>
    <n-list hoverable clickable>
      <n-list-item>{{ t('about.feature1') }}</n-list-item>
      <n-list-item>{{ t('about.feature2') }}</n-list-item>
      <n-list-item>{{ t('about.feature3') }}</n-list-item>
      <n-list-item>{{ t('about.feature4') }}</n-list-item>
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
}
</style>
