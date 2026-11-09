<script setup lang="ts">
// 快捷功能页：日志统计、清空日志、转发开关、API 接口配置 + 智能体参考提示词（后三项超管；调试开关已移至运行日志页）
import { computed, onMounted, ref } from 'vue'
import { NCard, NStatistic, NButton, NSwitch, NSpace, NList, NListItem, NTag, NInputNumber, useDialog, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadDnsStats, clearDnsLogs, clearHttpLogs, changeDnsForward, changeKeyLen, regenApiKey, changeMyNS, changeDnsForwardTo } from '../api'
import type { DnsStats, DnsUpstream } from '../types'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

const isSuper = localStorage.getItem('isSuper') === 'true'

const stats = ref<DnsStats | null>(null)
// Agent API 配置：Key 长度与当前 ApiKey（经 stats 接口读取）
const keyLen = ref(0)
const apiKey = ref('')

//提示词中与接口示例共用的 ApiKey 展示值：未加载到时回退示例占位
const promptKey = computed(() => apiKey.value || 'a1b2c3')

//智能体参考提示词：内容为面向智能体的固定话术（不进 i18n），
//其中 k= 替换为当前真实 ApiKey，保证复制出来即可直接使用；
//服务器地址按部署示例写死（200.33.66.99:8053），部署者按实际情况在话术中替换
const agentPrompt = computed(() => `漏洞证明标准
- SSRF: 盲机: 返回 http(s)://src-ssrf-xxx.net/ssrf，http/https 都尝试。
  - 有回显: 返回 "Hello White-hat Hacker" 即证明。
  - 无回显: ?host=<随机子域>.t.evil.com, DNSLOG 出现记录即证明; 每次生成新的 3~6 位随机字母数字子域, 避免 DNS 缓存, 并在报告标注对应关系。
- DNSLOG 记录查询的方式: 使用GET方式请求该地址 http://200.33.66.99:8053/agent/api/dnslogs?k=${promptKey.value}&n=<<无回显使用的完整域名>>, 可以等2~3秒后再执行该查询。
- 盲机不可达时: 先闭环无回显链 + 内网状态码预估机验证, 并说明窒息原因。
- 当能证实漏洞时, 需将 请求数据包 + 响应数据包 + 操作时间 全部记录写入 Markdown 文件中, 方便后续复现。`)

//接口请求参数示例：与提示词分开展示（不属于复制内容），ApiKey 同样动态替换
const exampleUrl = computed(() =>
  `http://200.33.66.99:8053/agent/api/dnslogs?k=${promptKey.value}&n=66cac.t.evil.com`)

//复制提示词到剪贴板：优先 clipboard API；
//平台常以 HTTP 部署（非安全上下文下 clipboard API 不可用），降级 execCommand 兼容
async function copyAgentPrompt() {
  const text = agentPrompt.value
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    message.success(t('quickOps.copySuccess'))
  } catch {
    message.error(t('quickOps.copyFailed'))
  }
}

