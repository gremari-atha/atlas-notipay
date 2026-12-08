import { useEffect, useRef, useState, type FormEvent } from "react"
import { CheckCircle2, ChevronDown, Clock3, LoaderCircle, CircleHelp } from "lucide-react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"
import { Separator } from "@/components/ui/separator"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { Textarea } from "@/components/ui/textarea"
import type { Dashboard } from "@/lib/merchant"
import { createPayment, type Payment, type PaymentInput, type ProviderEvidence, type PublicPayment } from "@/lib/payment"
import { ProviderConnectionDetail } from "@/components/provider-connection"
import { WebhookHistory } from "@/components/webhook-history"
import { AuthError } from "@/lib/session"
import { DetailSection } from "@/components/detail-section"
import { ContextPanel } from "@/components/context-panel"
import { formatDateTime } from "@/lib/date-format"

export const rupiah = (value: number) => `Rp${value.toLocaleString("id-ID")}`
export const statusLabel = { pending: "Menunggu pembayaran", verifying: "Pengecekan tambahan", success: "Pembayaran berhasil", expired: "Tidak terkonfirmasi" }
const draftKey = "atlas-payment-intent"

export function PaymentForm({ dashboard }: { dashboard: Dashboard }) {
  const eligible = dashboard.merchants.filter(m => !m.archived && m.connection.status !== "credentials_rejected")
  const [merchant, setMerchant] = useState(eligible[0]?.code ?? "")
  const [amount, setAmount] = useState("")
  const [description, setDescription] = useState("")
  const [pending, setPending] = useState(false)
  const [uncertain, setUncertain] = useState(false)
  const [restored, setRestored] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  const key = useRef("")
  const submitting = useRef(false)
  useEffect(() => {
    key.current = crypto.randomUUID()
    try {
      const saved = JSON.parse(sessionStorage.getItem(draftKey) ?? "null") as { owner: string; key: string; input: PaymentInput } | null
      if (saved?.owner === dashboard.user.id && typeof saved.key === "string" && saved.input && typeof saved.input.amount === "number" && typeof saved.input.merchant_code === "string" && typeof saved.input.description === "string") {
        key.current = saved.key; setMerchant(saved.input.merchant_code); setAmount(String(saved.input.amount)); setDescription(saved.input.description); setUncertain(true)
      }
    } catch { /* Storage unavailable: keep the in-memory intent for retries. */ }
    setRestored(true)
  }, [dashboard.user.id])
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current || !restored) return
    if (!/^[0-9]+$/.test(amount) || Number(amount) < 1 || Number(amount) > 10000000) {
      setError(new AuthError("validation_error", "Periksa Nominal pokok.", { amount: "Isi rupiah bulat dari 1 sampai 10.000.000." })); return
    }
    submitting.current = true; setPending(true); setError(null)
    const input = { merchant_code: merchant, amount: Number(amount), description }
    if (!key.current) key.current = crypto.randomUUID()
    try { sessionStorage.setItem(draftKey, JSON.stringify({ owner: dashboard.user.id, key: key.current, input })) } catch { /* Retry still uses the same ref. */ }
    try {
      const result = await createPayment(key.current, input)
      try { sessionStorage.removeItem(draftKey) } catch { /* The committed key remains idempotent. */ }
      window.location.assign(`/transaksi/${result.id}`)
    } catch (caught) {
      const error = caught instanceof AuthError ? caught : new AuthError("network_error", "Koneksi bermasalah. Coba periksa kembali pembayaran yang sama.")
      setError(error)
      const ambiguous = ["network_error", "database_unavailable", "idempotency_conflict"].includes(error.code)
      setUncertain(ambiguous)
      if (!ambiguous) { try { sessionStorage.removeItem(draftKey) } catch { /* No committed intent on validation failure. */ } }
      submitting.current = false; setPending(false)
    }
  }
  return <Card>
    <CardHeader><CardTitle>Buat pembayaran</CardTitle><CardDescription>Pilih Merchant dan nominal yang ingin diterima, lalu bagikan tautan pembayaran.</CardDescription></CardHeader>
    <CardContent><form onSubmit={submit} noValidate><FieldGroup>
      {error && <Alert variant="destructive"><AlertTitle>{uncertain ? "Hasil pembayaran belum dipastikan" : "Pembayaran belum dibuat"}</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {uncertain && <p role="status">Hasil belum pasti. Coba lagi untuk membuka pembayaran yang sama; isian tidak diubah.</p>}
      <Field data-disabled={pending || uncertain}><FieldLabel htmlFor="payment-merchant">Merchant</FieldLabel>
        <NativeSelect id="payment-merchant" name="merchant_code" value={merchant} onChange={e => setMerchant(e.target.value)} disabled={pending || uncertain}>
          <NativeSelectOption value="">Pilih Merchant</NativeSelectOption>
          {eligible.map(m => <NativeSelectOption key={m.id} value={m.code}>{m.name} ({m.code})</NativeSelectOption>)}
        </NativeSelect>
      </Field>
      <Field data-invalid={!!error?.fields.amount} data-disabled={pending || uncertain}>
        <FieldLabel htmlFor="payment-amount">Nominal pokok (Rp)</FieldLabel>
        <Input id="payment-amount" name="amount" inputMode="numeric" value={amount} onChange={e => setAmount(e.target.value)} disabled={pending || uncertain} aria-invalid={!!error?.fields.amount} aria-describedby={error?.fields.amount ? "payment-amount-error" : "payment-amount-help"} />
        <FieldDescription id="payment-amount-help">Rupiah bulat. Total pembayaran termasuk Kode unik maksimal Rp10.000.000.</FieldDescription>
        {error?.fields.amount && <FieldError id="payment-amount-error">{error.fields.amount}</FieldError>}
      </Field>
      <DetailSection title="Tambah deskripsi" defaultOpen={!!description}><Field data-disabled={pending || uncertain}><FieldLabel htmlFor="payment-description">Deskripsi publik</FieldLabel>
        <Textarea id="payment-description" name="description" value={description} onChange={e => setDescription(e.target.value)} maxLength={255} disabled={pending || uncertain} />
        <FieldDescription>Opsional; terlihat oleh siapa pun yang memiliki link. Jangan masukkan data rahasia.</FieldDescription>
      </Field></DetailSection>
      <Button type="submit" disabled={!restored || pending || (!uncertain && (eligible.length === 0 || dashboard.user.payments_blocked))}>{pending ? "Memproses…" : uncertain ? "Periksa pembayaran yang sama" : "Buat pembayaran"}</Button>
      {eligible.length === 0 && <p>Tidak ada Merchant siap. <a className="underline" href="/merchant">Periksa Merchant</a> atau <a className="underline" href="/koneksi">perbaiki koneksi</a>.</p>}
      {error?.code === "insufficient_credit" && <a className="underline" href="/kredit">Isi Kredit</a>}
      {dashboard.user.payments_blocked && <p>Pembuatan transaksi baru diblokir; hasil pembayaran yang sudah tersimpan tetap dapat dipulihkan.</p>}
    </FieldGroup></form></CardContent>
  </Card>
}

