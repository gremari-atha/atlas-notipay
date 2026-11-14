import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { AuthError } from "@/lib/session"

export type GlobalSettings = {
  rate_percent: string
  payment_expiry_seconds: number
  version: number
  updated_at: string
  updated_by: string
}

export const readAdminSettings = createServerFn({ method: "GET" }).handler(async (): Promise<GlobalSettings> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Pengaturan belum tersedia.")
  const response = await fetch(new URL("/api/v1/admin/settings", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (!response.ok) throw new Error("Pengaturan belum dapat dimuat atau sesi Admin berakhir.")
  return (await response.json()).data
})

export async function saveGlobalSettings(rate: string, expiry: string, version: number, reason: string): Promise<GlobalSettings> {
  if (!/^-?[0-9]+$/.test(expiry) || !Number.isSafeInteger(Number(expiry))) {
    throw new AuthError("validation_error", "Periksa durasi pembayaran.", { payment_expiry_seconds: "Isi durasi bulat 1–2147483647 detik." })
  }
  try {
    const response = await fetch("/api/v1/admin/settings", {
      method: "PUT", credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ rate_percent: rate, payment_expiry_seconds: Number(expiry), version, reason }), signal: AbortSignal.timeout(10000),
    })
    const body = await response.json()
    if (!response.ok) throw new AuthError(body.error.code, body.error.message, body.error.fields)
    return body.data
  } catch (error) {
    if (error instanceof AuthError) throw error
    throw new AuthError("network_error", "Penyimpanan belum dipastikan. Muat ulang untuk membaca pengaturan terbaru sebelum menyimpan kembali.")
  }
}