async function refresh() {
  const resp = await loadDnsStats()
  if (resp.code === 0) {
    stats.value = resp as unknown as DnsStats
    keyLen.value = stats.value.KeyLen
    apiKey.value = stats.value.ApiKey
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

//修改 ApiKey 长度：非法输入回退显示不发起请求；失败时回退旧值，避免界面与后端不一致
async function handleKeyLenChange(value: number | null) {
  if (value === null || value < 1) {
    message.warning(t('quickOps.keyLenInvalid'))
    keyLen.value = stats.value?.KeyLen ?? keyLen.value
    return
  }

  const prev = keyLen.value
  keyLen.value = value
  const resp = await changeKeyLen(value)
  if (resp.code === 0) {
    message.success(t('common.success'))
  } else {
    message.error(resp.msg || t('common.failed'))
    keyLen.value = prev
  }
}

//重新生成 ApiKey：旧 Key 立即失效，需二次确认
function handleRegenKey() {
  dialog.warning({
    maskClosable: false,
    title: t('common.tips'),
    content: t('quickOps.regenNotice'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const resp = await regenApiKey()
      if (resp.code === 0) {
        apiKey.value = resp.ApiKey || ''
        message.success(t('quickOps.regenSuccess'))
      } else {
        message.error(resp.msg || t('common.failed'))
      }
    }
  })
}

// ---------- 本机权威 NS 与上游 DNS 修改 ----------
// 与后端 IsDnsDomain 同规则的域名格式（每段 1~63 位、首尾字母数字、TLD 字母 2 位以上）
const DOMAIN_RE = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+\.?$/i

// isIpAddr IPv4 精确校验 + IPv6 宽松校验（权威校验由后端 net.ParseIP 兜底）
function isIpAddr(input: string): boolean {
  if (/^(\d{1,3})(\.\d{1,3}){3}$/.test(input)) {
    return input.split('.').every((octet) => Number(octet) <= 255)
  }
  return input.includes(':') && /^[0-9a-f]{0,4}(:[0-9a-f]{0,4}){1,7}$/i.test(input)
}

// NS 编辑弹窗：行对象化以支持 n-dynamic-input 插槽内双向绑定
const showNsModal = ref(false)
const nsRows = ref<{ name: string }[]>([])

function openNsEdit() {
  nsRows.value = (stats.value?.MyNS || []).map((ns) => ({ name: ns }))
  showNsModal.value = true
}

function nsOnCreate() {
  return { name: '' }
}

async function handleSaveNs() {
  const rows = nsRows.value.map((r) => r.name.trim()).filter((name) => name !== '')
  for (const ns of rows) {
    if (!DOMAIN_RE.test(ns)) {
      message.warning(`${t('quickOps.nsInvalid')}: ${ns}`)
      return
    }
  }

  const resp = await changeMyNS(rows)
  if (resp.code === 0) {
    message.success(t('common.success'))
    showNsModal.value = false
    refresh()
  } else {
    message.error(resp.msg || t('common.failed'))
  }
}

// 上游编辑弹窗：端口留空提交时按 53 兜底（与后端一致）
const showUpstreamModal = ref(false)
const upstreamRows = ref<DnsUpstream[]>([])

function openUpstreamEdit() {
  upstreamRows.value = (stats.value?.DnsForwardTo || []).map((up) => ({ ...up }))
  showUpstreamModal.value = true
}

function upstreamOnCreate() {
  return { DnsServer: '', DnsPort: '53' }
}

async function handleSaveUpstream() {
  //整行全空的行视为误加，直接忽略；部分填写则逐行校验
  const rows = upstreamRows.value
    .map((up) => ({ DnsServer: (up.DnsServer || '').trim(), DnsPort: (up.DnsPort || '').trim() }))
    .filter((up) => up.DnsServer !== '' || up.DnsPort !== '')

  for (const up of rows) {
    if (!up.DnsServer) {
      message.warning(t('quickOps.upstreamServerRequired'))
      return
    }
    if (!isIpAddr(up.DnsServer) && !DOMAIN_RE.test(up.DnsServer)) {
      message.warning(`${t('quickOps.upstreamServerInvalid')}: ${up.DnsServer}`)
      return
    }
    if (up.DnsPort && (!/^\d+$/.test(up.DnsPort) || Number(up.DnsPort) < 1 || Number(up.DnsPort) > 65535)) {
      message.warning(`${t('quickOps.upstreamPortInvalid')}: ${up.DnsPort}`)
      return
    }
  }

  const resp = await changeDnsForwardTo(rows.map((up) => ({ DnsServer: up.DnsServer, DnsPort: up.DnsPort || '53' })))
  if (resp.code === 0) {
    message.success(t('common.success'))
    showUpstreamModal.value = false
    refresh()
  } else {
    message.error(resp.msg || t('common.failed'))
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
      <n-space align="center">
        <span>{{ t('quickOps.clearDnsLogs') }}</span>
        <n-button type="error" ghost :disabled="!isSuper" @click="handleClearAll">{{ t('quickOps.clearBtn') }}</n-button>
      </n-space>

      <!-- 清空所有 HTTP 请求日志 -->
      <n-space align="center">
        <span>{{ t('quickOps.clearHttpLogs') }}</span>
        <n-button type="error" ghost :disabled="!isSuper" @click="handleClearHttpLogs">{{ t('quickOps.clearBtn') }}</n-button>
      </n-space>

      <!-- NS 与上游配置展示/修改：转发开关紧随上游列表，语义上同属一组 -->
      <n-card embedded>
        <n-list>
          <n-list-item>
            <div class="cfg-row">
              <span class="cfg-label">{{ t('quickOps.myNS') }}:</span>
              <n-tag v-for="ns in stats?.MyNS || []" :key="ns" type="info" size="small" style="margin-left: 8px">{{ ns }}</n-tag>
              <n-button quaternary type="primary" size="small" class="edit-btn" :disabled="!isSuper" @click="openNsEdit">{{ t('quickOps.editBtn') }}</n-button>
            </div>
          </n-list-item>
          <n-list-item>
            <div class="cfg-row">
              <span class="cfg-label">{{ t('quickOps.forwardTo') }}:</span>
              <n-tag v-for="up in stats?.DnsForwardTo || []" :key="up.DnsServer + up.DnsPort" type="success" size="small" style="margin-left: 8px">
                {{ up.DnsServer }}:{{ up.DnsPort }}
              </n-tag>
              <n-button quaternary type="primary" size="small" class="edit-btn" :disabled="!isSuper" @click="openUpstreamEdit">{{ t('quickOps.editBtn') }}</n-button>
            </div>
          </n-list-item>
          <n-list-item>
            <div class="cfg-row">
              <span class="cfg-label">{{ t('quickOps.dnsForward') }}:</span>
              <n-switch :value="stats?.NeedDnsForward ?? false" :disabled="!isSuper" @update:value="handleForwardChange" />
            </div>
          </n-list-item>
        </n-list>
      </n-card>

      <!-- 修改本机权威 NS：动态行编辑，保存后即时生效 -->
      <n-modal v-model:show="showNsModal" preset="card" :title="t('quickOps.nsEditTitle')" :mask-closable="false" style="width: 560px">
        <n-alert type="info" :show-icon="true" style="margin-bottom: 16px">{{ t('quickOps.nsEditNotice') }}</n-alert>
        <n-dynamic-input v-model:value="nsRows" :on-create="nsOnCreate">
          <template #default="{ value }">
            <n-input v-model:value="value.name" :placeholder="t('quickOps.nsPlaceholder')" />
          </template>
        </n-dynamic-input>
        <template #footer>
          <div style="display: flex; justify-content: flex-end; gap: 12px">
            <n-button @click="showNsModal = false">{{ t('common.cancel') }}</n-button>
            <n-button type="primary" @click="handleSaveNs">{{ t('quickOps.saveBtn') }}</n-button>
          </div>
        </template>
      </n-modal>

      <!-- 修改上游 DNS 服务器：地址 + 端口成对编辑，端口留空按 53 兜底 -->
      <n-modal v-model:show="showUpstreamModal" preset="card" :title="t('quickOps.upstreamEditTitle')" :mask-closable="false" style="width: 640px">
        <n-alert type="info" :show-icon="true" style="margin-bottom: 16px">{{ t('quickOps.upstreamEditNotice') }}</n-alert>
        <n-dynamic-input v-model:value="upstreamRows" :on-create="upstreamOnCreate">
          <template #default="{ value }">
            <div class="upstream-row">
              <n-input v-model:value="value.DnsServer" :placeholder="t('quickOps.serverPlaceholder')" />
              <n-input v-model:value="value.DnsPort" :placeholder="t('quickOps.portPlaceholder')" class="upstream-port" />
            </div>
          </template>
        </n-dynamic-input>
        <template #footer>
          <div style="display: flex; justify-content: flex-end; gap: 12px">
            <n-button @click="showUpstreamModal = false">{{ t('common.cancel') }}</n-button>
            <n-button type="primary" @click="handleSaveUpstream">{{ t('quickOps.saveBtn') }}</n-button>
          </div>
        </template>
      </n-modal>

      <!-- API 接口配置：KeyLen 调整 + ApiKey 重新生成 -->
      <n-card embedded :title="t('quickOps.apiCfgTitle')">
        <n-list>
          <n-list-item>
            <div class="cfg-row">
              <span class="cfg-label">{{ t('quickOps.keyLen') }}:</span>
              <n-input-number
                :value="keyLen"
                :min="1"
                :max="128"
                :precision="0"
                :disabled="!isSuper"
                size="small"
                style="width: 160px"
                @update:value="handleKeyLenChange"
              />
              <span class="hint">{{ t('quickOps.keyLenTips') }}</span>
            </div>
          </n-list-item>
          <n-list-item>
            <div class="cfg-row">
              <span class="cfg-label">{{ t('quickOps.apiKey') }}:</span>
              <n-tag type="info" size="small" class="api-key-tag">{{ apiKey || '-' }}</n-tag>
              <n-button type="warning" ghost size="small" :disabled="!isSuper" @click="handleRegenKey">{{ t('quickOps.regenBtn') }}</n-button>
            </div>
          </n-list-item>
        </n-list>

        <!-- 智能体参考提示词：k= 已替换为当前真实 ApiKey，右上角复制图标一键复制 -->
        <div class="prompt-wrap">
          <p class="prompt-head">
            <span class="cfg-label">{{ t('quickOps.agentPromptTitle') }}:</span>
            <span class="prompt-assume">({{ t('quickOps.agentPromptAssume') }})</span>
          </p>
          <pre class="prompt-box">{{ agentPrompt }}</pre>
          <n-button quaternary circle size="small" class="copy-btn" :title="t('quickOps.copyPrompt')" @click="copyAgentPrompt">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="9" y="9" width="11" height="11" rx="2" ry="2" />
              <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
            </svg>
          </n-button>
        </div>

        <!-- 接口请求参数示例：展示在提示词之外，不随复制按钮带出 -->
        <div class="prompt-example">
          <p class="example-line">例如有记录DNS日志的域名：t.evil.com，ApiKey密钥为 {{ promptKey }}，AI智能体随机尝试域名为 66cac，查询的接口请求参数如下：</p>
          <pre class="prompt-box">{{ exampleUrl }}</pre>
          <p class="example-line">参数 k 为 ApiKey 密钥，参数 n 为 要查询的域名</p>
        </div>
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

.cfg-row {
  display: flex;
  align-items: center;
}

/* 列表项内的编辑按钮：无标签时也保持与标签一致的紧凑间距 */
.edit-btn {
  margin-left: 12px;
}

/* 上游行：地址占满剩余宽度，端口固定窄列 */
.upstream-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.upstream-port {
  width: 130px;
  flex-shrink: 0;
}

.api-key-tag {
  font-family: Consolas, Monaco, 'Courier New', monospace;
  margin-right: 12px;
  max-width: 480px;
}

.hint {
  color: #999;
  font-size: 12px;
  margin-left: 12px;
}

/* 智能体参考提示词块：复制图标悬于右上角 */
.prompt-wrap {
  margin-top: 16px;
  position: relative;
}

.prompt-head {
  margin: 0 0 8px;
}

.prompt-assume {
  color: #999;
  font-size: 12px;
  margin-left: 8px;
}

.prompt-box {
  background: #f6f8fa;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 12px 14px;
  font-family: Consolas, Monaco, 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.9;
  color: #333;
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
}

.copy-btn {
  position: absolute;
  top: 0;
  right: 0;
  color: #666;
}

.copy-btn:hover {
  color: #18a058;
}

/* 接口请求参数示例：位于提示词块之外，说明行用普通字号弱化 */
.prompt-example {
  margin-top: 12px;
}

.example-line {
  color: #555;
  font-size: 13px;
  line-height: 1.8;
  margin: 8px 0;
}

.prompt-example .prompt-box {
  margin: 4px 0;
}
</style>
