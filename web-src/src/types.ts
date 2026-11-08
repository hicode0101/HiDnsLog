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
