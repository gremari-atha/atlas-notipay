import { useRef, useState } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"

export type Provider = "gopay"
export const providerLabel = (provider: string) => provider === "gopay" ? "GoPay" : "Provider tidak didukung"
type Auth = { id: string; provider: Provider; state: string; failure: string; failure_detail?: { stage: string; cause: string; http_status?: number }; connection_id?: string; merchants: { id: string; name: string }[] | null }
const failures: Record<string, string> = {
  captcha_required: "Provider meminta CAPTCHA. Selesaikan di portal resmi; Notipay tidak melewati CAPTCHA.",
  reauth_required: "Sesi akun provider sudah berakhir. Hubungkan ulang akun yang sama.",
  temporary_failure: "Provider sementara tidak dapat diakses. Ini bukan bukti logout.",
  provider_rejected: "Provider menolak langkah ini. Periksa nomor atau OTP; jangan mengulang pengiriman OTP terus-menerus.",
  no_merchant: "Tidak ada merchant/outlet yang dapat dipilih pada akun ini. Tidak ada koneksi yang disimpan.",
  recovery_required: "OTP mungkin sudah digunakan, tetapi autentikasi belum selesai. Jangan kirim ulang OTP ini; periksa status, lalu mulai autentikasi baru jika tetap gagal.",
}

