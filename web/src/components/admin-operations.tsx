import { useEffect, useState, type ReactNode } from "react"
import { OperationalList } from "@/components/operational-list"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { adminRequest } from "@/lib/admin-request"
import { exactNumber, operationTime, transactionLink, userLink, type ConnectionDiagnostic, type Job, type PlatformSummary, type RunInspection, type TransactionInspection, type TransactionResult } from "@/lib/admin-operations"
import { rupiah, statusLabel } from "@/components/payment"
import type { AdminDashboard } from "@/lib/admin"
import type { Batch } from "@/lib/admin-credit-batch"
import { PrunedWebhookNotice } from "@/components/webhook-history"
import { AdminDisclosure } from "@/components/admin-disclosure"
import { connectionStatus } from "@/components/provider-connection"
import { auditLabel, auditLabels, auditResult } from "@/lib/audit-labels"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useNavigate } from "@tanstack/react-router"
import { ArrowRight, Coins, Link2, Receipt, Users, Webhook } from "lucide-react"
import { MetricCard } from "@/components/metric-card"
import { PaymentStatus } from "@/components/payment-status"

export function PlatformOverview({ summary: s }: { summary: PlatformSummary }) {
  return <section aria-labelledby="platform-summary" className="flex flex-col gap-4">
    <h2 id="platform-summary" className="font-heading text-xl font-semibold">Ringkasan platform</h2>
    <p className="text-sm text-muted-foreground">Seluruh waktu · nominal hanya dari transaksi sukses.</p>
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <MetricCard title="Pengguna" description="Akun terdaftar" value={s.user_count.toLocaleString("id-ID")} icon={Users}><a href="/admin/pengguna" className={buttonVariants({ variant: "link" })}>Periksa pengguna dan riwayat</a></MetricCard>
      <MetricCard title="Pembayaran pelanggan" description={`${s.payment_count} transaksi · ${s.successful_payment_count} sukses`} value={`${s.active_payment_count.toLocaleString("id-ID")} aktif`} icon={Receipt}><p className="w-full text-xs text-muted-foreground">Pokok sukses Rp{exactNumber(s.payment_principal_exact)}</p><a href="/admin/transaksi?kind=payment" className={buttonVariants({ variant: "link" })}>Telusuri pembayaran pelanggan</a></MetricCard>
      <MetricCard title="Pembelian Kredit" description={`${s.purchase_count} permintaan · nominal pokok sukses`} value={`Rp${exactNumber(s.purchase_principal_exact)}`} icon={Coins}><a href="/admin/transaksi?kind=credit_purchase" className={buttonVariants({ variant: "link" })}>Telusuri pembelian Kredit</a></MetricCard>
    </div>
    <AdminAttention summary={s} />
    <AdminDisclosure title="Rincian nominal dan aktivitas Kredit"><dl className="grid gap-4 text-sm sm:grid-cols-2">
      <div><dt>Total pembayaran sukses, termasuk Kode unik</dt><dd>Rp{exactNumber(s.payment_total_exact)}</dd></div><div><dt>Total pembelian Kredit sukses</dt><dd>Rp{exactNumber(s.purchase_total_exact)} · Kode unik tidak dikreditkan</dd></div>
      <div><dt>Saldo Kredit keseluruhan</dt><dd>{exactNumber(s.credit_balance_exact)} Kredit</dd></div><div><dt>Biaya layanan tercatat</dt><dd>{exactNumber(s.service_fees_exact)} Kredit</dd></div>
      <div><dt>Pemberian Admin</dt><dd>{exactNumber(s.grants_exact)} Kredit</dd></div><div><dt>Bonus pendaftaran</dt><dd>{exactNumber(s.registration_bonus_exact)} Kredit</dd></div><div><dt>Penyesuaian bersih</dt><dd>{exactNumber(s.adjustments_exact)} Kredit</dd></div>
    </dl><p className="text-sm text-muted-foreground">Kredit adalah saldo layanan, bukan dana yang dapat dicairkan. Aktivitas di atas berasal dari posting Kredit, bukan perkiraan biaya transaksi menunggu.</p></AdminDisclosure>
  </section>
}

