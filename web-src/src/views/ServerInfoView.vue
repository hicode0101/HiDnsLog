<script setup lang="ts">
// 服务器信息页
import { onMounted, ref } from 'vue'
import { NCard, NButton, NProgress, NStatistic, NSpace, NSpin, NDescriptions, NDescriptionsItem } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadServerInfo } from '../api'
import type { ServerInfo } from '../types'

const { t } = useI18n()

const info = ref<ServerInfo | null>(null)
const loading = ref(false)

async function refresh() {
  loading.value = true
  try {
    const resp = await loadServerInfo()
    if (resp.code === 0) {
      info.value = resp.serverInfo as ServerInfo
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  refresh()
})
</script>

<template>
  <n-card :title="t('serverInfo.title')" class="page-card">
    <template #header-extra>
      <n-button type="success" size="small" :loading="loading" @click="refresh">{{ t('serverInfo.refresh') }}</n-button>
    </template>

    <n-spin :show="loading">
      <n-space :size="48" vertical>
        <n-space :size="80" align="center">
          <n-statistic class="stat-item" :label="t('serverInfo.cpuUsage')">
            <n-progress type="circle" :stroke-width="8" :percentage="info?.CPUUsage ?? 0" />
          </n-statistic>
          <n-statistic class="stat-item" :label="t('serverInfo.memUsage')">
            <n-progress type="circle" :stroke-width="8" :percentage="info?.MemUsage ?? 0" />
          </n-statistic>
          <n-statistic class="stat-item" :label="t('serverInfo.diskUsage')">
            <n-progress type="circle" :stroke-width="8" :percentage="info?.DiskUsage ?? 0" />
          </n-statistic>
          <n-statistic class="stat-item" :label="t('serverInfo.swapUsage')">
            <n-progress type="circle" :stroke-width="8" :percentage="info?.SwapUsage ?? 0" />
          </n-statistic>
        </n-space>

        <n-descriptions bordered :column="2" label-placement="left" size="small">
          <n-descriptions-item :label="t('serverInfo.cpuName')">{{ info?.CPUName || '-' }}</n-descriptions-item>
          <n-descriptions-item :label="t('serverInfo.cpuCore')">{{ info?.CPUCore ?? '-' }}</n-descriptions-item>
          <n-descriptions-item :label="t('serverInfo.memUsed')">{{ info?.MemUsed || '-' }} / {{ info?.MemTotal || '-' }}</n-descriptions-item>
          <n-descriptions-item :label="t('serverInfo.swapUsed')">{{ info?.SwapUsed || '-' }} / {{ info?.SwapTotal || '-' }}</n-descriptions-item>
          <n-descriptions-item :label="t('serverInfo.diskUsed')">{{ info?.DiskUsed || '-' }} / {{ info?.DiskTotal || '-' }}</n-descriptions-item>
          <n-descriptions-item :label="t('serverInfo.currentTime')">{{ info?.CurrentTime || '-' }}</n-descriptions-item>
        </n-descriptions>
      </n-space>
    </n-spin>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

/* 统计项纵向排列并水平居中，使标签文字位于圆环正上方 */
.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-item :deep(.n-statistic__label) {
  text-align: center;
}
</style>
