// 通用格式化工具

import { DNS_TYPE_MAP } from '../types'

// 时间格式化 yyyy-MM-dd HH:mm:ss
export function formatTime(timeStr: string | undefined | null): string {
  if (!timeStr) return '-'
  const d = new Date(timeStr)
  if (isNaN(d.getTime())) return timeStr

  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// DNS QTYPE 数值转名称
export function qTypeName(qType: number): string {
  return DNS_TYPE_MAP[qType] || String(qType)
}

// HTML 转义（console 日志展示用，防注入）
export function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}
