import { createIsomorphicFn } from "@tanstack/react-start"
import { readSession, type Account } from "@/lib/session"

export type NavigationSession = { status: "authenticated"; user: Account } | { status: "guest" | "error" | "loading" }

// The same backend session endpoint is authoritative in SSR and in the browser.
// Only 401 means guest; a failed check must never advertise a known guest state.
const currentAccount = createIsomorphicFn()
  .server(() => readSession())
  .client(async (): Promise<Account | null> => {
    const response = await fetch("/api/v1/auth/me", { credentials: "same-origin", cache: "no-store", signal: AbortSignal.timeout(5000) })
    if (response.status === 401) return null
    if (!response.ok) throw new Error("Sesi belum dapat diperiksa.")
    return (await response.json()).data
  })

export async function readNavigationSession(): Promise<NavigationSession> {
  try {
    const user = await currentAccount()
    if (user === null) return { status: "guest" }
    if (!user || typeof user.id !== "string" || typeof user.email !== "string" || !["password", "google"].includes(user.login_method) || typeof user.email_verified !== "boolean" || typeof user.onboarding_complete !== "boolean" || !["/verifikasi-email", "/onboarding", "/dashboard"].includes(user.next_path)) throw new Error("Respons sesi tidak valid.")
    return { status: "authenticated", user }
  } catch { return { status: "error" } }
}
