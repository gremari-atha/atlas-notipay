import { AuthError } from "@/lib/session"

// All idempotent Admin mutations retain the original input/key on an uncertain
// response. Feature modules own their intent, not another copy of HTTP transport.
export async function adminRequest<T>(path: string, input?: object, key?: string): Promise<T> {
  try {
    const response = await fetch(`/api/v1/admin/${path}`, {
      method: input ? "POST" : "GET", credentials: "same-origin", cache: "no-store",
      headers: input ? { "Content-Type": "application/json", "Idempotency-Key": key! } : undefined,
      body: input ? JSON.stringify(input) : undefined, signal: AbortSignal.timeout(10000),
    })
    const body = await response.json()
    if (!response.ok) throw new AuthError(body.error.code, body.error.message, body.error.fields)
    return body.data
  } catch (error) {
    if (error instanceof AuthError) throw error
    throw new AuthError("network_error", "Respons belum dipastikan. Ulangi dengan input dan key yang sama; tindakan tersimpan tidak dibuat ulang.")
  }
}
