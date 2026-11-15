import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import type { Merchant } from "@/lib/merchant"
import type { PlatformSummary } from "@/lib/admin-operations"

export type AdminDashboard = {
  authenticated: true
  totp_initialized: true
  generation: number
  expires_at: string
  summary: PlatformSummary
  audit: { id: number; actor: string; action: string; occurred_at: string; target: string; reason: string; result: string }[]
}

export const readAdmin = createServerFn({ method: "GET" }).handler(async (): Promise<AdminDashboard | null> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Layanan Admin belum tersedia.")
  const response = await fetch(new URL("/api/v1/admin/dashboard", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" },
    cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (response.status === 401) return null
  if (!response.ok) throw new Error("Layanan Admin belum tersedia.")
  return (await response.json()).data
})

export async function adminAction(operation: "login" | "logout", input: unknown = {}) {
  const response = await fetch(`/api/v1/admin/auth/${operation}`, {
    method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input), signal: AbortSignal.timeout(10000),
  })
  const body = await response.json()
  if (!response.ok) throw new Error(body.error.message)
}

export const readAtlasMerchant = createServerFn({ method: "GET" }).handler(async (): Promise<Merchant | null> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Konfigurasi Atlas belum tersedia.")
  const response = await fetch(new URL("/api/v1/admin/atlas-merchant", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (!response.ok) throw new Error("Konfigurasi Atlas belum dapat dimuat atau sesi Admin berakhir.")
  return (await response.json()).data
})