// Server timestamps anchor a monotonic elapsed clock, never the browser wall
// clock. Transport failures retain the last status, but cannot extend QR display.
export function usePaymentStatus<T extends PublicPayment>(initial: T, path: string) {
  const [payment, setPayment] = useState(initial)
  const [serverNow, setServerNow] = useState(Date.parse(initial.server_now))
  const [error, setError] = useState("")
  const [synchronized, setSynchronized] = useState(false)
  const refreshNow = useRef<() => void>(() => {})
  useEffect(() => {
    let active = true
    let terminal = initial.status === "success" || initial.status === "expired"
    let anchor = { server: Date.parse(initial.server_now), local: performance.now() }
    let controller: AbortController | null = null
    let poll: ReturnType<typeof setInterval> | undefined
    let deadline: ReturnType<typeof setTimeout> | undefined
    const updateTime = () => setServerNow(anchor.server + performance.now() - anchor.local)
    async function refresh() {
      if (!active || terminal || document.visibilityState !== "visible" || controller) return
      const request = new AbortController()
      controller = request
      const started = performance.now()
      try {
        const response = await fetch(path, { cache: "no-store", credentials: "same-origin", signal: AbortSignal.any([request.signal, AbortSignal.timeout(8000)]) })
        if (!response.ok) throw new Error("status unavailable")
        const latest: T = (await response.json()).data
        if (!active || request.signal.aborted) return
        // Count the round trip conservatively: a slow response cannot extend
        // the display deadline. Never rewind the previously established time.
        anchor = { server: Math.max(anchor.server + performance.now() - anchor.local, Date.parse(latest.server_now) + performance.now() - started), local: performance.now() }
        if (deadline) clearTimeout(deadline)
        const untilExpiry = Date.parse(latest.expires_at) - anchor.server
        if (untilExpiry > 0) deadline = setTimeout(updateTime, untilExpiry)
        setPayment(current => latest.status_version >= current.status_version ? latest : current)
        setSynchronized(true)
        terminal = latest.status === "success" || latest.status === "expired"
        if (terminal && poll) clearInterval(poll)
        setError(""); updateTime()
      } catch {
        if (active && !request.signal.aborted) setError("Status belum diperbarui. Periksa koneksi Anda atau coba lagi.")
      } finally { if (controller === request) controller = null }
    }
    function visibility() {
      if (document.visibilityState !== "visible") { controller?.abort(); controller = null }
      else { updateTime(); void refresh() }
    }
    const tick = setInterval(updateTime, 250)
    refreshNow.current = () => void refresh()
    if (!terminal) { poll = setInterval(() => void refresh(), 10000); void refresh() }
    document.addEventListener("visibilitychange", visibility)
    return () => { active = false; refreshNow.current = () => {}; controller?.abort(); clearInterval(tick); if (poll) clearInterval(poll); if (deadline) clearTimeout(deadline); document.removeEventListener("visibilitychange", visibility) }
  }, [initial, path])
  return { payment, serverNow, error, synchronized, retry: () => refreshNow.current() }
}

