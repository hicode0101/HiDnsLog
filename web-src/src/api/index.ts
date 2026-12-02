// 统一 API 请求封装：fetch + JWT 请求头 + 401 自动跳转登录页

import type { DnsUpstream } from '../types'

const TOKEN_KEY = 'jwtToken'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem('isSuper')
}

export function isSuperUser(): boolean {
  return localStorage.getItem('isSuper') === 'true'
}

export class ApiError extends Error {
  code: number
  constructor(code: number, msg: string) {
    super(msg)
    this.code = code
  }
}

async function request<T = any>(url: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json'
  }
  const token = getToken()
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  let resp: Response
  try {
    resp = await fetch(url, {
      method: 'POST',
      headers,
      body: body === undefined ? '{}' : JSON.stringify(body)
    })
  } catch (err) {
    throw new ApiError(-1, 'network error')
  }

  //401：token 失效，清理并跳转登录页
  if (resp.status === 401) {
    clearToken()
    window.location.href = '/login'
    throw new ApiError(401, 'unauthorized')
  }

  const data = await resp.json()
  return data as T
}

// POST JSON 请求并检查业务 code
async function post<T = any>(url: string, body?: unknown): Promise<T> {
  return request<T>(url, body)
}

// ---------- 认证 ----------

// 登录：开启验证码时需携带 captchaId / captchaCode（一次性校验，失败需重新获取）
export async function login(userName: string, passWord: string, captchaId?: string, captchaCode?: string): Promise<ApiResponse> {
  const data = await post<ApiResponse>('/api/auth/login', { userName, passWord, captchaId, captchaCode })
  if (data.code === 0 && data.token) {
    setToken(data.token)
    localStorage.setItem('isSuper', String(data.isSuper))
  }
  return data
}

// 登录页配置（无需登录）：据此决定登录页是否展示验证码及输入提示
export async function loadAuthConfig(): Promise<ApiResponse> {
  return post('/api/auth/config')
}

// 获取图形验证码：返回 captchaId 与 base64 图片（data:image/png;base64,...）
export async function loadCaptcha(): Promise<ApiResponse> {
  return post('/api/auth/captcha')
}

export async function logout(): Promise<void> {
  try {
    await post('/api/auth/logout', { token: getToken() })
  } finally {
    clearToken()
  }
}

// ---------- DNS 日志 ----------

export async function findDnsLogs(page: number, pageSize: number, domain?: string): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (domain) params.domain = domain
  return post('/api/dns/logs', params)
}

export async function delDnsLog(logIds: number[]): Promise<ApiResponse> {
  return post('/api/dns/logs/delete', { logIds })
}

export async function clearDnsLogs(): Promise<ApiResponse> {
  return post('/api/dns/logs/clear')
}

// ---------- 域名解析配置 ----------

// DomainListFilters 域名解析列表查询条件：needLog 为 undefined 时不过滤；排序走后端列白名单
export interface DomainListFilters {
  domain?: string
  dnsType?: number
  needLog?: boolean
  sortField?: string
  sortOrder?: 'asc' | 'desc'
}

export async function findDomains(page: number, pageSize: number, filters: DomainListFilters = {}): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (filters.domain) params.domain = filters.domain
  if (filters.dnsType) params.dnsType = filters.dnsType
  if (filters.needLog !== undefined) params.needLog = filters.needLog
  if (filters.sortField) {
    params.sortField = filters.sortField
    params.sortOrder = filters.sortOrder === 'asc' ? 'asc' : 'desc'
  }
  return post('/api/dns/domains', params)
}

export async function saveDomain(domainData: Partial<DomainDns>): Promise<ApiResponse> {
  return post('/api/dns/domains/save', domainData)
}

export async function deleteDomain(subDomainName: string): Promise<ApiResponse> {
  return post('/api/dns/domains/delete', { subDomainName })
}

// ---------- HTTP 捕获模块 ----------

export async function loadHttpStatus(): Promise<ApiResponse> {
  return post('/api/http/status')
}

export async function startHttpService(): Promise<ApiResponse> {
  return post('/api/http/start')
}

export async function stopHttpService(): Promise<ApiResponse> {
  return post('/api/http/stop')
}

export async function saveHttpSettings(addr: string, httpsAddr: string): Promise<ApiResponse> {
  return post('/api/http/settings', { HttpCaptureAddr: addr, HttpCaptureHttpsAddr: httpsAddr })
}

export async function findHttpSites(page: number, pageSize: number, host?: string): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (host) params.host = host
  return post('/api/http/sites', params)
}