export function AdminAttention({ summary: s }: { summary: PlatformSummary }) {
  const items = [
    { title: "Koneksi perlu perhatian", count: s.problem_connection_count, icon: Link2, href: "/admin/operasional?connection_status=problem", action: "Periksa koneksi bermasalah" },
    { title: "Run webhook gagal final", count: s.failed_webhook_count, icon: Webhook, href: "/admin/operasional?webhook_status=failed", action: "Selidiki webhook gagal" },
    { title: "Penerima batch gagal", count: s.failed_batch_recipient_count, icon: Users, href: "/admin/operasional?batch_status=failed", action: "Periksa batch pemberian" },
  ]
  return <Card><CardHeader><CardTitle>Perlu perhatian</CardTitle><CardDescription>{items.every(item => item.count === 0) ? "Tidak ada masalah tercatat pada ringkasan ini." : "Buka masalah untuk memeriksa sumber dan tindak lanjutnya."}</CardDescription></CardHeader><CardContent><ul className="grid gap-3 lg:grid-cols-3">{items.map(({ title, count, icon: Icon, href, action }) => <li key={title} className="flex min-w-0 flex-col gap-3 rounded-lg border p-4"><div className="flex items-center justify-between gap-3"><Icon className="size-4 text-muted-foreground" aria-hidden="true" /><Badge variant={count > 0 ? "warning" : "secondary"}>{count}</Badge></div><p className="text-sm font-medium">{title}: {count}</p><a href={href} className={buttonVariants({ variant: "link", className: "mt-auto h-auto justify-start whitespace-normal px-0 text-left" })}>{action}<ArrowRight data-icon="inline-end" aria-hidden="true" /></a></li>)}</ul></CardContent></Card>
}

export function AdminTransactions({ initial }: { initial: string }) {
  return <OperationalList<TransactionResult> endpoint="/api/v1/admin/transactions" initial={initial} urlPrefix="" columns={["Pembayaran / Merchant", "Pengguna", "Dibuat", "Total pembayaran", "Status", "Aksi"]} label="Hasil transaksi" fields={[
    { name: "q", label: "Email, ID transaksi, ID Pengguna, atau Reference ID" },
    { name: "kind", label: "Jenis transaksi", options: { payment: "Pembayaran pelanggan", credit_purchase: "Pembelian Kredit" } },
    { name: "status", label: "Status transaksi", options: { active: "Aktif", ...statusLabel } },
    { name: "user_id", label: "ID Pengguna" }, { name: "connection_id", label: "ID koneksi" },
  ]}>{(item, _index, query) => [<div><p className="font-medium">{item.payment.merchant_name}</p><p className="text-xs text-muted-foreground">{item.payment.kind === "credit_purchase" ? "Pembelian Kredit" : item.payment.reference_id || `Pembayaran ${item.payment.id.slice(-8)}`}</p></div>, item.email, operationTime(item.payment.created_at), <strong className="block text-right tabular-nums">{rupiah(item.payment.total)}</strong>, <PaymentStatus status={item.payment.status} />, <a href={transactionLink(item.payment.id, `/admin/transaksi?${query}`)} className={buttonVariants({ variant: "link", className: "px-0" })}>Selidiki transaksi</a>]}</OperationalList>
}

