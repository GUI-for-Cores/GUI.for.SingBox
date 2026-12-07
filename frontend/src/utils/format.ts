import i18n from '@/lang'

export function formatBytes(bytes: number, decimals: number = 1): string {
  if (bytes === 0) return '0 B'

  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB']

  const i = Math.max(0, Math.floor(Math.log(bytes) / Math.log(k)))
  const formattedValue = parseFloat((bytes / Math.pow(k, i)).toFixed(decimals))

  return `${formattedValue} ${sizes[i]}`
}

const relativeTimeFormatters = new Map<string, Intl.RelativeTimeFormat>()

export function formatRelativeTime(d: string | number) {
  const locale = i18n.global.locale.value
  let formatter = relativeTimeFormatters.get(locale)
  if (!formatter) {
    formatter = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
    relativeTimeFormatters.set(locale, formatter)
  }

  const date = new Date(d)
  const now = new Date()
  const diffMs = date.getTime() - now.getTime()

  const isSameDay =
    date.getFullYear() === now.getFullYear() &&
    date.getMonth() === now.getMonth() &&
    date.getDate() === now.getDate()

  // now
  if (diffMs === 0) return formatter.format(0, 'second')

  const units: { unit: Intl.RelativeTimeFormatUnit; threshold: number }[] = [
    { unit: 'year', threshold: 365 * 24 * 60 * 60 * 1000 },
    { unit: 'month', threshold: 30 * 24 * 60 * 60 * 1000 },
    { unit: 'day', threshold: 24 * 60 * 60 * 1000 },
    { unit: 'hour', threshold: 60 * 60 * 1000 },
    { unit: 'minute', threshold: 60 * 1000 },
    { unit: 'second', threshold: 1000 },
  ]

  for (const { unit, threshold } of units) {
    if (unit === 'day' && isSameDay) continue
    const amount = Math.round(diffMs / threshold)
    if (Math.abs(amount) > 0) return formatter.format(amount, unit)
  }

  return formatter.format(Math.round(diffMs / 1000), 'second')
}

export function formatDate(timestamp: number | string, format: string) {
  const date = new Date(timestamp)

  const map: Record<string, any> = {
    YYYY: date.getFullYear(),
    MM: String(date.getMonth() + 1).padStart(2, '0'),
    DD: String(date.getDate()).padStart(2, '0'),
    HH: String(date.getHours()).padStart(2, '0'),
    mm: String(date.getMinutes()).padStart(2, '0'),
    ss: String(date.getSeconds()).padStart(2, '0'),
  }

  return format.replace(/YYYY|MM|DD|HH|mm|ss/g, (matched) => map[matched])
}

export function formatProxyHost(host: string) {
  return host.includes(':') && !host.startsWith('[') ? `[${host}]` : host
}
