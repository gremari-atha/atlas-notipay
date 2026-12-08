const zone = "Asia/Jakarta"
const dateFormat = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: zone })

function parsed(value: string | null | undefined) {
  if (!value) return null
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

export function formatDate(value: string | null | undefined) {
  const date = parsed(value)
  if (!date) return value ? "Waktu tidak valid" : "Belum tersedia"
  return dateFormat.formatToParts(date).map(part => part.type === "month" ? part.value[0].toUpperCase() + part.value.slice(1) : part.value).join("")
}

export function formatDateTime(value: string | null | undefined, seconds = false) {
  const date = parsed(value)
  if (!date) return value ? "Waktu tidak valid" : "Belum tersedia"
  const time = new Intl.DateTimeFormat("id-ID", { timeZone: zone, hour: "2-digit", minute: "2-digit", ...(seconds ? { second: "2-digit" } : {}), hourCycle: "h23" }).format(date)
  return `${formatDate(value)}, ${time} WIB`
}

// For datetime-local controls, convert the instant rather than removing its offset.
export function inputWIB(value?: string) {
  const date = parsed(value)
  return date ? new Date(date.getTime() + 7 * 60 * 60 * 1000).toISOString().slice(0, 16) : ""
}
