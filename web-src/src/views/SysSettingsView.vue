<script setup lang="ts">
// 系统设置页：管理员全局配置集合，按选项卡分区
// （常规：数据库信息只读展示；DNS 核心设置：权威 NS/上游 DNS/转发开关；验证码：登录验证码配置；API 接口配置：Agent Key 与参考提示词）
import { computed, onMounted, ref, watch } from 'vue'
import { NCard, NTabs, NTabPane, NSwitch, NRadioGroup, NRadio, NButton, NAlert, NTag, NList, NListItem, NModal, NDynamicInput, NInput, NInputNumber, useDialog, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { loadCaptchaSettings, saveCaptchaSettings, previewCaptcha, loadDbInfo, loadDnsStats, changeDnsForward, changeDnsForwardTo, changeMyNS, changeKeyLen, regenApiKey } from '../api'
import type { DnsStats, DnsUpstream } from '../types'

const { t } = useI18n()
const message = useMessage()
const dialog = useDialog()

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

//DNS 核心设置（自快捷功能页迁入）：数据经 /api/dns/stats 读取
const dnsStats = ref<DnsStats | null>(null)
//Agent API 配置：Key 长度与当前 ApiKey（同经 stats 接口读取）
const keyLen = ref(0)
const apiKey = ref('')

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

//读取 DNS 核心设置与 Agent API 配置的当前值
async function refreshDnsSettings() {
  const resp = await loadDnsStats()
  if (resp.code === 0) {
    dnsStats.value = resp as unknown as DnsStats
    keyLen.value = dnsStats.value.KeyLen
    apiKey.value = dnsStats.value.ApiKey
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

// ---------- DNS 核心设置：转发开关 / 权威 NS / 上游 DNS（自快捷功能页迁入） ----------

async function handleForwardChange(value: boolean) {
  const resp = await changeDnsForward(value)
  if (resp.code === 0) {
    message.success(t('common.success'))
  } else {
    message.error(resp.msg || t('common.failed'))
  }
  refreshDnsSettings()
}

//与后端 IsDnsDomain 同规则的域名格式（每段 1~63 位、首尾字母数字、TLD 字母 2 位以上）
const DOMAIN_RE = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+\.?$/i

//isIpAddr IPv4 精确校验 + IPv6 宽松校验（权威校验由后端 net.ParseIP 兜底）
function isIpAddr(input: string): boolean {
  if (/^(\d{1,3})(\.\d{1,3}){3}$/.test(input)) {
    return input.split('.').every((octet) => Number(octet) <= 255)
  }
  return input.includes(':') && /^[0-9a-f]{0,4}(:[0-9a-f]{0,4}){1,7}$/i.test(input)
}

//NS 编辑弹窗：行对象化以支持 n-dynamic-input 插槽内双向绑定
const showNsModal = ref(false)
const nsRows = ref<{ name: string }[]>([])

function openNsEdit() {
  nsRows.value = (dnsStats.value?.MyNS || []).map((ns) => ({ name: ns }))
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
    refreshDnsSettings()
  } else {
    message.error(resp.msg || t('common.failed'))
  }
}

//上游编辑弹窗：端口留空提交时按 53 兜底（与后端一致）
const showUpstreamModal = ref(false)
const upstreamRows = ref<DnsUpstream[]>([])

function openUpstreamEdit() {
  upstreamRows.value = (dnsStats.value?.DnsForwardTo || []).map((up) => ({ ...up }))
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
    refreshDnsSettings()
  } else {
    message.error(resp.msg || t('common.failed'))
  }
}

// ---------- API 接口配置：KeyLen / ApiKey / 参考提示词（自快捷功能页迁入） ----------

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

//修改 ApiKey 长度：非法输入回退显示不发起请求；失败时回退旧值，避免界面与后端不一致
async function handleKeyLenChange(value: number | null) {
  if (value === null || value < 1) {
    message.warning(t('quickOps.keyLenInvalid'))
    keyLen.value = dnsStats.value?.KeyLen ?? keyLen.value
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

onMounted(async () => {
  refreshDbInfo()
  refreshDnsSettings()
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

      <!-- DNS 核心设置选项卡：权威 NS / 上游 DNS / 转发开关（自快捷功能页迁入） -->
      <n-tab-pane name="dns" :tab="t('sysSettings.tabDnsCore')">
        <n-card embedded>
          <n-list>
            <n-list-item>
              <div class="cfg-row">
                <span class="row-label">{{ t('quickOps.myNS') }}:</span>
                <n-tag v-for="ns in dnsStats?.MyNS || []" :key="ns" type="info" size="small" style="margin-left: 8px">{{ ns }}</n-tag>
                <n-button quaternary type="primary" size="small" class="edit-btn" :disabled="!isSuper" @click="openNsEdit">{{ t('quickOps.editBtn') }}</n-button>
              </div>
            </n-list-item>
            <n-list-item>
              <div class="cfg-row">
                <span class="row-label">{{ t('quickOps.forwardTo') }}:</span>
                <n-tag v-for="up in dnsStats?.DnsForwardTo || []" :key="up.DnsServer + up.DnsPort" type="success" size="small" style="margin-left: 8px">
                  {{ up.DnsServer }}:{{ up.DnsPort }}
                </n-tag>
                <n-button quaternary type="primary" size="small" class="edit-btn" :disabled="!isSuper" @click="openUpstreamEdit">{{ t('quickOps.editBtn') }}</n-button>
              </div>
            </n-list-item>
            <n-list-item>
              <div class="cfg-row">
                <span class="row-label">{{ t('quickOps.dnsForward') }}:</span>
                <n-switch :value="dnsStats?.NeedDnsForward ?? false" :disabled="!isSuper" @update:value="handleForwardChange" />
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

      <!-- API 接口配置选项卡：Agent Key 与参考提示词（自快捷功能页迁入） -->
      <n-tab-pane name="apiCfg" :tab="t('sysSettings.tabApiCfg')">
        <n-card embedded>
          <n-list>
            <n-list-item>
              <div class="cfg-row">
                <span class="row-label">{{ t('quickOps.keyLen') }}:</span>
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
                <span class="row-label">{{ t('quickOps.apiKey') }}:</span>
                <n-tag type="info" size="small" class="api-key-tag">{{ apiKey || '-' }}</n-tag>
                <n-button type="warning" ghost size="small" :disabled="!isSuper" @click="handleRegenKey">{{ t('quickOps.regenBtn') }}</n-button>
              </div>
            </n-list-item>
          </n-list>

          <!-- 智能体参考提示词：k= 已替换为当前真实 ApiKey，右上角复制图标一键复制 -->
          <div class="prompt-wrap">
            <p class="prompt-head">
              <span class="row-label">{{ t('quickOps.agentPromptTitle') }}:</span>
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

/* ---------- DNS 核心设置 / API 接口配置（自快捷功能页迁入） ---------- */

.row-label {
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