// Deliberately no nested form: this control is also composed inside Merchant forms.
export function ProviderAuth({ prefix, admin = false, connectionID, disabled = false, onConnected }: { prefix: string; admin?: boolean; connectionID?: string; disabled?: boolean; onConnected?: (id: string, provider: Provider) => void }) {
  const provider = "gopay"
  const [auth, setAuth] = useState<Auth | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const [selection, setSelection] = useState("")
  const key = useRef<string | null>(null)
  const container = useRef<HTMLDivElement>(null)
  const base = admin ? "/api/v1/admin/provider-auth" : "/api/v1/provider-auth"
  const value = (name: string) => (container.current?.querySelector<HTMLInputElement>(`[data-provider-field="${name}"]`)?.value ?? "")
  function clearSecrets() { container.current?.querySelectorAll<HTMLInputElement>("input[type=password]").forEach(input => { input.value = "" }) }
  async function send(action: string) {
    if (busy || disabled) return
    setBusy(true); setError("")
    try {
      key.current ??= crypto.randomUUID()
      const body = action === "start" ? { provider, phone: value("phone"), connection_id: connectionID, same_account_confirmed: !connectionID || value("confirm") === "AKUN SAMA" }
        : action === "verify" ? { otp: value("otp") }
          : { merchant_id: selection }
      const path = action === "start" ? base : `${base}/${auth!.id}/${action}`
      const response = await fetch(path, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "Idempotency-Key": key.current }, body: JSON.stringify(body), signal: AbortSignal.timeout(70000) })
      const result = await response.json()
      if (!response.ok) throw new Error(result.error?.message ?? "Autentikasi belum berhasil.")
      const next: Auth = result.data
      setAuth(next); setSelection("")
      if (next.failure) setError(failures[next.failure] ?? `Autentikasi belum selesai (${next.failure}).`)
      clearSecrets()
      if (next.state === "complete" && next.connection_id) onConnected?.(next.connection_id, provider)
    } catch (error) { setError(error instanceof Error ? error.message : "Hasil belum diketahui. Periksa status sebelum mencoba lagi.") }
    finally { clearSecrets(); setBusy(false) }
  }
  async function refresh() {
    if (!auth || busy) return
    setBusy(true)
    try { const response = await fetch(`${base}/${auth.id}`, { credentials: "same-origin", cache: "no-store" }); const result = await response.json(); if (!response.ok) throw new Error(result.error?.message); setAuth(result.data); setError(result.data.failure ? failures[result.data.failure] ?? `Autentikasi belum selesai (${result.data.failure}).` : ""); if (result.data.state === "complete" && result.data.connection_id) onConnected?.(result.data.connection_id, provider) }
    catch { setError("Status autentikasi belum tersedia.") } finally { setBusy(false) }
  }
  const field = (name: string, label: string, type = "text", help?: string) => <Field data-disabled={disabled || busy}><FieldLabel htmlFor={`${prefix}-${name}`}>{label}</FieldLabel><Input id={`${prefix}-${name}`} data-provider-field={name} type={type} autoComplete="off" disabled={disabled || busy} maxLength={name === "otp" ? 10 : 32} />{help && <FieldDescription>{help}</FieldDescription>}</Field>
  const label = providerLabel(provider)
  const scopeLabel = "Pilih merchant/outlet GoPay"
  // This group has no responsive fields. Avoid nested size containment collapsing
  // the completed, input-free step inside an outer fieldset (browser regression test).
  return <div ref={container} className="flex flex-col gap-4"><FieldGroup className="[container-type:normal]">
    {error && <Alert variant="destructive"><AlertTitle>Koneksi belum selesai</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    {auth?.failure_detail && <p role="status">Diagnosis aman: tahap {auth.failure_detail.stage} · sebab {auth.failure_detail.cause}{auth.failure_detail.http_status ? ` · HTTP ${auth.failure_detail.http_status}` : ""}. Jangan kirim ulang OTP yang sama.</p>}
    {!auth && <>
      {field("phone", "Nomor akun GoPay Merchant", "tel", "Gunakan nomor akun merchant yang dapat menerima OTP. Atlas hanya menyediakan GoPay; tidak perlu menyalin access token.")}
      {connectionID && field("confirm", "Konfirmasi akun untuk hubungkan ulang", "text", "Ketik AKUN SAMA. Akun berbeda harus memakai koneksi baru.")}
      <Button type="button" disabled={disabled || busy} onClick={() => void send("start")}>{busy ? "Menghubungkan…" : connectionID ? "Hubungkan ulang" : "Hubungkan akun"}</Button>
    </>}
    {auth?.state === "awaiting_challenge" && <>{field("otp", `OTP ${label}`, "password")}<Button type="button" disabled={busy || disabled} onClick={() => void send("verify")}>Verifikasi OTP</Button></>}
    {auth?.state === "selecting_merchant" && <><Field><FieldLabel htmlFor={`${prefix}-scope`}>{scopeLabel}</FieldLabel><NativeSelect id={`${prefix}-scope`} value={selection} disabled={busy || disabled} onChange={event => setSelection(event.target.value)}><NativeSelectOption value="">Pilih secara eksplisit</NativeSelectOption>{auth.merchants?.map(choice => <NativeSelectOption key={choice.id} value={choice.id}>{choice.name || choice.id} · {choice.id}</NativeSelectOption>)}</NativeSelect></Field><Button type="button" disabled={!selection || busy || disabled} onClick={() => void send("select_merchant")}>Gunakan pilihan</Button></>}
    {auth && <><p role="status">{auth.state === "complete" ? "Sesi provider tersimpan. Akses transaksi belum dinyatakan sehat sampai pengecekan berhasil." : `Tahap: ${auth.state}`}</p><div className="flex flex-wrap gap-3"><Button type="button" variant="outline" disabled={busy} onClick={() => void refresh()}>Periksa status autentikasi</Button>{["failed", "expired", "complete"].includes(auth.state) && <Button type="button" variant="outline" disabled={busy} onClick={() => { clearSecrets(); setAuth(null); key.current = null; setError("") }}>Mulai autentikasi baru</Button>}</div></>}
    <FieldDescription>Login dan pengecekan GoPay memakai HTTP langsung, tanpa ekstensi browser. Atlas mencoba refresh bila kredensial ditolak. Sesi dicabut, OTP baru atau CAPTCHA tetap memerlukan tindakan pemilik; pemulihan setelah logout belum diverifikasi live.</FieldDescription>
  </FieldGroup></div>
}
