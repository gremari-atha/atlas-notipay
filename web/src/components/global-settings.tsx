import { useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { saveGlobalSettings, type GlobalSettings } from "@/lib/global-settings"
import { AuthError } from "@/lib/session"

export function GlobalSettingsForm({ initial }: { initial: GlobalSettings }) {
  const [current, setCurrent] = useState(initial)
  const [rate, setRate] = useState(initial.rate_percent)
  const [expiry, setExpiry] = useState(String(initial.payment_expiry_seconds))
  const [reason, setReason] = useState("")
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(false)
  const [saved, setSaved] = useState(false)
  const reloadRequired = !!error && error.code !== "validation_error"
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || reloadRequired) return
    setPending(true); setSaved(false); setError(null)
    try {
      const result = await saveGlobalSettings(rate, expiry, current.version, reason)
      setCurrent(result); setRate(result.rate_percent); setExpiry(String(result.payment_expiry_seconds)); setReason(""); setSaved(true)
    } catch (error) {
      setError(error instanceof AuthError ? error : new AuthError("network_error", "Muat ulang untuk memeriksa hasil penyimpanan."))
    } finally { setPending(false) }
  }
  const fields = [
    { name: "rate_percent", label: "Tarif biaya layanan (%)", value: rate, change: setRate, max: 128, help: "String decimal 0–999.999999 dengan titik, maksimal 6 angka pecahan. Tarif nol diperbolehkan; tanpa biaya minimum tersembunyi." },
    { name: "payment_expiry_seconds", label: "Batas pembayaran (detik)", value: expiry, change: setExpiry, max: 20, help: "Durasi bulat 1–2147483647 detik. Nilai awal 900 detik = 15 menit. Jendela penyelesaian pengecekan tetap 2 menit, bukan tambahan waktu membayar." },
    { name: "reason", label: "Alasan perubahan", value: reason, change: setReason, max: 500, help: "Alasan internal wajib, dicatat bersama versi, waktu, dan actor pada audit Admin." },
  ]
  return <form onSubmit={submit} noValidate autoComplete="off" className="flex flex-col gap-6">
    <p>Hanya berlaku untuk transaksi berikutnya. Tarif, biaya, QRIS, dan deadline pembayaran yang sudah dibuat tidak berubah, termasuk saat retry. Tidak ada override per Pengguna atau Merchant.</p>
    <p data-testid="settings-version" className="text-sm text-muted-foreground">Versi {current.version} · {new Date(current.updated_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB · actor {current.updated_by}</p>
    <FieldGroup>
      {saved && <p role="status">Pengaturan tersimpan. Versi {current.version} berlaku untuk transaksi baru dan tarif publik.</p>}
      {error && <Alert variant="destructive"><AlertTitle>Pengaturan belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {fields.map(field => <Field key={field.name} data-invalid={!!error?.fields[field.name]} data-disabled={pending || reloadRequired}>
        <FieldLabel htmlFor={`settings-${field.name}`}>{field.label}</FieldLabel>
        <Input id={`settings-${field.name}`} name={field.name} value={field.value} onChange={event => { field.change(event.target.value); setSaved(false) }} maxLength={field.max} inputMode={field.name === "rate_percent" ? "decimal" : field.name === "payment_expiry_seconds" ? "numeric" : undefined} disabled={pending || reloadRequired} aria-invalid={!!error?.fields[field.name]} aria-describedby={`settings-${field.name}-help${error?.fields[field.name] ? ` settings-${field.name}-error` : ""}`} />
        <FieldDescription id={`settings-${field.name}-help`}>{field.help}</FieldDescription>
        {error?.fields[field.name] && <FieldError id={`settings-${field.name}-error`}>{error.fields[field.name]}</FieldError>}
      </Field>)}
      <Button type="submit" disabled={pending || reloadRequired}>{pending ? "Menyimpan…" : "Simpan pengaturan"}</Button>
      <a href="/admin/pengaturan" className="underline">Muat ulang pengaturan</a>
    </FieldGroup>
  </form>
}
