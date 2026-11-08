// 统一 API 请求封装：fetch + JWT 请求头 + 401 自动跳转登录页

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

export async function login(userName: string, passWord: string): Promise<ApiResponse> {
  const data = await post<ApiResponse>('/api/auth/login', { userName, passWord })
  if (data.code === 0 && data.token) {
    setToken(data.token)
    localStorage.setItem('isSuper', String(data.isSuper))
  }
  return data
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

export async function delDnsLog(domainNameKeyWord: string): Promise<ApiResponse> {
  return post('/api/dns/logs/delete', { domainNameKeyWord })
}

export async function clearDnsLogs(): Promise<ApiResponse> {
  return post('/api/dns/logs/clear')
}

// ---------- 域名解析配置 ----------

export async function findDomains(page: number, pageSize: number, domain?: string, dnsType?: number): Promise<ApiResponse> {
  const params: Record<string, unknown> = { page, pageSize }
  if (domain) params.domain = domain
  if (dnsType) params.dnsType = dnsType
  return post('/api/dns/domains', params)
}

export async function saveDomain(domainData: Partial<DomainDns>): Promise<ApiResponse> {
  return post('/api/dns/domains/save', domainData)
}

export async function deleteDomain(subDomainName: string): Promise<ApiResponse> {
  return post('/api/dns/domains/delete', { subDomainName })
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
