import { useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { QRISInput } from "@/components/qris-input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { AuthError } from "@/lib/session"
import { merchantFormBody, merchantRequest, type Merchant, type ProviderConnection } from "@/lib/merchant"
import { connectionStatus, ProviderConnectionDetail } from "@/components/provider-connection"

const unexpected = (error: unknown) => error instanceof AuthError ? error : new AuthError("unexpected_error", "Penyimpanan belum dipastikan. Muat ulang untuk memeriksa hasil sebelum mencoba lagi.")

export function MerchantManagement({ initialMerchants, connections }: { initialMerchants: Merchant[]; connections: ProviderConnection[] }) {
  const [merchants, setMerchants] = useState(initialMerchants)
  const [editing, setEditing] = useState<Merchant | "new" | null>(null)
  const [archiving, setArchiving] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  async function archive(id: string) {
    setPending(true); setError(null)
    try {
      const saved = await merchantRequest<Merchant>(`/api/v1/dashboard/merchants/${id}/archive`, "POST", "{}")
      setMerchants(items => items.map(item => item.id === saved.id ? saved : item)); setArchiving(null)
    } catch (error) { setError(unexpected(error)) } finally { setPending(false) }
  }
  return <>
    {error && <Alert variant="destructive"><AlertTitle>Arsip belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
    {editing ? <MerchantForm merchant={editing === "new" ? undefined : editing} connections={connections} onCancel={() => setEditing(null)} onSaved={saved => {
      setMerchants(items => items.some(item => item.id === saved.id) ? items.map(item => item.id === saved.id ? saved : item) : [...items, saved])
      // Reload on creation so the new connection is also available for reuse.
      if (editing === "new") window.location.assign("/merchant")
      else setEditing(null)
    }} /> : <Button className="self-start" onClick={() => setEditing("new")}>Tambah Merchant</Button>}
    {merchants.map(merchant => <Card key={merchant.id} id={`merchant-${merchant.id}`}>
      <CardHeader><CardTitle><h2>{merchant.name}</h2></CardTitle><CardDescription className="break-all">{merchant.code}</CardDescription></CardHeader>
      <CardContent className="flex min-w-0 flex-col gap-3">
        <div className="flex flex-wrap gap-2"><Badge variant="secondary">{merchant.archived ? "Diarsipkan" : merchant.configuration_ready ? "Konfigurasi siap" : "Kredensial ditolak"}</Badge><Badge variant="outline">{connectionStatus[merchant.connection.status]}</Badge></div>
        <p className="break-all">Koneksi: {merchant.connection.id}</p>
        <p className="break-words">Filter outlet: {merchant.outlet_filter || "Semua outlet"}</p>
        <p className="break-words">Rentang Kode unik: {merchant.unique_code_min}–{merchant.unique_code_max}</p>
        <p className="break-all">WhatsApp: {merchant.whatsapp}</p>
        <WebhookSecret merchant={merchant} />
        {merchant.has_active_payments && <p>Transaksi aktif sedang diproses. QRIS, koneksi, dan filter outlet dikunci; nama dan WhatsApp baru hanya berlaku untuk pembayaran berikutnya.</p>}
      </CardContent>
      <CardFooter className="flex flex-wrap gap-3">
        <Button variant="outline" disabled={pending || editing !== null} onClick={() => { setError(null); setEditing(merchant) }} aria-label={`Ubah ${merchant.code}`}>Ubah</Button>
        {!merchant.archived && <AlertDialog open={archiving === merchant.id} onOpenChange={open => { if (!pending) { setError(null); setArchiving(open ? merchant.id : null) } }}>
          <AlertDialogTrigger render={<Button variant="outline" disabled={pending || editing !== null} aria-label={`Arsipkan ${merchant.code}`} />}>Arsipkan</AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogHeader><AlertDialogTitle>Arsipkan Merchant {merchant.code}?</AlertDialogTitle><AlertDialogDescription>Hentikan pembayaran baru. Transaksi aktif dan riwayat tetap dipertahankan; kode Merchant tidak didaur ulang.</AlertDialogDescription></AlertDialogHeader>
            {error && <Alert variant="destructive"><AlertTitle>Arsip belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
            <AlertDialogFooter><AlertDialogCancel disabled={pending}>Batal</AlertDialogCancel><AlertDialogAction variant="destructive" disabled={pending} onClick={() => archive(merchant.id)}>Ya, arsipkan</AlertDialogAction></AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>}
      </CardFooter>
    </Card>)}
    <p>Kesiapan konfigurasi bukan verifikasi kepemilikan QRIS. Saldo, blokir akun, dan kelayakan pembayaran diperiksa kembali oleh server saat membuat pembayaran.</p>
  </>
}

function WebhookSecret({ merchant }: { merchant: Merchant }) {
  const [secret, setSecret] = useState("")
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  async function rotate() {
    if (pending) return
    setPending(true); setError(""); setSecret("")
    try {
      const result = await merchantRequest<{ secret: string }>(`/api/v1/dashboard/merchants/${merchant.id}/webhook-secret`, "POST", "{}")
      setSecret(result.secret)
    } catch { setError("Rotasi belum dipastikan. Secret tidak dapat dibaca ulang; rotasi lagi bila respons hilang.") }
    finally { setPending(false) }
  }
  return <FieldGroup>
    <p>Secret baru hanya ditampilkan sekali. Rotasi mengganti secret untuk upaya berikutnya, termasuk retry aktif; request yang sudah dikirim dapat memakai secret lama. Simpan di server integrasi, bukan browser.</p>
    {error && <Alert variant="destructive"><AlertTitle>Secret belum tersedia</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button variant="outline" className="self-start" disabled={pending} onClick={() => void rotate()} aria-label={`Buat / rotasi secret webhook ${merchant.code}`}>{pending ? "Membuat secret…" : "Buat / rotasi secret webhook"}</Button>
    {secret && <Field><FieldLabel htmlFor={`webhook-secret-${merchant.id}`}>Secret webhook baru {merchant.code}</FieldLabel><Input id={`webhook-secret-${merchant.id}`} value={secret} readOnly autoComplete="off" /><FieldDescription>Salin sekarang ke secret manager Anda. Tidak disimpan di browser storage, URL, atau loader SSR.</FieldDescription><Button variant="outline" className="self-start" onClick={() => setSecret("")}>Tutup secret</Button></Field>}
  </FieldGroup>
}

function MerchantForm({ merchant, connections, onSaved, onCancel }: { merchant?: Merchant; connections: ProviderConnection[]; onSaved: (saved: Merchant) => void; onCancel: () => void }) {
  const [connection, setConnection] = useState(merchant?.connection.id ?? "")
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(false)
  const [qrisBlocked, setQRISBlocked] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || qrisBlocked) return
    const values = new FormData(event.currentTarget)
    setPending(true); setError(null)
    try {
      const body = merchantFormBody(values, !!merchant)
      const saved = await merchantRequest<Merchant>(merchant ? `/api/v1/dashboard/merchants/${merchant.id}` : "/api/v1/dashboard/merchants", merchant ? "PATCH" : "POST", body)
      onSaved(saved)
    } catch (error) { setError(unexpected(error)); setPending(false) }
  }
  const locked = !!merchant?.has_active_payments
  const fields = [
    { name: "name", label: "Nama Merchant", value: merchant?.name ?? "", max: 100, required: true },
    { name: "code", label: "Kode Merchant", value: merchant?.code ?? "", max: 64, required: true, readOnly: !!merchant },
    { name: "qris_payload", label: "QRIS statis (teks)", value: merchant?.qris_payload ?? "", max: 4096, required: true, locked },
    { name: "outlet_filter", label: "Filter outlet (opsional)", value: merchant?.outlet_filter ?? "", max: 255, locked },
    { name: "unique_code_min", label: "Minimum Kode unik", value: merchant?.unique_code_min ?? "0", numeric: true, required: true },
    { name: "unique_code_max", label: "Maksimum Kode unik", value: merchant?.unique_code_max ?? "999", numeric: true, required: true },
    { name: "whatsapp", label: "WhatsApp", value: merchant?.whatsapp ?? "", type: "tel", required: true },
    { name: "webhook_url", label: "URL webhook (opsional)", value: merchant?.webhook_url ?? "", type: "url", max: 2048 },
  ]
  return <Card>
    <CardHeader><CardTitle>{merchant ? "Ubah Merchant" : "Merchant baru"}</CardTitle><CardDescription>Kode tetap dan tidak didaur ulang. Gunakan ulang koneksi untuk akun provider yang sama. Akun berbeda memerlukan koneksi baru.</CardDescription></CardHeader>
    <CardContent><form id="merchant-form" onSubmit={submit} noValidate autoComplete="off"><FieldGroup>
      {error && <Alert variant="destructive"><AlertTitle>Merchant belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {fields.map(field => {
        if (field.name === "qris_payload") return <QRISInput key={field.name} initialValue={field.value} disabled={pending || locked} fieldError={error?.fields.qris_payload} onBlockedChange={setQRISBlocked} />
        const invalid = !!error?.fields[field.name]
        const props = { id: `merchant-${field.name}`, name: field.name, defaultValue: field.value, required: field.required, readOnly: field.readOnly, disabled: pending || field.locked, maxLength: field.max, "aria-invalid": invalid, "aria-describedby": invalid ? `merchant-${field.name}-error` : undefined }
        return <Field key={field.name} data-invalid={invalid} data-disabled={pending || field.locked}>
          <FieldLabel htmlFor={props.id}>{field.label}</FieldLabel>
          <Input {...props} type={field.type ?? "text"} inputMode={field.numeric ? "numeric" : undefined} />
          {field.name === "outlet_filter" && <FieldDescription>Kosong menerima semua outlet. Jika terisi harus cocok persis dengan nama outlet, bukan substring.</FieldDescription>}
          {invalid && <FieldError id={`merchant-${field.name}-error`}>{error!.fields[field.name]}</FieldError>}
        </Field>
      })}
      <Field data-invalid={!!error?.fields.connection_id} data-disabled={pending || locked}>
        <FieldLabel htmlFor="merchant-connection">Koneksi provider</FieldLabel>
        <NativeSelect id="merchant-connection" name="connection_id" value={connection} onChange={event => setConnection(event.target.value)} disabled={pending || locked} aria-invalid={!!error?.fields.connection_id} className="max-w-full">
          {!merchant && <NativeSelectOption value="">Buat koneksi baru</NativeSelectOption>}
          {connections.map(item => <NativeSelectOption key={item.id} value={item.id}>{item.id} · {(item.merchant_codes ?? []).join(", ")} · {connectionStatus[item.status]}</NativeSelectOption>)}
        </NativeSelect>
        {error?.fields.connection_id && <FieldError>{error.fields.connection_id}</FieldError>}
      </Field>
      {!merchant && !connection && <Field data-invalid={!!error?.fields.provider_token} data-disabled={pending}>
        <FieldLabel htmlFor="merchant-token">Token ShopeePay</FieldLabel><Input id="merchant-token" name="provider_token" type="password" maxLength={8192} required disabled={pending} autoComplete="new-password" aria-invalid={!!error?.fields.provider_token} />
        <FieldDescription>Disimpan terenkripsi, tidak diuji saat menyimpan, dan tidak dibaca ulang.</FieldDescription>
        {error?.fields.provider_token && <FieldError>{error.fields.provider_token}</FieldError>}
      </Field>}
      {locked && <p>QRIS, koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif. Backend memeriksa kembali penguncian ini.</p>}
    </FieldGroup></form></CardContent>
    <CardFooter className="flex flex-wrap gap-3">
      <Button type="submit" form="merchant-form" disabled={pending || qrisBlocked}>{pending ? "Menyimpan…" : merchant ? "Simpan perubahan" : "Simpan Merchant"}</Button>
      <Button type="button" variant="outline" disabled={pending} onClick={onCancel}>Batal</Button>
    </CardFooter>
  </Card>
}

export function ConnectionManagement({ initialConnections }: { initialConnections: ProviderConnection[] }) {
  return <>{initialConnections.map(connection => <ConnectionEditor key={connection.id} initial={connection} />)}</>
}

function ConnectionEditor({ initial }: { initial: ProviderConnection }) {
  const [connection, setConnection] = useState(initial)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  const [saved, setSaved] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const form = event.currentTarget; const values = new FormData(form)
    setPending(true); setError(null); setSaved(false)
    try {
      const result = await merchantRequest<ProviderConnection>(`/api/v1/provider-connections/${connection.id}/token`, "POST", JSON.stringify({ provider_token: values.get("provider_token"), same_account_confirmed: values.get("same_account_confirmed") === "AKUN SAMA" }))
      form.reset(); setConnection(result); setSaved(true)
    } catch (error) { setError(unexpected(error)) } finally { setPending(false) }
  }
  const prefix = `connection-${connection.id}`
  return <Card id={prefix}>
    <CardHeader><CardTitle><h2 className="break-all">{connection.id}</h2></CardTitle><CardDescription>ShopeePay · token {connection.token}</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-4">
      <p>Dipakai oleh Merchant (termasuk arsip): <span className="break-words">{connection.merchant_codes?.join(", ") || "Belum digunakan"}</span></p>
      <ProviderConnectionDetail connection={connection} />
      {saved && <p role="status">Token tersimpan; belum membuktikan pemulihan koneksi. Akses nyata berikutnya menentukan kondisi pulih, hanya saat ada transaksi aktif.</p>}
      <form id={`${prefix}-form`} onSubmit={submit} noValidate autoComplete="off"><FieldGroup>
        {error && <Alert variant="destructive"><AlertTitle>Token belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
        <Field data-invalid={!!error?.fields.provider_token} data-disabled={pending}>
          <FieldLabel htmlFor={`${prefix}-token`}>Token ShopeePay baru</FieldLabel>
          <Input id={`${prefix}-token`} name="provider_token" type="password" autoComplete="new-password" maxLength={8192} required disabled={pending} aria-invalid={!!error?.fields.provider_token} />
          {error?.fields.provider_token && <FieldError>{error.fields.provider_token}</FieldError>}
        </Field>
        <Field data-invalid={!!error?.fields.same_account_confirmed} data-disabled={pending}>
          <FieldLabel htmlFor={`${prefix}-confirm`}>Konfirmasi akun provider</FieldLabel>
          <Input id={`${prefix}-confirm`} name="same_account_confirmed" required disabled={pending} aria-describedby={`${prefix}-help`} aria-invalid={!!error?.fields.same_account_confirmed} />
          <FieldDescription id={`${prefix}-help`}>Ketik AKUN SAMA untuk menyatakan token berasal dari akun provider yang sama. Identitas akun tidak diverifikasi oleh Atlas. Token akun berbeda bukan rotasi yang sah: buat koneksi baru, bukan mengganti akun di sini.</FieldDescription>
          {error?.fields.same_account_confirmed && <FieldError>{error.fields.same_account_confirmed}</FieldError>}
        </Field>
      </FieldGroup></form>
    </CardContent>
    <CardFooter><Button type="submit" form={`${prefix}-form`} disabled={pending}>{pending ? "Menyimpan…" : "Perbarui token"}</Button></CardFooter>
  </Card>
}
