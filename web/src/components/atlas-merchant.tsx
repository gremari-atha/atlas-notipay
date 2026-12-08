import { useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldSet, FieldLegend } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { QRISInput } from "@/components/qris-input"
import { merchantFormBody, merchantRequest, type Merchant } from "@/lib/merchant"
import { AuthError } from "@/lib/session"
import { connectionStatus } from "@/components/provider-connection"
import { ProviderAuth, type Provider } from "@/components/provider-auth"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { AtlasConnectionPicker, AtlasDedicatedPicker, type InternalSelection } from "@/components/atlas-connection-picker"

export function AtlasMerchantForm({ initial }: { initial: Merchant | null }) {
  const [merchant, setMerchant] = useState(initial)
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(false)
  const [saved, setSaved] = useState(false)
  const [qrisBlocked, setQRISBlocked] = useState(false)
  const locked = !!merchant?.has_active_payments
  const [connected, setConnected] = useState<{id: string; provider: Provider} | null>(null)
  const [differentAccount, setDifferentAccount] = useState(false)
  const [source, setSource] = useState<"dedicated" | "internal_user">(initial?.connection_source ?? "dedicated")
  const [internal, setInternal] = useState<InternalSelection | null>(null)
  const [changingInternal, setChangingInternal] = useState(false)
  const savedSource = merchant?.connection_source ?? "dedicated"
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || qrisBlocked) return
    const form = event.currentTarget
    const values = new FormData(form)
    if (locked && merchant) { values.set("qris_payload", merchant.qris_payload); values.set("outlet_filter", merchant.outlet_filter) }
    setPending(true); setSaved(false); setError(null)
    try {
      if (source === "dedicated" && (differentAccount || savedSource !== "dedicated") && !connected) throw new AuthError("validation_error", "Hubungkan akun GoPay platform yang baru terlebih dahulu.")
      if (source === "internal_user" && (changingInternal || savedSource !== "internal_user") && (!internal || !internal.confirmed)) throw new AuthError("validation_error", "Pilih dan konfirmasikan koneksi akun internal terlebih dahulu.")
      const extra = { provider: "gopay", connection_source: source,
        connection_id: source === "internal_user" ? internal?.id ?? merchant?.connection.id ?? "" : connected?.id ?? (savedSource === "dedicated" ? merchant?.connection.id ?? "" : ""),
        connection_owner_id: source === "internal_user" ? internal?.ownerID ?? merchant?.connection_owner_id ?? "" : "",
        internal_confirmed: source === "internal_user" && !!internal?.confirmed, reason: String(values.get("reason") ?? "") }
      const body = merchantFormBody(values, true, extra)
      const result = await merchantRequest<Merchant>("/api/v1/admin/atlas-merchant", "PUT", body)
      setMerchant(result); setSaved(true); setDifferentAccount(false); setConnected(null); setInternal(null); setChangingInternal(false)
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
  const groups = [{ title: "Identitas penerimaan Kredit", fields: fields.slice(0, 2) }, { title: "Pencocokan dan bantuan pembayaran", fields: fields.slice(2, 6) }, { title: "Catatan perubahan", fields: fields.slice(6) }]
  return <Card>
    <CardHeader><CardTitle>Merchant Atlas</CardTitle><CardDescription>Penerimaan pembayaran pembelian Kredit. Perubahan nama, kontak, dan Kode unik berlaku untuk transaksi baru.</CardDescription></CardHeader>
    <CardContent><form id="atlas-merchant-form" onSubmit={submit} noValidate autoComplete="off"><FieldGroup>
      {saved && <p role="status">Merchant Atlas tersimpan. Kredensial belum diuji; kesiapan bukan verifikasi kepemilikan QRIS.</p>}
      {error && <Alert variant="destructive"><AlertTitle>Konfigurasi belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {merchant && <p>Kondisi koneksi: {connectionStatus[merchant.connection.status]}</p>}
      {groups.map(group => <FieldSet key={group.title}><FieldLegend>{group.title}</FieldLegend><FieldGroup>{group.fields.map(field => <Field key={field.name} data-disabled={pending || field.locked} data-invalid={!!error?.fields[field.name]}>
        <FieldLabel htmlFor={`atlas-${field.name}`}>{field.label}</FieldLabel>
        <Input id={`atlas-${field.name}`} name={field.name} defaultValue={field.value} readOnly={field.readOnly} disabled={pending || field.locked} type={field.type ?? "text"} inputMode={field.numeric ? "numeric" : undefined} maxLength={field.max} aria-invalid={!!error?.fields[field.name]} />
        {error?.fields[field.name] && <FieldError>{error.fields[field.name]}</FieldError>}
      </Field>)}</FieldGroup></FieldSet>)}
      <FieldSet><FieldLegend>QRIS untuk pembelian Kredit</FieldLegend><FieldDescription>Gunakan QRIS yang sesuai akun dan scope koneksi yang dipilih. Koneksi bersama tidak menyalin QRIS Merchant Pengguna secara otomatis.</FieldDescription><QRISInput initialValue={merchant?.qris_payload} disabled={pending || locked} fieldError={error?.fields.qris_payload} onBlockedChange={setQRISBlocked} /></FieldSet>
      <FieldSet><FieldLegend>Koneksi provider Merchant Atlas</FieldLegend>
      <ToggleGroup aria-label="Sumber koneksi" variant="outline" className="flex-wrap" value={[source]} disabled={pending || locked} onValueChange={values => {
        if (values[0] !== "dedicated" && values[0] !== "internal_user") return
        setSource(values[0]); setConnected(null); setInternal(null); setChangingInternal(false); setDifferentAccount(false); setSaved(false)
      }}><ToggleGroupItem value="dedicated">Koneksi khusus Atlas</ToggleGroupItem><ToggleGroupItem value="internal_user">Koneksi akun internal</ToggleGroupItem></ToggleGroup>
      {source === "internal_user" ? <>
        {savedSource === "internal_user" && merchant && <>
          <p className="break-words">Dipakai bersama akun internal: {merchant.connection_owner_email}</p>
          <p className="break-words">GoPay · Merchant {merchant.connection.source_merchant_id}{merchant.connection.source_store_id ? ` · Outlet ${merchant.connection.source_store_id}` : ""} · Sesi {merchant.connection.auth_state}. {merchant.configuration_ready ? "Koneksi siap digunakan." : "Koneksi belum siap. Periksa akun internal dan pulihkan sesi melalui akun Pengguna tersebut."}</p>
          <Button type="button" variant="outline" disabled={pending || locked} onClick={() => { setChangingInternal(value => !value); setInternal(null) }}>{changingInternal ? "Pertahankan koneksi internal saat ini" : "Ganti koneksi internal"}</Button>
        </>}
        {(savedSource !== "internal_user" || changingInternal) && <AtlasConnectionPicker disabled={pending || locked} onChange={setInternal} />}
        <p className="text-sm text-muted-foreground">Login ulang/OTP dikelola melalui akun Pengguna internal. Admin hanya mengatur penggunaan koneksi.</p>
      </> : <>
      {(!merchant || savedSource !== "dedicated" || differentAccount) && <AtlasDedicatedPicker disabled={pending || locked} onSelect={id => setConnected(id ? { id, provider: "gopay" } : null)} />}
      {merchant && savedSource === "dedicated" && <Button type="button" variant="outline" disabled={pending || locked} onClick={() => { setDifferentAccount(value => !value); setConnected(null) }}>{differentAccount ? "Gunakan akun platform saat ini" : "Hubungkan akun platform berbeda"}</Button>}
      <ProviderAuth key={`${merchant?.connection.id ?? "new"}-${differentAccount}`} prefix="atlas-provider-auth" admin disabled={pending || (differentAccount && locked)} connectionID={differentAccount || savedSource !== "dedicated" ? undefined : merchant?.connection.id} onConnected={(id, provider) => setConnected({id, provider})} />
      </>}
      {connected && <p>Koneksi platform terhubung: {connected.id}</p>}
      {merchant && <p className="break-all">Koneksi tersimpan: {merchant.connection.id}</p>}
      {error?.fields.connection_id && <FieldError>{error.fields.connection_id}</FieldError>}
      </FieldSet>
      {locked && <p>QRIS, filter outlet, dan koneksi dikunci selama ada transaksi aktif. Nama serta kontak baru hanya berlaku pada transaksi berikutnya.</p>}
    </FieldGroup></form></CardContent>
    <CardFooter className="flex flex-wrap gap-3"><Button form="atlas-merchant-form" type="submit" disabled={pending || qrisBlocked}>{pending ? "Menyimpan…" : "Simpan Merchant Atlas"}</Button><Button variant="outline" render={<a href="/admin/merchant-atlas" />} disabled={pending}>Batalkan perubahan</Button></CardFooter>
  </Card>
}