export function PaymentAmounts({ payment }: { payment: PublicPayment }) {
  return <dl className="grid gap-3 sm:grid-cols-3">
    <div><dt className="text-sm text-muted-foreground">Nominal pokok</dt><dd>{rupiah(payment.amount)}</dd></div>
    <div><dt className="text-sm text-muted-foreground">Kode unik</dt><dd>{rupiah(payment.unique_code)}</dd></div>
    <div><dt className="text-sm text-muted-foreground">Total pembayaran</dt><dd className="font-semibold">{rupiah(payment.total)}</dd></div>
  </dl>
}

export function PublicCheckout({ initial, token }: { initial: PublicPayment; token: string }) {
  const { payment, serverNow, error, synchronized, retry } = usePaymentStatus(initial, `/api/v1/public/payments/${encodeURIComponent(token)}`)
  const [imageError, setImageError] = useState(false)
  const [imageAttempt, setImageAttempt] = useState(0)
  const remaining = Math.max(0, Math.ceil((Date.parse(payment.expires_at) - serverNow) / 1000))
  // Do not render an invitation to pay from a possibly delayed SSR response.
  const showQRIS = synchronized && payment.status === "pending" && remaining > 0 && !!payment.qris_payload
  const checking = payment.status === "verifying" || (payment.status === "pending" && remaining === 0)
  const expired = payment.status === "expired"
  const success = payment.status === "success"
  const contact = payment.kind === "credit_purchase" ? "Atlas" : "Merchant"
  const whatsapp = `https://wa.me/${payment.whatsapp.replace(/\D/g, "")}`
  const StatusIcon = success ? CheckCircle2 : expired ? CircleHelp : checking ? LoaderCircle : Clock3
  return <main id="main" className="mx-auto flex max-w-lg flex-col gap-5 px-4 pt-6 pb-10 sm:px-6">
    <Card>
      <CardHeader className="text-center"><CardDescription>{payment.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran kepada"}</CardDescription><CardTitle><h1 className="break-words">{payment.merchant_name}</h1></CardTitle></CardHeader>
      <CardContent className="flex flex-col gap-5">
        <dl className="text-center"><dt className="text-sm text-muted-foreground">Total pembayaran</dt><dd className="mt-1 text-3xl font-semibold tracking-tight tabular-nums">{rupiah(payment.total)}</dd></dl>
        <section aria-label="Status pembayaran" className="flex flex-col items-center gap-4 text-center">
          {(success || expired || checking) && <StatusIcon aria-hidden="true" className="mt-3 size-12 text-primary" />}
          <p role="status">{success ? "Pembayaran berhasil dikonfirmasi." : expired ? "Pembayaran tidak terkonfirmasi dalam batas waktu." : checking ? "Masih memeriksa pembayaran tepat waktu." : "Menunggu pembayaran"}</p>
          {showQRIS && <>
            {imageError ? <Alert variant="destructive"><AlertTitle>QRIS belum dapat dimuat</AlertTitle><AlertDescription><p>Periksa koneksi lalu coba muat kembali.</p><Button variant="outline" onClick={() => { setImageError(false); setImageAttempt(attempt => attempt + 1) }}>Coba muat QRIS</Button></AlertDescription></Alert> : <img src={`/api/v1/public/payments/${encodeURIComponent(token)}/qris.png${imageAttempt ? `?retry=${imageAttempt}` : ""}`} onError={() => setImageError(true)} alt="QRIS pembayaran" className="size-72 max-w-full object-contain [image-rendering:pixelated]" width="288" height="288" />}
            <p aria-label="Sisa waktu pembayaran" className="text-sm tabular-nums">Sisa waktu <span className="font-semibold">{Math.floor(remaining / 60)}:{String(remaining % 60).padStart(2, "0")}</span></p>
          </>}
          {!synchronized && !error && !checking && !success && !expired && <p className="text-sm text-muted-foreground">Menyiapkan QRIS…</p>}
          {payment.kind === "credit_purchase" && <p className="text-sm text-muted-foreground">{success ? `${payment.amount.toLocaleString("id-ID")} Kredit ditambahkan ke saldo Anda.` : expired ? "Kredit belum ditambahkan dari pembayaran ini." : "Kredit ditambahkan setelah pembayaran dikonfirmasi."}</p>}
          {expired && <><p className="text-sm text-muted-foreground">Sudah membayar? Simpan bukti pembayaran dan hubungi {contact} sebelum membayar ulang.</p><a className={buttonVariants({ variant: "outline" })} href={whatsapp} rel="noreferrer">Hubungi {contact} via WhatsApp</a></>}
          {checking && <p className="text-sm text-muted-foreground">Jangan membayar ulang. Akhir pengecekan: {formatDateTime(payment.checking_ends_at)}.</p>}
        </section>
        {(success || expired) && payment.return_url && <FinalReturn url={payment.return_url} />}
        {error && <Alert variant="destructive"><AlertTitle>Koneksi bermasalah</AlertTitle><AlertDescription><p>{error}</p><Button variant="outline" onClick={retry}>Coba lagi</Button></AlertDescription></Alert>}
        <Separator />
        <Collapsible>
          <CollapsibleTrigger render={<Button variant="ghost" className="w-full justify-between" />}>Detail pembayaran<ChevronDown data-icon="inline-end" aria-hidden="true" /></CollapsibleTrigger>
          <CollapsibleContent><div className="flex flex-col gap-4 px-2 pt-3 pb-1">
            <dl className="grid grid-cols-2 gap-3"><div><dt className="text-muted-foreground">Nominal pokok</dt><dd>{rupiah(payment.amount)}</dd></div><div><dt className="text-muted-foreground">Kode unik</dt><dd>{rupiah(payment.unique_code)}</dd></div></dl>
            {payment.description && <p className="whitespace-pre-wrap break-words">{payment.description}</p>}
            <p className="text-muted-foreground">Batas pembayaran <time dateTime={payment.expires_at}>{formatDateTime(payment.expires_at)}</time></p>
            {payment.kind === "credit_purchase" && <p className="text-muted-foreground">Pembelian {payment.amount.toLocaleString("id-ID")} Kredit. Kode unik tidak ditambahkan ke saldo; tanpa biaya layanan.</p>}
          </div></CollapsibleContent>
        </Collapsible>
        <Collapsible>
          <CollapsibleTrigger render={<Button variant="ghost" className="w-full justify-between" />}>Butuh bantuan<ChevronDown data-icon="inline-end" aria-hidden="true" /></CollapsibleTrigger>
          <CollapsibleContent><div className="flex flex-col items-start gap-3 px-2 pt-3 pb-1 text-sm">
            {showQRIS && <p>Pindai QRIS dengan aplikasi pembayaran dan bayar sesuai total sebelum waktu habis.</p>}
            <p className="text-muted-foreground">Batas waktu halaman tidak membatalkan QRIS. Jika saldo sudah terpotong tetapi pembayaran belum terkonfirmasi, simpan bukti dan hubungi {contact}. Jangan membayar ulang sebelum mendapat kepastian.</p>
            {!expired && <a className="underline underline-offset-4" href={whatsapp} rel="noreferrer">Hubungi {contact} via WhatsApp</a>}
          </div></CollapsibleContent>
        </Collapsible>
      </CardContent>
    </Card>
  </main>
}

function FinalReturn({ url }: { url: string }) {
  const [ready, setReady] = useState(false)
  useEffect(() => {
    setReady(true)
    const timer = setTimeout(() => window.location.assign(url), 5000)
    return () => clearTimeout(timer)
  }, [url])
  return <div className="flex flex-col items-start gap-3">
    {ready && <p role="status">Kembali otomatis dalam 5 detik.</p>}
    <a href={url} className={buttonVariants()} rel="noreferrer">Kembali sekarang</a>
  </div>
}

export function PaymentDetail({ initial }: { initial: Payment }) {
  const { payment, serverNow, error } = usePaymentStatus(initial, `/api/v1/dashboard/transactions/${encodeURIComponent(initial.id)}`)
  const [copied, setCopied] = useState("")
  async function copy(value: string, label: string) {
    try { await navigator.clipboard.writeText(value); setCopied(`${label} disalin.`) }
    catch { setCopied("Clipboard belum tersedia. Pilih dan salin teks dari kolom tersimpan.") }
  }
  return <Card>
    <CardHeader><CardDescription>{payment.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran pelanggan"}</CardDescription><CardTitle>{payment.merchant_name}</CardTitle></CardHeader>
    <CardContent className="flex flex-col gap-6">
      <div className="flex flex-col gap-2"><p role="status" className="font-medium">{statusLabel[payment.status]}</p><dl><dt className="text-sm text-muted-foreground">Total pembayaran</dt><dd className="text-3xl font-semibold tabular-nums">{rupiah(payment.total)}</dd></dl>{payment.kind === "credit_purchase" && <p>{payment.amount.toLocaleString("id-ID")} Kredit{payment.status === "success" ? " ditambahkan ke saldo." : " setelah pembayaran berhasil."}</p>}</div>
      {payment.kind !== "credit_purchase" && payment.connection && (payment.connection.status === "credentials_rejected" || payment.connection.credential_incident) && <Alert><AlertTitle>Koneksi perlu diperbaiki</AlertTitle><AlertDescription><a className="underline" href={`/koneksi#connection-${payment.connection.id}`}>Perbarui token koneksi {payment.merchant_code}</a></AlertDescription></Alert>}
      {error && <Alert variant="destructive"><AlertTitle>Status belum diperbarui</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
      <dl className="grid gap-3 text-sm sm:grid-cols-2"><div><dt className="text-muted-foreground">Waktu dibuat</dt><dd>{formatDateTime(payment.created_at)}</dd></div><div><dt className="text-muted-foreground">Batas pembayaran</dt><dd>{formatDateTime(payment.expires_at)}</dd></div></dl>
      {payment.status === "pending" && serverNow < Date.parse(payment.expires_at) && <p>Bagikan tautan kepada Pembayar, lalu pantau status di halaman ini. Status diperbarui otomatis.</p>}
      {(payment.status === "verifying" || (payment.status === "pending" && serverNow >= Date.parse(payment.expires_at))) && <p>Masih memeriksa pembayaran tepat waktu. Jangan meminta Pembayar membayar ulang sebelum hasil pasti.</p>}
      <Field><FieldLabel htmlFor="saved-link">Tautan pembayaran tersimpan</FieldLabel><Input id="saved-link" value={payment.payment_url} readOnly /><div className="flex flex-wrap gap-3"><Button onClick={() => void copy(payment.payment_url, "Tautan pembayaran")}>Salin tautan pembayaran</Button><a href={payment.payment_url} className={buttonVariants({ variant: "outline" })}>Buka halaman Pembayar</a></div></Field>
      {copied && <p role="status">{copied}</p>}
      {(payment.status === "expired" || payment.status === "success" || serverNow >= Date.parse(payment.expires_at)) && <p className="text-sm text-muted-foreground">Link tetap tersedia untuk melihat hasil. Jangan gunakan QRIS historis untuk meminta pembayaran baru.</p>}
      {payment.credit_adjustment && <Alert data-testid="purchase-resolution"><AlertTitle>Diselesaikan melalui Penyesuaian Kredit</AlertTitle><AlertDescription>Pembelian asal tetap expired. Posting terpisah menambahkan {payment.credit_adjustment.delta.toLocaleString("id-ID")} Kredit, tanpa Kode unik. ID penyesuaian: <span className="break-all">{payment.credit_adjustment.id}</span>. <a className="underline" href="/kredit#riwayat">Lihat riwayat Kredit</a></AlertDescription></Alert>}
      {payment.kind === "credit_purchase" && payment.status !== "success" && <a className="underline" href={`https://wa.me/${payment.whatsapp.replace(/\D/g, "")}`} rel="noreferrer">Hubungi Atlas via WhatsApp</a>}
      <Separator />
      <ContextPanel title="Rincian pembayaran">
      <PaymentAmounts payment={payment} />
      <dl className="grid min-w-0 gap-3 sm:grid-cols-2">
        <div><dt className="text-sm text-muted-foreground">Merchant historis</dt><dd className="break-all">{payment.merchant_name} ({payment.merchant_code}) · {payment.whatsapp}</dd></div>
        <div><dt className="text-sm text-muted-foreground">Referensi tersimpan</dt><dd className="break-all">Reference ID: {payment.reference_id || "Tidak diisi"}</dd></div>
      </dl>
      {payment.description && <p className="whitespace-pre-wrap break-words">{payment.description}</p>}
      {payment.kind === "credit_purchase" ? <p>Biaya layanan Atlas: 0 Kredit. Pembelian menambah {payment.amount.toLocaleString("id-ID")} Kredit setelah sukses; Kode unik tidak dikreditkan.</p> : <p>Biaya layanan tersimpan: {payment.fee.toLocaleString("id-ID")} Kredit · tarif {payment.rate_percent}%. Dipotong hanya setelah sukses.</p>}
      <p>Akhir pengecekan: {formatDateTime(payment.checking_ends_at)}</p>
      </ContextPanel>
      <ContextPanel title="Teknis dan integrasi">
      <p className="break-all">ID transaksi: {payment.id} · versi {payment.status_version}</p>
      <p>Mode: {payment.mode}</p>
      {payment.callback_url && <p className="break-all">Callback: {payment.callback_url}</p>}
      {payment.metadata && <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all">{JSON.stringify(payment.metadata, null, 2)}</pre>}
       {payment.provider_evidence ? <ContextPanel title="Bukti provider"><ProviderEvidenceDetail evidence={payment.provider_evidence} /></ContextPanel> : <p>Belum ada bukti provider yang dikaitkan.</p>}
      {payment.connection && <ProviderConnectionDetail connection={payment.connection} />}
      {payment.kind !== "credit_purchase" && <WebhookHistory paymentID={payment.id} statusVersion={payment.status_version} />}
      <Field><FieldLabel htmlFor="saved-qris">Payload QRIS tersimpan</FieldLabel><Textarea id="saved-qris" value={payment.qris_payload} readOnly /><Button variant="outline" onClick={() => void copy(payment.qris_payload, "Payload")}>Salin payload QRIS</Button><FieldDescription>Payload historis tidak dapat dicabut. Jangan tampilkan untuk mengajak pembayaran setelah tenggat.</FieldDescription></Field>
      </ContextPanel>
    </CardContent>
  </Card>
}

function ProviderEvidenceDetail({ evidence }: { evidence: ProviderEvidence }) {
  return <Card>
    <CardHeader><CardTitle>Bukti provider</CardTitle><CardDescription>{evidence.provenance.kind === "synthetic" ? "Bukti uji sintetis — bukan verifikasi provider live" : "Dasar pencocokan tersimpan; bukan identitas invoice resmi provider."}</CardDescription></CardHeader>
    <CardContent><dl className="flex flex-col gap-3">
      <div><dt className="text-sm text-muted-foreground">ID transaksi provider</dt><dd className="break-all">{evidence.id}</dd></div>
      <div><dt className="text-sm text-muted-foreground">Provider / koneksi</dt><dd className="break-all">{evidence.provider} / {evidence.connection_id}</dd></div>
      <div><dt className="text-sm text-muted-foreground">Outlet</dt><dd>{evidence.outlet_name || "Tidak tersedia"} · {evidence.outlet_id || "Tanpa ID outlet"}</dd></div>
      <div><dt className="text-sm text-muted-foreground">Nominal bruto / status provider</dt><dd>{rupiah(evidence.amount)} · {evidence.status} ({evidence.raw_status})</dd></div>
      {evidence.raw_amount && <div><dt className="text-sm text-muted-foreground">Nominal mentah / kanal</dt><dd>{evidence.raw_amount} · metode {evidence.payment_method} · jenis {evidence.transaction_type} · service {evidence.service}</dd></div>}
      <div><dt className="text-sm text-muted-foreground">Waktu diterima provider</dt><dd><time dateTime={evidence.received_at}>{formatDateTime(evidence.received_at, true)}</time> · presisi {evidence.time_precision}</dd></div>
      <div><dt className="text-sm text-muted-foreground">Sumber bukti</dt><dd className="break-all">{evidence.provenance.reference}</dd></div>
      {evidence.semantics_reference && <div><dt className="text-sm text-muted-foreground">Dasar pemetaan nominal dan waktu</dt><dd className="break-all">{evidence.semantics_reference} · identitas permanen akun belum terverifikasi; namespace memakai koneksi persisten.</dd></div>}
      <div><dt className="text-sm text-muted-foreground">SHA-256 bukti</dt><dd className="break-all">{evidence.provenance.body_sha256}</dd></div>
    </dl></CardContent>
  </Card>
}

export function PaymentNotFound() {
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><h1 className="section-heading">Pembayaran tidak ditemukan</h1><p>Pembayaran tidak ditemukan atau bukan milik akun Anda.</p><a href="/transaksi" className="underline">Riwayat transaksi</a></main>
}

export function PaymentUnavailable() {
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><h1 className="section-heading">Pembayaran belum dapat dimuat</h1><p>Layanan sedang terganggu atau akses belum tersedia. Kegagalan baca bukan hasil pembayaran atau bukti yang kosong.</p><a href="" className="underline">Coba muat ulang</a></main>
}
