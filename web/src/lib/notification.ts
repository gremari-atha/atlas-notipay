export type UserNotification = {
  id: string; kind: string; title: string; body: string; link: string
  created_at: string; read_at: string | null; object_state: "available" | "archived" | "unavailable"
}
export type NotificationPage = { items: UserNotification[]; unread_count: number; next_cursor: string; pruned_count: number }
export const notificationBase = "/api/v1/dashboard/notifications"

export async function notificationRequest<T>(path: string, signal?: AbortSignal, method: "GET" | "POST" = "GET"): Promise<T> {
  const response = await fetch(notificationBase + path, {
    method, credentials: "same-origin", cache: "no-store",
    ...(method === "POST" ? { headers: { "Content-Type": "application/json" }, body: "{}" } : {}),
    signal: signal ? AbortSignal.any([signal, AbortSignal.timeout(10000)]) : AbortSignal.timeout(10000),
  })
  const result = await response.json()
  if (!response.ok) throw new Error(result.error?.message ?? "Notifikasi belum tersedia.")
  return result.data
}