export function WebhookRuns({ initial = "", owner = false }: { initial?: string; owner?: boolean }) {
  return <OperationalList<RunInspection> endpoint={owner ? "/api/v1/dashboard/webhook-failures" : "/api/v1/admin/webhook-runs"} initial={initial} urlPrefix={owner ? undefined : "webhook_"} columns={["Pengiriman", "Dibuat", "Kondisi / upaya", "Aksi"]} label="Hasil webhook" fields={owner ? [] : [{ name: "status", label: "Status run webhook", options: { failed: "Gagal final", pending: "Menunggu / retry", delivered: "Diterima" } }, { name: "payment_id", label: "ID transaksi webhook" }, { name: "event_id", label: "ID event webhook" }]}>{run => [run.kind === "manual" ? "Replay manual" : "Pengiriman otomatis", operationTime(run.created_at), <div><p>{run.status === "failed" ? "Jendela retry berakhir" : run.status === "delivered" ? "Diterima (2xx)" : "Menunggu pengiriman / retry"}</p><p>{run.attempts} upaya · tenggat {operationTime(run.deadline)}</p><PrunedWebhookNotice count={run.pruned_attempts} /></div>, <div className="flex flex-col items-start gap-3"><a href={owner ? `/transaksi/${encodeURIComponent(run.payment_id)}?${new URLSearchParams({ returnTo: `/webhook-gagal${initial ? `?${initial}` : ""}` })}` : transactionLink(run.payment_id)} className="underline">{owner ? `Buka transaksi ${run.payment_id}` : "Buka transaksi"}</a><AdminDisclosure title="Rincian run dan upaya">{owner && <p className="break-all">Pembayaran {run.payment_id} · Merchant {run.merchant_id}. Nama Merchant tidak tersedia pada daftar ini; buka transaksi untuk memeriksanya.</p>}{run.status === "pending" && <p>Upaya berikutnya: {operationTime(run.next_attempt_at)}. Belum gagal final.</p>}{run.attempts === 0 && <p>Belum ada request terkirim.</p>}<RunHistory run={run} /></AdminDisclosure></div>]}</OperationalList>
}

function RunHistory({ run }: { run: RunInspection }) {
  return <><p className="break-all">Run: {run.id} · Event: {run.event_id}</p><ol aria-label="Upaya pengiriman" className="flex min-w-0 flex-col gap-3">{run.history.map(a => <li key={a.number}><p>Upaya {a.number} · {operationTime(a.started_at)} · HTTP {a.http_status ?? "—"} · {a.outcome}</p><p className="break-all">{a.destination}</p><p>Versi konfigurasi {a.configuration_version}</p></li>)}</ol></>
}

