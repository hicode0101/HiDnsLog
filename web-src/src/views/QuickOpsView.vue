<script setup lang="ts">
// 快捷功能页：日志统计、清空日志、转发开关、调试开关（后两项超管）
import { onMounted, ref } from 'vue'
import { NCard, NStatistic, NButton, NSwitch, NSpace, NList, NListItem, NTag, useDialog, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadDnsStats, clearDnsLogs, changeDnsForward, changeDebugLog } from '../api'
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

async function handleForwardChange(value: boolean) {
  const resp = await changeDnsForward(value)
  if (resp.code === 0) {
    message.success(t('common.success'))
    refresh()
  } else {
    message.error(resp.msg || t('common.failed'))
    refresh()
  }
}

async function handleDebugChange(value: boolean) {
  const resp = await changeDebugLog(value)
  if (resp.code === 0) {
    message.success(t('common.success'))
    refresh()
  } else {
    message.error(resp.msg || t('common.failed'))
    refresh()
  }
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
      <n-space :size="48" align="center">
        <n-space align="center">
          <span>{{ t('quickOps.clearDnsLogs') }}</span>
          <n-button type="error" ghost :disabled="!isSuper" @click="handleClearAll">{{ t('quickOps.clearBtn') }}</n-button>
        </n-space>

        <n-space align="center">
          <span>{{ t('quickOps.dnsForward') }}</span>
          <n-switch :value="stats?.NeedDnsForward ?? false" :disabled="!isSuper" @update:value="handleForwardChange" />
        </n-space>

        <n-space align="center">
          <span>{{ t('quickOps.debugLog') }}</span>
          <n-switch :value="stats?.ConsoleDebugLog ?? false" :disabled="!isSuper" @update:value="handleDebugChange" />
        </n-space>
      </n-space>

      <!-- NS 与上游配置展示 -->
      <n-card embedded>
        <n-list>
          <n-list-item>
            <span class="cfg-label">{{ t('quickOps.myNS') }}:</span>
            <n-tag v-for="ns in stats?.MyNS || []" :key="ns" type="info" size="small" style="margin-left: 8px">{{ ns }}</n-tag>
          </n-list-item>
          <n-list-item>
            <span class="cfg-label">{{ t('quickOps.forwardTo') }}:</span>
            <n-tag v-for="up in stats?.DnsForwardTo || []" :key="up.DnsServer + up.DnsPort" type="success" size="small" style="margin-left: 8px">
              {{ up.DnsServer }}:{{ up.DnsPort }}
            </n-tag>
          </n-list-item>
        </n-list>
      </n-card>
    </n-space>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

.cfg-label {
  font-weight: 600;
  margin-right: 8px;
}
</style>
