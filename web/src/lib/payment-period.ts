import { inputWIB } from "@/lib/date-format"

export function periodBounds(preset: string, now = new Date()) {
  const today = inputWIB(now.toISOString()).slice(0, 10)
  const start = new Date(`${today}T00:00:00+07:00`)
  const end = new Date(start.getTime() + 86400000)
  if (preset === "week") start.setTime(start.getTime() - 6 * 86400000)
  if (preset === "month") {
    const [year, month] = today.split("-").map(Number)
    const nextMonth = new Date(Date.UTC(year, month, 1)).toISOString().slice(0, 10)
    return { created_from: `${today.slice(0, 7)}-01T00:00:00+07:00`, created_before: `${nextMonth}T00:00:00+07:00` }
  }
  return { created_from: `${inputWIB(start.toISOString()).slice(0, 10)}T00:00:00+07:00`, created_before: `${inputWIB(end.toISOString()).slice(0, 10)}T00:00:00+07:00` }
}

export function calendarBounds(from: string, through: string) {
  const end = through ? new Date(`${through}T00:00:00+07:00`) : null
  return {
    ...(from ? { created_from: `${from}T00:00:00+07:00` } : {}),
    ...(end ? { created_before: `${inputWIB(new Date(end.getTime() + 86400000).toISOString()).slice(0, 10)}T00:00:00+07:00` } : {}),
  }
}