export async function saveHttpSite(siteData: Partial<HttpSite>): Promise<ApiResponse> {
  return post('/api/http/sites/save', siteData)
}

export async function deleteHttpSite(siteId: number): Promise<ApiResponse> {
  return post('/api/http/sites/delete', { SiteId: siteId })
}

//sslcert 主目录证书文件树（在线选择证书用；浏览范围由后端固定在 sslcert 内）
export async function listCertFiles(): Promise<ApiResponse> {
  return post('/api/http/certs/list')
}

export async function findHttpLogs(page: number, pageSize: number, host?: string): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (host) params.host = host
  return post('/api/http/logs', params)
}

export async function delHttpLog(logIds: number[]): Promise<ApiResponse> {
  return post('/api/http/logs/delete', { logIds })
}

export async function clearHttpLogs(): Promise<ApiResponse> {
  return post('/api/http/logs/clear')
}

// ---------- 快捷功能 ----------

export async function loadDnsStats(): Promise<ApiResponse> {
  return post('/api/dns/stats')
}

export async function changeDnsForward(needDnsForward: boolean): Promise<ApiResponse> {
  return post('/api/dns/settings/forward', { needDnsForward })
}

export async function changeDebugLog(consoleDebugLog: boolean): Promise<ApiResponse> {
  return post('/api/dns/settings/debug', { consoleDebugLog })
}

//修改 ApiKey 长度（仅影响下次重新生成）
export async function changeKeyLen(keyLen: number): Promise<ApiResponse> {
  return post('/api/dns/settings/keylen', { KeyLen: keyLen })
}

//重新生成 ApiKey（旧 Key 立即失效）
export async function regenApiKey(): Promise<ApiResponse> {
  return post('/api/dns/settings/apikey/regen')
}

//修改本机权威 NS 列表（即时生效）
export async function changeMyNS(myNS: string[]): Promise<ApiResponse> {
  return post('/api/dns/settings/myns', { MyNS: myNS })
}

//修改上游 DNS 服务器列表（即时生效）
export async function changeDnsForwardTo(upstreams: DnsUpstream[]): Promise<ApiResponse> {
  return post('/api/dns/settings/forwardto', { DnsForwardTo: upstreams })
}

// ---------- 系统 ----------

export async function loadSysInfo(): Promise<ApiResponse> {
  return post('/api/sys/info')
}

export async function loadServerInfo(): Promise<ApiResponse> {
  return post('/api/sys/serverinfo')
}

export async function changePwd(currPassword: string, newPassword: string): Promise<ApiResponse> {
  return post('/api/sys/changepwd', { currPassword, newPassword })
}

export async function findSysUsers(page: number, pageSize: number, keyWord?: string): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (keyWord) params.keyWord = keyWord
  return post('/api/sys/users', params)
}

// ---------- 系统用户管理（超管） ----------

// UserId 为 0 表示新增；编辑时 PassWord 留空表示不修改密码
export async function saveSysUser(userData: { UserId: number; UserName: string; NickName: string; PassWord?: string }): Promise<ApiResponse> {
  return post('/api/sys/user/save', userData)
}

export async function deleteSysUser(userId: number): Promise<ApiResponse> {
  return post('/api/sys/user/delete', { UserId: userId })
}

export async function changeSysUserStatus(userId: number, status: number): Promise<ApiResponse> {
  return post('/api/sys/user/status', { UserId: userId, Status: status })
}

export async function findSysLogs(page: number, pageSize: number, keyWord?: string): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (keyWord) params.keyWord = keyWord
  return post('/api/sys/syslogs', params)
}

// ---------- 系统设置（超管） ----------

// 读取登录验证码设置
export async function loadCaptchaSettings(): Promise<ApiResponse> {
  return post('/api/sys/settings/captcha')
}

// 保存登录验证码设置：开关 + 类型（alpha 数字+字母 / chinese 中文），即时生效
export async function saveCaptchaSettings(captchaEnabled: boolean, captchaType: string): Promise<ApiResponse> {
  return post('/api/sys/settings/captcha/save', { captchaEnabled, captchaType })
}

// 生成指定类型的验证码效果图（系统设置预览用）：仅预览，保存设置前不影响登录页实际类型
export async function previewCaptcha(captchaType: string): Promise<ApiResponse> {
  return post('/api/sys/settings/captcha/preview', { captchaType })
}

// 读取数据库连接信息（只读）：DbType 类型 + DbTarget 连接目标（DSN 已脱敏）
export async function loadDbInfo(): Promise<ApiResponse> {
  return post('/api/sys/settings/db')
}
