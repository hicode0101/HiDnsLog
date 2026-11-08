// 后端接口数据类型定义

export interface AppInfo {
  ApiServerVersion: string
  UserName: string
}

export interface PageData<T = any> {
  PIndex: number
  PSize: number
  TotalRows: number
  Pages: number
  Data: T[] | null
}

export interface ApiResponse {
  code: number
  msg: string
  [key: string]: any
}

export interface DnsLog {
  LogId: number
  DomainName: string
  QType: number
  RemoteAddr: string
  LocationInfo: string
  LogDesc: string
  LogTime: string
}

export interface DomainDns {
  SubDomainName: string
  DnsType: number
  TargetAddr: string
  TTL: number
  NeedLog: boolean
  CreateTime?: string
  LastUpdate?: string
}

export interface SysUser {
  UserId: number
  UserName: string
  NickName: string
  Status: number
  SuperUser: boolean
  CreateTime: string
  LastUpdate: string
}

export interface SysLog {
  LogId: number
  UserId: number
  UserName: string
  LogType: number
  IpAddr: string
  LogDesc: string
  LogTime: string
}

export interface ServerInfo {
  CPUUsage: number
  CPUCore: number
  CPUSpeed: number
  CPUName: string
  MemUsage: number
  MemUsed: string
  MemTotal: string
  SwapUsage: number
  SwapUsed: string
  SwapTotal: string
  DiskUsage: number
  DiskUsed: string
  DiskTotal: string
  CurrentTime: string
}

export interface DnsUpstream {
  DnsServer: string
  DnsPort: string
}

export interface DnsStats {
  CountDnsLog: number
  DomainCount: number
  NeedDnsForward: boolean
  ConsoleDebugLog: boolean
  MyNS: string[]
  DnsForwardTo: DnsUpstream[]
  KeyLen: number
  ApiKey: string
}

// DNS 记录类型与 QTYPE 数值映射（RFC 1035 等）
export const DNS_TYPE_MAP: Record<number, string> = {
  1: 'A',
  2: 'NS',
  5: 'CNAME',
  15: 'MX',
  16: 'TXT',
  28: 'AAAA'
}

// 下拉框可用的记录类型
export const DNS_TYPE_OPTIONS = [
  { label: 'A', value: 1 },
  { label: 'NS', value: 2 },
  { label: 'CNAME', value: 5 },
  { label: 'MX', value: 15 },
  { label: 'TXT', value: 16 },
  { label: 'AAAA', value: 28 }
]

// ---------- HTTP 捕获模块 ----------

export interface HttpStaticConfig {
  WebRoot: string
  DefaultPage: string
  ListDir: boolean
}

export interface HttpTextConfig {
  TextContent: string
  ContentType: string
  StatusCode: number
}

export interface HttpRedirectConfig {
  TargetUrl: string
  RedirectCode: number
  PreservePath: boolean
  PreserveQuery: boolean
}

export interface HttpSite {
  SiteId: number
  HostName: string
  ListenType: string // HTTP / HTTPS
  SType: string // static / text / redirect
  Static?: HttpStaticConfig | null
  Text?: HttpTextConfig | null
  Redirect?: HttpRedirectConfig | null
  CertFile: string
  KeyFile: string
  NeedLog: boolean
  Enabled: boolean
  CreateTime?: string
  LastUpdate?: string
}

export interface HttpLog {
  LogId: number
  HostName: string
  Method: string
  Path: string
  Proto: string
  ListenType: string // 进入的监听：HTTP / HTTPS（历史数据为空串）
  RemoteAddr: string
  UserAgent: string
  StatusCode: number
  LogTime: string
}

//证书在线选择树节点（Path 为相对 sslcert 主目录的路径，后端整树返回）
export interface CertFileNode {
  Name: string
  Path: string
  IsDir: boolean
  Children?: CertFileNode[]
}

export interface HttpServiceStatus {
  Running: boolean
  Module: string
  Addr: string
  HttpsAddr: string
  HttpSiteCount: number
  HttpsSiteCount: number
  LogCount: number
}

// 站点归属监听类型
export const HTTP_LISTEN_TYPE_OPTIONS = [
  { label: 'HTTP', value: 'HTTP' },
  { label: 'HTTPS', value: 'HTTPS' }
]

// 站点形态
export const HTTP_SITE_TYPE_OPTIONS = [
  { label: 'static', value: 'static' },
  { label: 'text', value: 'text' },
  { label: 'redirect', value: 'redirect' }
]

// 跳转站点可用的状态码
export const HTTP_REDIRECT_CODE_OPTIONS = [301, 302, 303, 307, 308].map((c) => ({ label: String(c), value: c }))
