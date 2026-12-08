import { useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { formatDateTime } from "@/lib/date-format"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldSet, FieldLegend } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { saveGlobalSettings, type GlobalSettings } from "@/lib/global-settings"
import { AuthError } from "@/lib/session"
import { AdminDisclosure } from "@/components/admin-disclosure"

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
    { name: "rate_percent", label: "Tarif biaya layanan (%)", value: rate, change: setRate, max: 128, help: "Gunakan titik, maksimal 6 angka desimal. Tarif 0 diperbolehkan." },
    { name: "payment_expiry_seconds", label: "Batas pembayaran (detik)", value: expiry, change: setExpiry, max: 20, help: "Detik bulat positif; 900 detik = 15 menit. Jendela pengecekan tetap 2 menit, bukan tambahan waktu membayar." },
    { name: "reason", label: "Alasan perubahan", value: reason, change: setReason, max: 500, help: "Wajib untuk audit, hanya untuk Admin." },
  ]
  const groups = [{ title: "Aturan transaksi baru", fields: fields.slice(0, 2) }, { title: "Catatan perubahan", fields: fields.slice(2) }]
  return <form onSubmit={submit} noValidate autoComplete="off" className="flex flex-col gap-6">
    <p>Tarif dan batas pembayaran hanya berlaku untuk transaksi baru. Transaksi yang sudah dibuat tetap menggunakan pengaturan saat dibuat.</p>
    <FieldGroup>
      {saved && <p role="status">Pengaturan tersimpan. Versi {current.version} berlaku untuk transaksi baru dan tarif publik.</p>}
      {error && <Alert variant="destructive"><AlertTitle>Pengaturan belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {groups.map(group => <FieldSet key={group.title}><FieldLegend>{group.title}</FieldLegend><FieldGroup>{group.fields.map(field => <Field key={field.name} data-invalid={!!error?.fields[field.name]} data-disabled={pending || reloadRequired}>
        <FieldLabel htmlFor={`settings-${field.name}`}>{field.label}</FieldLabel>
        <Input id={`settings-${field.name}`} name={field.name} value={field.value} onChange={event => { field.change(event.target.value); setSaved(false) }} maxLength={field.max} inputMode={field.name === "rate_percent" ? "decimal" : field.name === "payment_expiry_seconds" ? "numeric" : undefined} disabled={pending || reloadRequired} aria-invalid={!!error?.fields[field.name]} aria-describedby={`settings-${field.name}-help${error?.fields[field.name] ? ` settings-${field.name}-error` : ""}`} />
        <FieldDescription id={`settings-${field.name}-help`}>{field.help}</FieldDescription>
        {error?.fields[field.name] && <FieldError id={`settings-${field.name}-error`}>{error.fields[field.name]}</FieldError>}
      </Field>)}</FieldGroup></FieldSet>)}
      <p className="text-sm text-muted-foreground">Jika respons simpan hilang atau versi berubah, muat ulang untuk membaca hasil tersimpan sebelum membuat perubahan lain. Jangan menimpa konfigurasi yang belum diperiksa.</p>
      <div className="flex flex-wrap gap-3"><Button type="submit" disabled={pending || reloadRequired}>{pending ? "Menyimpan…" : "Simpan pengaturan"}</Button><Button type="button" variant="outline" disabled={pending || reloadRequired} onClick={() => { setRate(current.rate_percent); setExpiry(String(current.payment_expiry_seconds)); setReason(""); setError(null); setSaved(false) }}>Batalkan perubahan</Button></div>
      <a href="/admin/pengaturan" className="underline">Muat ulang pengaturan</a>
    </FieldGroup>
    <AdminDisclosure title="Riwayat pengaturan"><p data-testid="settings-version" className="text-sm text-muted-foreground">Versi {current.version} · {formatDateTime(current.updated_at, true)} · actor {current.updated_by}</p><a href="/admin/audit" className="underline">Periksa audit perubahan</a></AdminDisclosure>
  </form>
}
