import { useEffect, useRef, useState, type FormEvent } from "react"
import { Link, useBlocker, useNavigate } from "@tanstack/react-router"
import { EllipsisVertical } from "lucide-react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { QRISInput } from "@/components/qris-input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { AuthError } from "@/lib/session"
import { merchantFormBody, merchantRequest, type Merchant, type ProviderConnection } from "@/lib/merchant"
import { connectionStatus, ProviderConnectionDetail } from "@/components/provider-connection"
import { ContextPanel } from "@/components/context-panel"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu"
import { Separator } from "@/components/ui/separator"
import { SectionBox } from "@/components/section-box"
import { formatDateTime } from "@/lib/date-format"
import { ProviderTokenHelp } from "@/components/provider-token-help"
import { ProviderAuth, providerLabel, type Provider } from "@/components/provider-auth"

const unexpected = (error: unknown) => error instanceof AuthError ? error : new AuthError("unexpected_error", "Penyimpanan belum dipastikan. Muat ulang untuk memeriksa hasil sebelum mencoba lagi.")

export function MerchantManagement({ initialMerchants, query = "", scope = "all", focus = "" }: { initialMerchants: Merchant[]; query?: string; scope?: string; focus?: string }) {
  const [merchants, setMerchants] = useState(initialMerchants)
  const [selected, setSelected] = useState<Merchant | null>(null)
  const [secretMerchant, setSecretMerchant] = useState<Merchant | null>(null)
  const [secretLocked, setSecretLocked] = useState(false)
  const [archiving, setArchiving] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  const returnFocus = useRef<HTMLButtonElement | null>(null)
  const [message, setMessage] = useState("")
  const navigate = useNavigate()
  useEffect(() => setMerchants(initialMerchants), [initialMerchants])
  const visible = merchants.filter(item => `${item.name} ${item.code}`.toLocaleLowerCase("id-ID").includes(query.toLocaleLowerCase("id-ID")) && (scope === "all" || item.archived === (scope === "archived")))
  useEffect(() => {
    if (focus) document.getElementById(`merchant-detail-${focus}`)?.focus()
  }, [focus])
  const returnTo = `/merchant?${new URLSearchParams({ q: query, scope })}`
  async function archive(id: string) {
    setPending(true); setError(null)
    try {
      const saved = await merchantRequest<Merchant>(`/api/v1/dashboard/merchants/${id}/archive`, "POST", "{}")
      setMerchants(items => items.map(item => item.id === saved.id ? saved : item)); setArchiving(null); setMessage("Merchant diarsipkan. Riwayat tetap tersedia.")
    } catch (error) { setError(unexpected(error)) } finally { setPending(false) }
  }
  return <>
    {message && <div className="flex flex-col gap-2"><p role="status">{message}</p><Link to="/transaksi/baru" className="self-start underline">Buat pembayaran terkontrol (opsional)</Link><p className="text-sm text-muted-foreground">Konfigurasi tersimpan bukan bukti koneksi berhasil atau kepemilikan QRIS.</p></div>}
    {error && <Alert variant="destructive"><AlertTitle>Arsip belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
    <div className="flex flex-wrap items-end justify-between gap-4"><FieldGroup className="max-w-xl sm:grid sm:grid-cols-2"><Field><FieldLabel htmlFor="merchant-search">Cari nama atau kode Merchant</FieldLabel><Input id="merchant-search" value={query} onChange={event => void navigate({ to: "/merchant", search: { q: event.target.value, scope }, replace: true, resetScroll: false })} /></Field><Field><FieldLabel htmlFor="merchant-scope">Kondisi Merchant</FieldLabel><NativeSelect id="merchant-scope" value={scope} onChange={event => void navigate({ to: "/merchant", search: { q: query, scope: event.target.value }, replace: true, resetScroll: false })}><NativeSelectOption value="all">Semua Merchant</NativeSelectOption><NativeSelectOption value="active">Aktif</NativeSelectOption><NativeSelectOption value="archived">Diarsipkan</NativeSelectOption></NativeSelect></Field></FieldGroup>
    <Link to="/merchant/baru" search={{ returnTo }} className={buttonVariants()}>Tambah Merchant</Link></div>
    {visible.length === 0 && <p role="status">Tidak ada Merchant sesuai filter. Ubah pencarian atau kondisi Merchant.</p>}
    <div aria-label="Daftar Merchant" className="grid items-start gap-5 sm:grid-cols-2 xl:grid-cols-3">{visible.map(merchant => <Card key={merchant.id} id={`merchant-${merchant.id}`}>
      <CardHeader className="flex flex-row justify-between gap-3"><div className="min-w-0 flex flex-col gap-2"><CardTitle><h2 className="break-words">{merchant.name}</h2></CardTitle><CardDescription className="break-all">{merchant.code}</CardDescription></div>
      <DropdownMenu><DropdownMenuTrigger render={<Button variant="ghost" size="icon" />} aria-label={`Opsi ${merchant.code}`} onClick={event => { returnFocus.current = event.currentTarget }}><EllipsisVertical /></DropdownMenuTrigger><DropdownMenuContent><DropdownMenuGroup>
        <DropdownMenuItem onClick={() => void navigate({ to: "/merchant/$id/edit", params: { id: merchant.id }, search: { returnTo } })}>Edit Merchant</DropdownMenuItem>
        <DropdownMenuItem onClick={() => setSecretMerchant(merchant)}>Kelola secret webhook</DropdownMenuItem>
        <DropdownMenuItem disabled={merchant.archived} onClick={() => { setError(null); setArchiving(merchant.id) }}>Arsipkan Merchant</DropdownMenuItem>
      </DropdownMenuGroup></DropdownMenuContent></DropdownMenu></CardHeader>
      <CardContent className="flex flex-col gap-3"><Badge variant="secondary" className="self-start">{merchant.archived ? "Diarsipkan" : merchant.configuration_ready ? "Konfigurasi siap" : "Kredensial ditolak"}</Badge><p className="text-sm text-muted-foreground">{providerLabel(merchant.connection.provider)} · {connectionStatus[merchant.connection.status]}</p>{(merchant.connection.status === "credentials_rejected" || merchant.connection.credential_incident) && <Link to="/koneksi" hash={`connection-${merchant.connection.id}`} className="text-sm underline">Perbaiki koneksi {merchant.code}</Link>}</CardContent>
      <CardFooter><Button id={`merchant-detail-${merchant.id}`} variant="outline" className="w-full" aria-label={`Rincian Merchant ${merchant.code}`} onClick={event => { returnFocus.current = event.currentTarget; setSelected(merchant) }}>Detail Merchant</Button></CardFooter>
    </Card>)}</div>
    <Dialog open={!!selected} onOpenChange={open => { if (!open) setSelected(null) }}><DialogContent finalFocus={() => returnFocus.current}><DialogHeader><DialogTitle className="text-xl font-semibold">{selected?.name}</DialogTitle><DialogDescription>Detail Merchant · baca-saja</DialogDescription></DialogHeader>{selected && <>
      <MerchantDetails merchant={selected} />
      <Link to="/merchant/$id/edit" params={{ id: selected.id }} search={{ returnTo }} className={buttonVariants({ variant: "outline" })}>Edit Merchant</Link>
    </>}</DialogContent></Dialog>
    <Dialog open={!!secretMerchant} onOpenChange={open => { if (!open && !secretLocked) setSecretMerchant(null) }}><DialogContent showCloseButton={false} finalFocus={() => returnFocus.current}><DialogHeader><DialogTitle>Secret webhook {secretMerchant?.code}</DialogTitle><DialogDescription>Tindakan integrasi terpisah dari detail Merchant.</DialogDescription></DialogHeader>{secretMerchant && <WebhookSecret key={secretMerchant.id} merchant={secretMerchant} onClose={() => setSecretMerchant(null)} onLockChange={setSecretLocked} />}</DialogContent></Dialog>
    <AlertDialog open={!!archiving} onOpenChange={open => { if (!pending && !open) setArchiving(null) }}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>Arsipkan Merchant {merchants.find(item => item.id === archiving)?.code}?</AlertDialogTitle><AlertDialogDescription>Hentikan pembayaran baru. Transaksi aktif dan riwayat tetap dipertahankan; kode Merchant tidak didaur ulang.</AlertDialogDescription></AlertDialogHeader>{error && <Alert variant="destructive"><AlertTitle>Arsip belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}<AlertDialogFooter><AlertDialogCancel disabled={pending}>Batal</AlertDialogCancel><AlertDialogAction variant="destructive" disabled={pending} onClick={() => archiving && void archive(archiving)}>Ya, arsipkan</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>
  </>
}

function MerchantDetails({ merchant: m }: { merchant: Merchant }) {
  const groups: [string, [string, string][]][] = [
    ["Identitas", [["Kode", m.code], ["WhatsApp", m.whatsapp], ["Kondisi", m.archived ? "Diarsipkan" : m.configuration_ready ? "Konfigurasi siap" : "Kredensial ditolak"]]],
    ["Pengaturan pembayaran", [["QRIS statis", "Tersimpan · bukan verifikasi kepemilikan"], ["Filter outlet", m.outlet_filter || "Semua outlet"], ["Rentang Kode unik", `${BigInt(m.unique_code_min).toLocaleString("id-ID")}–${BigInt(m.unique_code_max).toLocaleString("id-ID")} (inklusif)`]]],
    ["Webhook", [["URL webhook", m.webhook_url || "Belum diisi"], ["Secret", "Tidak ditampilkan ulang"]]],
    ["Koneksi provider", [["Provider", providerLabel(m.connection.provider)], ["ID koneksi", m.connection.id], ["Kondisi akses", connectionStatus[m.connection.status]], ["Pengecekan terakhir", formatDateTime(m.connection.last_checked_at)]]],
  ]
  return <div className="flex min-w-0 flex-col gap-4">{groups.map(([title, rows], index) => <div key={title} className="flex min-w-0 flex-col gap-4">{index > 0 && <Separator className="h-px w-full" />}<section className="flex flex-col gap-3"><h3 className="text-sm font-semibold">{title}</h3><dl className="grid grid-cols-2 gap-x-5 gap-y-3 text-sm">{rows.map(([label, value]) => <div key={label} className="contents"><dt className="text-muted-foreground">{label}</dt><dd className="min-w-0 break-words [overflow-wrap:anywhere]">{value}</dd></div>)}</dl></section></div>)}{m.has_active_payments && <p className="text-sm text-muted-foreground">QRIS, koneksi, dan filter outlet dikunci selama ada transaksi aktif.</p>}</div>
}

function WebhookSecret({ merchant, onClose, onLockChange }: { merchant: Merchant; onClose: () => void; onLockChange: (locked: boolean) => void }) {
  const [secret, setSecret] = useState("")
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const leaving = useBlocker({ shouldBlockFn: () => !!secret || pending, enableBeforeUnload: !!secret || pending, withResolver: true })
  useEffect(() => { onLockChange(!!secret || pending); return () => onLockChange(false) }, [secret, pending, onLockChange])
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
    <AlertDialog open={leaving.status === "blocked"}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>Secret webhook sudah disimpan?</AlertDialogTitle><AlertDialogDescription>Secret tidak dapat dibaca ulang. Simpan sebelum meninggalkan halaman.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel onClick={() => leaving.reset?.()}>Tetap di sini</AlertDialogCancel><AlertDialogAction disabled={pending} onClick={() => leaving.proceed?.()}>Ya, tinggalkan halaman</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>
    <p className="text-sm text-muted-foreground">Secret hanya ditampilkan sekali. Rotasi berlaku untuk upaya berikutnya, termasuk retry; request yang sudah dikirim dapat memakai secret lama.</p>
    {error && <Alert variant="destructive"><AlertTitle>Secret belum tersedia</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button variant="outline" className="self-start" disabled={pending || !!secret} onClick={() => void rotate()} aria-label={`Buat / rotasi secret webhook ${merchant.code}`}>{pending ? "Membuat secret…" : "Buat / rotasi secret webhook"}</Button>
    {secret && <Field><FieldLabel htmlFor={`webhook-secret-${merchant.id}`}>Secret webhook baru {merchant.code}</FieldLabel><Input id={`webhook-secret-${merchant.id}`} value={secret} readOnly autoComplete="off" /><FieldDescription>Simpan sekarang di secret manager server Anda.</FieldDescription><Button variant="outline" className="self-start" onClick={() => setSecret("")}>Tutup secret</Button></Field>}
    <Button variant="outline" disabled={pending || !!secret} onClick={onClose}>Tutup pengelolaan secret</Button>
  </FieldGroup>
}

export function MerchantForm({ merchant, connections, onSaved, onCancel }: { merchant?: Merchant; connections: ProviderConnection[]; onSaved: (saved: Merchant) => void; onCancel: () => void | Promise<void> }) {
  const [connection, setConnection] = useState(merchant?.connection.id ?? "")
  const [provider, setProvider] = useState<Provider>(merchant?.connection.provider ?? "shopeepay")
  const [newConnection, setNewConnection] = useState("")
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(false)
  const [qrisBlocked, setQRISBlocked] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || qrisBlocked) return
    const values = new FormData(event.currentTarget)
    if (newConnection) values.set("connection_id", newConnection)
    if (values.get("connection_id")) values.delete("provider_token")
    values.set("provider", provider)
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
  function renderFields(names: string[]) {
    return fields.filter(field => names.includes(field.name)).map(field => {
        if (field.name === "qris_payload") return <QRISInput key={field.name} initialValue={field.value} disabled={pending || locked} fieldError={error?.fields.qris_payload} onBlockedChange={setQRISBlocked} />
        const invalid = !!error?.fields[field.name]
        const props = { id: `merchant-${field.name}`, name: field.name, defaultValue: field.value, required: field.required, readOnly: field.readOnly, disabled: pending || field.locked, maxLength: field.max, "aria-invalid": invalid, "aria-describedby": invalid ? `merchant-${field.name}-error` : undefined }
        return <Field key={field.name} data-invalid={invalid} data-disabled={pending || field.locked}>
          <FieldLabel htmlFor={props.id}>{field.label}</FieldLabel>
          <Input {...props} type={field.type ?? "text"} inputMode={field.numeric ? "numeric" : undefined} />
          {field.name === "code" && merchant && <FieldDescription>Kode Merchant tidak dapat diubah.</FieldDescription>}
          {field.name === "outlet_filter" && <FieldDescription>Kosong menerima semua outlet. Jika terisi harus cocok persis dengan nama outlet, bukan substring.</FieldDescription>}
          {invalid && <FieldError id={`merchant-${field.name}-error`}>{error!.fields[field.name]}</FieldError>}
        </Field>
      })
  }
  return <form id="merchant-form" onSubmit={submit} noValidate autoComplete="off" className="flex flex-col gap-6">
      {error && <Alert variant="destructive"><AlertTitle>Merchant belum dipastikan tersimpan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      <SectionBox title="Identitas dan kontak"><FieldGroup>{renderFields(["name", "code", "whatsapp"])}</FieldGroup></SectionBox>
      <SectionBox title="QRIS dan Koneksi provider" description="Gunakan koneksi yang sama untuk satu akun provider."><FieldGroup>{renderFields(["qris_payload"])}
      <Field data-invalid={!!error?.fields.connection_id} data-disabled={pending || locked}>
        <FieldLabel htmlFor="merchant-connection">Koneksi provider</FieldLabel>
        <NativeSelect id="merchant-connection" name="connection_id" value={connection} onChange={event => { const id = event.target.value; setConnection(id); setProvider(connections.find(item => item.id === id)?.provider ?? provider); if (id !== newConnection) setNewConnection("") }} disabled={pending || locked} aria-invalid={!!error?.fields.connection_id} className="max-w-full">
          {!merchant && <NativeSelectOption value="">Buat koneksi baru</NativeSelectOption>}
          {connections.map((item, index) => <NativeSelectOption key={item.id} value={item.id}>{providerLabel(item.provider)} · {item.merchant_codes?.join(", ") || `Koneksi ${index + 1}`} · {connectionStatus[item.status]}</NativeSelectOption>)}
          {newConnection && <NativeSelectOption value={newConnection}>{providerLabel(provider)} · koneksi baru terhubung</NativeSelectOption>}
        </NativeSelect>
        {error?.fields.connection_id && <FieldError>{error.fields.connection_id}</FieldError>}
      </Field>
      {!connection && <ProviderAuth prefix="merchant-provider-auth" disabled={pending || locked} onConnected={(id, provider) => { setNewConnection(id); setConnection(id); setProvider(provider) }} />}
      {!merchant && !connection && <details><summary>Token ShopeePay lama (opsi transisi)</summary><Field data-invalid={!!error?.fields.provider_token} data-disabled={pending}>
        <FieldLabel htmlFor="merchant-token">Token ShopeePay</FieldLabel><Input id="merchant-token" name="provider_token" type="password" maxLength={8192} required disabled={pending} autoComplete="new-password" aria-invalid={!!error?.fields.provider_token} />
        <FieldDescription>Disimpan terenkripsi, tidak diuji saat menyimpan, dan tidak dibaca ulang.</FieldDescription>
        {error?.fields.provider_token && <FieldError>{error.fields.provider_token}</FieldError>}
      </Field><ProviderTokenHelp /></details>}
      </FieldGroup></SectionBox>
      <SectionBox title="Pengaturan pembayaran"><FieldGroup>{renderFields(["outlet_filter"])}<FieldGroup className="sm:grid sm:grid-cols-2">{renderFields(["unique_code_min", "unique_code_max"])}</FieldGroup></FieldGroup></SectionBox>
      <SectionBox title="Webhook" description="Opsional untuk integrasi server."><FieldGroup>{renderFields(["webhook_url"])}</FieldGroup></SectionBox>
      {locked && <p>QRIS, koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif.</p>}
    <div className="flex flex-wrap justify-end gap-3">
      <Button type="button" variant="outline" disabled={pending} onClick={onCancel}>Batal</Button>
      <Button type="submit" disabled={pending || qrisBlocked}>{pending ? "Menyimpan…" : merchant ? "Simpan perubahan" : "Simpan Merchant"}</Button>
    </div>
  </form>
}

export function ConnectionManagement({ initialConnections }: { initialConnections: ProviderConnection[] }) {
  return <div className="grid items-start gap-5 lg:grid-cols-2">{initialConnections.map(connection => <ConnectionEditor key={connection.id} initial={connection} />)}</div>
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
    <CardHeader><CardTitle><h2 className="break-words">{providerLabel(connection.provider)} · {connection.merchant_codes?.join(", ") || "Belum digunakan"}</h2></CardTitle><CardDescription>Satu koneksi untuk satu akun provider, termasuk Merchant yang berbagi akses.</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-4">
      <p>Dipakai oleh Merchant (termasuk arsip): <span className="break-words">{connection.merchant_codes?.join(", ") || "Belum digunakan"}</span></p>
      <p className="text-sm">{connectionStatus[connection.status]} · pengecekan terakhir {formatDateTime(connection.last_checked_at)}</p>
      <p>Status sesi: {connection.auth_state ?? "legacy"}</p>
      {connection.credential_incident && <Alert><AlertTitle>Insiden kredensial masih terbuka</AlertTitle><AlertDescription>Hubungkan ulang akun provider yang sama bila diperlukan. Insiden baru pulih setelah akses transaksi berhasil digunakan.</AlertDescription></Alert>}
      <ContextPanel title="Hubungkan ulang akun provider"><ProviderAuth prefix={`${prefix}-auth`} connectionID={connection.id} initialProvider={connection.provider} onConnected={() => { setConnection(previous => ({ ...previous, auth_state: "ready", status: "untested" })); setSaved(true) }} /></ContextPanel>
      <ContextPanel title="Detail koneksi" keepMounted={false}><ProviderConnectionDetail connection={connection} /></ContextPanel>
      {connection.provider === "shopeepay" && <ContextPanel title={`Ganti token ${connection.merchant_codes?.join(", ") || "ShopeePay"}`}>
      {saved && <p role="status">Token tersimpan; belum membuktikan pemulihan koneksi. Pantau hasil pengecekan transaksi aktif.</p>}
      <ProviderTokenHelp />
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
          <FieldDescription id={`${prefix}-help`}>Ketik AKUN SAMA. Token harus dari akun provider yang sama; identitas akun tidak diverifikasi Atlas. Untuk akun berbeda, buat koneksi baru.</FieldDescription>
          {error?.fields.same_account_confirmed && <FieldError>{error.fields.same_account_confirmed}</FieldError>}
        </Field>
      </FieldGroup></form>
      <Button className="self-start" type="submit" form={`${prefix}-form`} disabled={pending}>{pending ? "Menyimpan…" : "Perbarui token"}</Button>
      </ContextPanel>}
      <ContextPanel title="Identitas kredensial"><p>Token tersamar: {connection.token}</p><p className="break-all">ID koneksi persisten: {connection.id}</p></ContextPanel>
    </CardContent>
  </Card>
}
