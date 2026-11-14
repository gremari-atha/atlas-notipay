import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { AuthError } from "@/lib/session"

export type APIKey = { id: string; name: string; prefix: string; created_at: string; revoked_at: string | null }
export type CreatedAPIKey = APIKey & { secret: string }

// Only safe key identities enter SSR/loader data. Creation goes directly from
// the browser to Go; its one-time secret is never persisted in router data.
export const readAPIKeys = createServerFn({ method: "GET" }).handler(async (): Promise<APIKey[]> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("API key belum tersedia.")
  const items: APIKey[] = []
  let after = ""
  do {
    const url = new URL("/api/v1/dashboard/api-keys", process.env.API_INTERNAL_URL)
    if (after) url.searchParams.set("after", after)
    const response = await fetch(url, {
      headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
    })
    if (!response.ok) throw new Error("API key belum tersedia atau akses akun dibatasi.")
    const page: APIKey[] = (await response.json()).data
    items.push(...page)
    if (page.length < 100) break
    after = page[page.length - 1].id
  } while (after)
  return items
})

export async function apiKeyAction<T extends APIKey>(path: string, input: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(`/api/v1/dashboard/api-keys${path}`, {
      method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input), cache: "no-store", signal: AbortSignal.timeout(10000),
    })
  } catch {
    throw new AuthError("network_error", "Hasil belum dipastikan. Muat ulang daftar dan cabut key yang belum pasti sebelum membuat key baru. Secret tidak dapat dibaca ulang.")
  }
  const result = await response.json()
  if (!response.ok) throw new AuthError(result.error.code, result.error.message, result.error.fields)
  return result.data
}
