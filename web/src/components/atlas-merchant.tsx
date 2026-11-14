import { useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { QRISInput } from "@/components/qris-input"
import { merchantFormBody, merchantRequest, type Merchant } from "@/lib/merchant"
import { AuthError } from "@/lib/session"

export function AtlasMerchantForm({ initial }: { initial: Merchant | null }) {
  const [merchant, setMerchant] = useState(initial)
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(false)
  const [saved, setSaved] = useState(false)
  const [qrisBlocked, setQRISBlocked] = useState(false)
  const locked = !!merchant?.has_active_payments
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || qrisBlocked) return
    const form = event.currentTarget
    const values = new FormData(form)
    if (locked && merchant) { values.set("qris_payload", merchant.qris_payload); values.set("outlet_filter", merchant.outlet_filter) }
    setPending(true); setSaved(false); setError(null)
    try {
      const extra = { provider: "shopeepay", connection_id: merchant?.connection.id ?? "", provider_token: String(values.get("provider_token") ?? ""), reason: String(values.get("reason") ?? ""), same_account_confirmed: values.get("same_account_confirmed") === "AKUN SAMA", new_connection: values.get("new_connection") === "KONEKSI BARU" }
      const body = merchantFormBody(values, true, extra)
      const result = await merchantRequest<Merchant>("/api/v1/admin/atlas-merchant", "PUT", body)
      setMerchant(result); setSaved(true)
      for (const name of ["provider_token", "same_account_confirmed", "new_connection"]) {
        const input = form.elements.namedItem(name)
        if (input instanceof HTMLInputElement) input.value = ""
      }
    } catch (error) { setError(error instanceof AuthError ? error : new AuthError("network_error", "Penyimpanan belum dipastikan. Muat ulang sebelum mencoba lagi.")) }
    finally { setPending(false) }
  }
  const fields = [
    { name: "name", label: "Nama Merchant", value: merchant?.name ?? "Merchant Atlas", max: 100 },
    { name: "code", label: "Kode Merchant", value: merchant?.code ?? "atlas", max: 64, readOnly: !!merchant },
    { name: "outlet_filter", label: "Filter outlet (opsional)", value: merchant?.outlet_filter ?? "", max: 255, locked },
    { name: "unique_code_min", label: "Minimum Kode unik", value: merchant?.unique_code_min ?? "0", numeric: true },
    { name: "unique_code_max", label: "Maksimum Kode unik", value: merchant?.unique_code_max ?? "999", numeric: true },
    { name: "whatsapp", label: "WhatsApp bantuan Atlas", value: merchant?.whatsapp ?? "", type: "tel" },
    { name: "reason", label: "Alasan perubahan", value: "", max: 1000 },
  ]
  return <Card>
    <CardHeader><CardTitle>Merchant Atlas</CardTitle><CardDescription>Satu Merchant dengan koneksi milik platform, bukan milik Pengguna. Token disimpan terenkripsi dan tidak diuji saat menyimpan. Setiap perubahan diaudit.</CardDescription></CardHeader>
    <CardContent><form id="atlas-merchant-form" onSubmit={submit} noValidate autoComplete="off"><FieldGroup>
      {saved && <p role="status">Merchant Atlas tersimpan. Kredensial belum diuji; kesiapan bukan verifikasi kepemilikan QRIS.</p>}
      {error && <Alert variant="destructive"><AlertTitle>Konfigurasi belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {merchant && <p>Koneksi platform: <span className="break-all">{merchant.connection.id}</span> · {merchant.connection.status} · token ********</p>}
      {fields.map(field => <Field key={field.name} data-disabled={pending || field.locked} data-invalid={!!error?.fields[field.name]}>
        <FieldLabel htmlFor={`atlas-${field.name}`}>{field.label}</FieldLabel>
        <Input id={`atlas-${field.name}`} name={field.name} defaultValue={field.value} readOnly={field.readOnly} disabled={pending || field.locked} type={field.type ?? "text"} inputMode={field.numeric ? "numeric" : undefined} maxLength={field.max} aria-invalid={!!error?.fields[field.name]} />
        {error?.fields[field.name] && <FieldError>{error.fields[field.name]}</FieldError>}
      </Field>)}
      <QRISInput initialValue={merchant?.qris_payload} disabled={pending || locked} fieldError={error?.fields.qris_payload} onBlockedChange={setQRISBlocked} />
      <Field data-disabled={pending} data-invalid={!!error?.fields.provider_token}>
        <FieldLabel htmlFor="atlas-token">Token ShopeePay</FieldLabel>
        <Input id="atlas-token" name="provider_token" type="password" autoComplete="new-password" maxLength={8192} disabled={pending} aria-invalid={!!error?.fields.provider_token} />
        <FieldDescription>Wajib saat membuat koneksi. Kosongkan untuk mempertahankan token tersimpan; token tidak dapat dibaca ulang.</FieldDescription>
        {error?.fields.provider_token && <FieldError>{error.fields.provider_token}</FieldError>}
      </Field>
      {merchant && <>
        <Field data-disabled={pending} data-invalid={!!error?.fields.same_account_confirmed}>
          <FieldLabel htmlFor="atlas-confirm">Konfirmasi akun provider</FieldLabel><Input id="atlas-confirm" name="same_account_confirmed" disabled={pending} aria-invalid={!!error?.fields.same_account_confirmed} />
          <FieldDescription>Ketik AKUN SAMA hanya saat memperbarui token akun provider yang sama. Namespace dan bukti lama dipertahankan.</FieldDescription>
          {error?.fields.same_account_confirmed && <FieldError>{error.fields.same_account_confirmed}</FieldError>}
        </Field>
        <Field data-disabled={pending || locked}>
          <FieldLabel htmlFor="atlas-new-connection">Koneksi platform baru (opsional)</FieldLabel><Input id="atlas-new-connection" name="new_connection" disabled={pending || locked} />
          <FieldDescription>Untuk akun provider berbeda, ketik KONEKSI BARU dan isi token baru. Hanya setelah seluruh transaksi aktif selesai; riwayat mempertahankan sumber lama.</FieldDescription>
        </Field>
      </>}
      {locked && <p>QRIS, filter outlet, dan koneksi dikunci selama ada transaksi aktif. Nama serta kontak baru hanya berlaku pada transaksi berikutnya.</p>}
    </FieldGroup></form></CardContent>
    <CardFooter><Button form="atlas-merchant-form" type="submit" disabled={pending || qrisBlocked}>{pending ? "Menyimpan…" : "Simpan Merchant Atlas"}</Button></CardFooter>
  </Card>
}
