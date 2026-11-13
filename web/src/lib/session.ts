import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { redirect } from "@tanstack/react-router"

export type Account = {
  id: string
  email: string
  login_method: "password" | "google"
  email_verified: boolean
  onboarding_complete: boolean
  payments_blocked: boolean
  credit_balance: number
  next_path: "/verifikasi-email" | "/onboarding" | "/dashboard"
}

// SSR forwards only the caller's cookie. Go remains the authentication authority;
// the frontend has neither database access nor a second session implementation.
export const readSession = createServerFn({ method: "GET" }).handler(async (): Promise<Account | null> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Layanan akun belum tersedia.")
  const response = await fetch(new URL("/api/v1/auth/me", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" },
    cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (response.status === 401) return null
  if (!response.ok) throw new Error("Layanan akun belum tersedia atau akses akun dibatasi.")
  return (await response.json()).data
})

export async function requireAccount(destination: Account["next_path"]) {
  const user = await readSession()
  if (!user) throw redirect({ to: "/masuk" })
  if (user.next_path !== destination) throw redirect({ href: user.next_path })
  return { user }
}

export class AuthError extends Error {
  constructor(public code: string, message: string, public fields: Record<string, string> = {}) { super(message) }
}

export async function accountAction<T = Account>(operation: string, input: unknown = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch(`/api/v1/auth/${operation}`, {
      method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input), signal: AbortSignal.timeout(10000),
    })
  } catch {
    throw new AuthError("network_error", "Koneksi terputus. Coba lagi; akun dan bonus yang sudah tersimpan tidak dibuat ulang.")
  }
  const body = await response.json()
  if (!response.ok) throw new AuthError(body.error.code, body.error.message, body.error.fields)
  return body.data
}
