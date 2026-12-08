import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { AuthError } from "@/lib/session"
import type { Payment } from "@/lib/payment"

export type PurchasePage = {
  available: boolean; merchant_name: string; whatsapp: string
  history: { items: Payment[]; next_cursor: string }
}

export const readPurchases = createServerFn({ method: "GET" }).handler(async (): Promise<PurchasePage> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Pembelian Kredit belum tersedia.")
  const response = await fetch(new URL("/api/v1/dashboard/credit-purchases", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (!response.ok) throw new Error("Pembelian Kredit belum dapat dimuat atau akses akun dibatasi.")
  return (await response.json()).data
})

export async function createPurchase(key: string, amount: number): Promise<Payment> {
  let response: Response
  try {
    response = await fetch("/api/v1/dashboard/credit-purchases", {
      method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "Idempotency-Key": key },
      body: JSON.stringify({ amount }), signal: AbortSignal.timeout(10000),
    })
  } catch { throw new AuthError("network_error", "Koneksi terputus. Coba periksa kembali pembelian yang sama; pembelian yang tersimpan tidak dibuat ulang.") }
  const result = await response.json()
  if (!response.ok) throw new AuthError(result.error.code, result.error.message, result.error.fields)
  return result.data
}
