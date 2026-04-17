// 默认日期时间格式
const DEFAULT_FORMAT = 'YYYY-MM-DD HH:mm:ss'

/**
 * 将时间戳（秒或毫秒）转换为格式化的日期字符串
 * @param timestamp 时间戳（秒或毫秒）
 * @param format 输出格式，默认为 YYYY-MM-DD HH:mm:ss
 * @returns 格式化后的日期字符串
 */
export function timestampToStr(timestamp: number, format: string = DEFAULT_FORMAT): string {
  // 自动判断是秒还是毫秒：小于 1e10 认为是秒
  const ts = timestamp < 1e10 ? timestamp * 1000 : timestamp
  const date = new Date(ts)

  if (isNaN(date.getTime())) {
    return ''
  }

  const pad = (n: number) => String(n).padStart(2, '0')

  const map: Record<string, string> = {
    'YYYY': String(date.getFullYear()),
    'MM': pad(date.getMonth() + 1),
    'DD': pad(date.getDate()),
    'HH': pad(date.getHours()),
    'mm': pad(date.getMinutes()),
    'ss': pad(date.getSeconds()),
  }

  return format.replace(/YYYY|MM|DD|HH|mm|ss/g, (key) => map[key])
}

/**
 * 将日期字符串转换为毫秒级时间戳
 * @param str 日期字符串（如 2024-01-01 12:00:00）
 * @returns 毫秒时间戳，转换失败返回 NaN
 */
export function strToTimestamp(str: string): number {
  const date = new Date(str)
  return date.getTime()
}