export function AdminInspection({ id, returnTo = "/admin/transaksi" }: { id: string; returnTo?: string }) {
  const [detail, setDetail] = useState<TransactionInspection | null>(null)
  const [error, setError] = useState("")
  const [reload, setReload] = useState(0)
  useEffect(() => {
    let active = true; setDetail(null); setError("")
    void adminRequest<TransactionInspection>(`transactions/${encodeURIComponent(id)}`).then(data => { if (active) setDetail(data) }, caught => { if (active) setError(caught.message) })
    return () => { active = false }
  }, [id, reload])
  if (error) return <Alert variant="destructive"><AlertTitle>Transaksi belum dapat dimuat</AlertTitle><AlertDescription>{error}<Button variant="outline" onClick={() => setReload(value => value + 1)}>Coba lagi</Button></AlertDescription></Alert>
  if (!detail) return <p role="status">Memuat sumber transaksi…</p>
  const p = detail.payment
  return <>
    <a href={returnTo} className="underline">Kembali ke hasil transaksi</a>
    <Card><CardHeader><CardTitle><h2>Ringkasan transaksi</h2></CardTitle><CardDescription>{p.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran pelanggan"} · {operationTime(p.created_at)}</CardDescription></CardHeader><CardContent className="flex min-w-0 flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3"><PaymentStatus status={p.status} /><strong className="stat-value">{rupiah(p.total)}</strong></div>
      <p className="break-all">{detail.email}</p><p>{p.merchant_name}</p>
      <p>Nominal pokok {rupiah(p.amount)} + Kode unik {p.unique_code}</p><p>Biaya layanan {p.fee} Kredit · tarif tersimpan {p.rate_percent}%</p>
      <p>Batas pembayaran {operationTime(p.expires_at)}</p>
      {(p.status === "expired" || p.status === "success") && <p className="text-sm text-muted-foreground">Status final. Penyesuaian Kredit dicatat terpisah, tanpa mengubah transaksi asal.</p>}
    </CardContent><CardFooter className="flex flex-wrap gap-4"><a href={userLink(detail.user_id, { returnTo: transactionLink(id, returnTo) })} className="underline">Periksa pengguna</a><a href={`/admin/operasional?connection_q=${detail.connection_id}`} className="underline">Diagnostik koneksi</a>{p.kind === "credit_purchase" && <a href="/admin/merchant-atlas" className="underline">Merchant Atlas</a>}</CardFooter></Card>
    <Card><CardHeader><CardTitle>Posting Kredit dan penyesuaian</CardTitle><CardDescription>Sumber ledger tertaut pada transaksi ini saja.</CardDescription></CardHeader><CardContent className="flex flex-col gap-3">
      {detail.adjustment && <><p className="break-all">Pemeriksaan manual terpisah · ID provider {detail.adjustment.provider_id} · Referensi {detail.adjustment.source_reference}</p><p>{detail.adjustment.reason}</p></>}
      {detail.postings.length === 0 && <p>Belum ada posting Kredit terkait.</p>}
      {detail.postings.map(entry => <div key={entry.id} className="flex flex-col gap-2"><p className="break-all">{entry.kind} · {entry.id}</p><p>{entry.delta} Kredit · saldo sesudah {exactNumber(entry.balance_after_exact)}</p>{entry.adjustment_id && <a href={`/admin/penyesuaian-kredit?adjustment_id=${entry.adjustment_id}`} className="underline">Periksa penyesuaian {entry.adjustment_id}</a>}</div>)}
    </CardContent></Card>
    <AdminDisclosure title="Snapshot dan referensi internal"><p className="break-all">ID transaksi {p.id} · versi status {p.status_version}</p><p>{p.merchant_code} · Akhir pengecekan {operationTime(p.checking_ends_at)}</p><p className="break-all">Reference ID: {p.reference_id || "Tidak diisi"} · Koneksi {detail.connection_id} · Merchant {detail.merchant_id}</p><pre className="whitespace-pre-wrap break-all text-sm">{JSON.stringify(p, null, 2)}</pre></AdminDisclosure>
    <AdminDisclosure title="Bukti provider"><p>{p.provider_evidence?.provenance.kind === "synthetic" ? "Bukti uji sintetik — bukan hasil provider live." : p.provider_evidence ? "Bukti pencocokan tersimpan, bukan identitas invoice resmi." : "Belum ada bukti pencocokan otomatis."}</p><pre className="whitespace-pre-wrap break-all text-sm">{p.provider_evidence ? JSON.stringify(p.provider_evidence, null, 2) : "Tidak ada bukti otomatis; penyesuaian manual tetap terpisah."}</pre></AdminDisclosure>
    <AdminDisclosure title="Event dan run webhook">
      {detail.events.length === 0 && <p>Belum ada event tercatat.</p>}
      {detail.events.map(event => <Card key={event.id}><CardHeader><CardTitle>Event versi {event.status_version}</CardTitle><CardDescription>{operationTime(event.occurred_at)}</CardDescription></CardHeader><CardContent><AdminDisclosure title="Body event asli"><p className="break-all">Event {event.id}</p><pre className="whitespace-pre-wrap break-all text-sm">{event.body}</pre></AdminDisclosure></CardContent></Card>)}
      <WebhookRuns initial={new URLSearchParams({ payment_id: id }).toString()} />
    </AdminDisclosure>
  </>
}

function WorkArea({ value, children }: { value: string; children: ReactNode }) {
  return <TabsContent value={value} keepMounted className="data-[hidden]:hidden"><div className="flex min-w-0 flex-col gap-4 rounded-xl border p-4">{children}</div></TabsContent>
}

export function Operations({ filters, summary }: { filters: Record<string, string>; summary: PlatformSummary }) {
  const navigate = useNavigate()
  const initialArea = ["connections", "webhook", "jobs", "batch"].includes(filters.area) ? filters.area : filters.webhook_status || filters.webhook_payment_id || filters.webhook_event_id ? "webhook" : filters.batch_status ? "batch" : filters.job_kind || filters.job_status ? "jobs" : "connections"
  const [area, setArea] = useState(initialArea)
  useEffect(() => setArea(initialArea), [initialArea])
  return <>
    <AdminAttention summary={summary} />
    <Tabs value={area} onValueChange={value => { if (typeof value === "string") { setArea(value); void navigate({ to: "/admin/operasional", search: previous => ({ ...previous, area: value }), resetScroll: false }) } }}><TabsList aria-label="Area operasional" className="h-auto max-w-full flex-wrap"><TabsTrigger value="connections">Koneksi provider</TabsTrigger><TabsTrigger value="webhook">Run webhook</TabsTrigger><TabsTrigger value="jobs">Pekerjaan persisten</TabsTrigger><TabsTrigger value="batch">Batch pemberian Kredit</TabsTrigger></TabsList>
    <WorkArea value="connections">
    <OperationalList<ConnectionDiagnostic> endpoint="/api/v1/admin/operations/connections" urlPrefix="connection_" columns={["Pemakai", "Kondisi", "Pengecekan terakhir", "Aksi / diagnostik"]} initial={new URLSearchParams({ status: filters.connection_status ?? (filters.connection_q ? "" : "problem"), q: filters.connection_q ?? "" }).toString()} label="Hasil koneksi" emptyTitle="Tidak ada koneksi sesuai filter" fields={[{ name: "q", label: "Email, ID Pengguna, atau ID koneksi" }, { name: "status", label: "Kondisi koneksi", options: { problem: "Perlu perhatian", ...connectionStatus } }]}>{c => [c.email || "Koneksi Merchant Atlas", <div>{connectionStatus[c.status]}{c.incident_open && <p>Insiden kredensial masih terbuka.</p>}</div>, operationTime(c.last_checked_at), <div className="flex flex-col gap-3">
      <p>Hasil pengecekan terakhir: {operationTime(c.last_checked_at)}</p>
      {c.incident_open && <p>Insiden kredensial masih terbuka. Periksa pembaruan token dan hasil akses berikutnya.</p>}
      <AdminDisclosure title="Investigasi koneksi"><p className="break-all">ID koneksi: {c.id}</p><p>Upaya terakhir: {operationTime(c.last_attempt_at)}</p><p>Keberhasilan akses terakhir: {operationTime(c.last_success_at)}</p><p>Kegagalan akses terakhir: {operationTime(c.last_failure_at)}</p><p>Error tersanitasi: {c.last_failure || "Tidak ada"}</p>
        <p>{c.diagnostic_state === "expired" ? "Diagnostik telah dibersihkan setelah retensi 7 hari. Kondisi koneksi dan riwayat transaksi tetap tersedia." : c.diagnostic_state === "unavailable" ? "Belum ada detail diagnostik tersimpan; ini bukan bukti bahwa koneksi sehat." : "Detail diagnostik tersanitasi tersedia."}</p>
        <p>Diagnostik: {c.diagnostic_state} · direkam {operationTime(c.diagnostic_recorded_at)} · retensi sampai {operationTime(c.diagnostic_expires_at)}</p>
        {c.diagnostic && <><p>{c.diagnostic.source === "synthetic" ? "Diagnostik sintetik — bukan provider live." : "Diagnostik historis tersimpan — bukan verifikasi provider live."}</p><pre className="whitespace-pre-wrap break-all text-sm">{JSON.stringify(c.diagnostic, null, 2)}</pre></>}
        <p>Membaca halaman tidak menguji token. Berhasil digunakan bukan verifikasi kepemilikan QRIS.</p>
      </AdminDisclosure>
    <div className="flex flex-wrap gap-4">{c.user_id ? <a href={userLink(c.user_id)} className="underline">Periksa pengguna</a> : <a href="/admin/merchant-atlas" className="underline">Merchant Atlas</a>}<a href={`/admin/transaksi?connection_id=${encodeURIComponent(c.id)}`} className="underline">Transaksi pada koneksi</a></div></div>]}</OperationalList>
    </WorkArea>
    <WorkArea value="webhook"><p>Gagal final berarti jendela retry berakhir. Kegagalan sementara masih dapat dicoba kembali.</p><WebhookRuns initial={new URLSearchParams({ status: filters.webhook_status ?? "failed", payment_id: filters.webhook_payment_id ?? "", event_id: filters.webhook_event_id ?? "" }).toString()} /></WorkArea>
    <WorkArea value="jobs"><p>Status berasal dari antrean tersimpan, bukan heartbeat proses. Running hanya berarti lease belum kedaluwarsa.</p>
    <OperationalList<Job> endpoint="/api/v1/admin/operations/jobs" urlPrefix="job_" columns={["Pekerjaan", "Status", "Jadwal", "Progres", "Aksi / rincian"]} label="Hasil pekerjaan" fields={[{ name: "kind", label: "Jenis pekerjaan", options: { connection: "Provider", deadline: "Deadline pembayaran", webhook: "Pengiriman webhook", batch: "Batch Kredit", webhook_summary: "Ringkasan webhook", retention: "Retensi" } }, { name: "status", label: "Status pekerjaan", options: { due: "Due", running: "Running", retry: "Retry", scheduled: "Terjadwal", paused: "Kredensial ditolak", idle: "Tanpa transaksi aktif" } }]}>{j => [j.kind, j.status, operationTime(j.due_at), `${j.attempts} ${j.kind === "retention" ? "batch berhasil" : "upaya"}`, <div><AdminDisclosure title="Rincian pekerjaan"><p>{j.id}</p><p>Lease sampai {operationTime(j.lease_until)}</p>{j.kind === "retention" && <p>Cleanup terakhir: {operationTime(j.last_completed_at)} · {j.last_cleaned} data · total dibersihkan: {j.total_cleaned}</p>}</AdminDisclosure>{j.kind !== "retention" && (j.payment_id ? <a href={transactionLink(j.payment_id)} className="underline">Sumber transaksi</a> : j.batch_id ? <a href={`/admin/kredit-massal?batch_id=${encodeURIComponent(j.batch_id)}`} className="underline">Hasil batch</a> : <a href={`/admin/transaksi?connection_id=${j.id}`} className="underline">Transaksi koneksi</a>)}</div>]}</OperationalList>
    </WorkArea>
    <WorkArea value="batch"><p>Daftar mencakup semua batch. Buka batch dengan penerima gagal untuk memeriksa hasil dan melanjutkan pemberian.</p>
    <OperationalList<Batch> endpoint="/api/v1/admin/credit-batches" urlPrefix="batch_" columns={["Pemberian massal", "Dibuat", "Status", "Progres", "Aksi"]} label="Hasil batch">{b => [b.reason, operationTime(b.created_at), b.status, <p>Total {b.total} · berhasil {b.succeeded} · gagal {b.failed} · sisa {b.remaining}</p>, <a href={`/admin/kredit-massal?batch_id=${encodeURIComponent(b.id)}`} className="underline">Periksa batch</a>]}</OperationalList>
    </WorkArea></Tabs>
  </>
}

type Audit = AdminDashboard["audit"][number]
function auditLink(e: Audit) {
  if (e.action.startsWith("account_") || e.action === "admin_credit_granted") return userLink(e.target)
  if (e.action.startsWith("global_settings_")) return "/admin/pengaturan"
  if (e.action === "atlas_merchant_configured") return "/admin/merchant-atlas"
  if (e.action.startsWith("admin_credit_batch_")) return `/admin/kredit-massal?batch_id=${encodeURIComponent(e.target.split("/")[0])}`
  if (e.action === "admin_credit_adjusted") return `/admin/penyesuaian-kredit?adjustment_id=${encodeURIComponent(e.target)}`
  return "/admin"
}
export function UnifiedAudit() {
  return <OperationalList<Audit> endpoint="/api/v1/admin/audit" urlPrefix="" columns={["Tindakan", "Waktu", "Pelaku / sasaran", "Hasil", "Aksi"]} label="Daftar audit" fields={[{ name: "action", label: "Tindakan audit", options: auditLabels }, { name: "target", label: "Sasaran (ID tepat)" }]}>{e => [auditLabel(e.action), operationTime(e.occurred_at), <div><p>{e.actor}</p><p>{e.target}</p></div>, <span className="whitespace-nowrap">{auditResult(e.result)}</span>, <div className="flex flex-col gap-2"><a href={auditLink(e)} className="underline">Buka sumber tindakan</a><AdminDisclosure title="Kode dan alasan audit"><p>{e.action} · {e.result}</p><p className="whitespace-pre-wrap break-words">{e.reason || "Tidak ada alasan tambahan."}</p></AdminDisclosure></div>]}</OperationalList>
}
