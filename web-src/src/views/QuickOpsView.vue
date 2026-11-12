<script setup lang="ts">
// 快捷功能页：日志统计与一键清空 DNS/HTTP 日志（NS/上游/转发开关与 API 接口配置已移至系统设置页对应选项卡）
import { onMounted, ref } from 'vue'
import { NCard, NStatistic, NButton, NSpace, useDialog, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadDnsStats, clearDnsLogs, clearHttpLogs } from '../api'
import type { DnsStats } from '../types'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const isSuper = localStorage.getItem('isSuper') === 'true'

const stats = ref<DnsStats | null>(null)

async function refresh() {
  const resp = await loadDnsStats()
  if (resp.code === 0) {
    stats.value = resp as unknown as DnsStats
  }
}

function handleClearAll() {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: t('quickOps.clearNotice'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await clearDnsLogs()
      if (resp.code === 0) {
        message.success(t('quickOps.clearSuccess'))
        refresh()
      } else {
        message.error(resp.msg || t('common.failed'))
      }
    }
  })
}

//清空所有 HTTP 请求日志：与 DNS 清空同模式（二次确认 + 超管按钮禁用，后端 /api/http/logs/clear 同样超管拦截）
function handleClearHttpLogs() {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: t('quickOps.clearHttpNotice'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await clearHttpLogs()
      if (resp.code === 0) {
        message.success(t('quickOps.clearSuccess'))
      } else {
        message.error(resp.msg || t('common.failed'))
      }
    }
  })
}

onMounted(refresh)
</script>

<template>
  <n-card :title="t('quickOps.title')" class="page-card">
    <n-space size="large" vertical>
      <!-- 统计 -->
      <n-space :size="48">
        <n-statistic :label="t('quickOps.totalDnsLogs')">
          <n-number-animation :from="0" :to="stats?.CountDnsLog ?? 0" />
        </n-statistic>
        <n-statistic :label="t('quickOps.domainCount')">
          <n-number-animation :from="0" :to="stats?.DomainCount ?? 0" />
        </n-statistic>
      </n-space>

      <!-- 操作开关 -->
      <n-space align="center">
        <span>{{ t('quickOps.clearDnsLogs') }}</span>
        <n-button type="error" ghost :disabled="!isSuper" @click="handleClearAll">{{ t('quickOps.clearBtn') }}</n-button>
      </n-space>

      <!-- 清空所有 HTTP 请求日志 -->
      <n-space align="center">
        <span>{{ t('quickOps.clearHttpLogs') }}</span>
        <n-button type="error" ghost :disabled="!isSuper" @click="handleClearHttpLogs">{{ t('quickOps.clearBtn') }}</n-button>
      </n-space>
    </n-space>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}
</style>
