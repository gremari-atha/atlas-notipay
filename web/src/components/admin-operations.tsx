import { useEffect, useState } from "react"
import { OperationalList } from "@/components/operational-list"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { adminRequest } from "@/lib/admin-request"
import { exactNumber, operationTime, transactionLink, userLink, type ConnectionDiagnostic, type Job, type PlatformSummary, type RunInspection, type TransactionInspection, type TransactionResult } from "@/lib/admin-operations"
import { rupiah, statusLabel } from "@/components/payment"
import type { AdminDashboard } from "@/lib/admin"
import type { Batch } from "@/lib/admin-credit-batch"
import { PrunedWebhookNotice } from "@/components/webhook-history"
import { AdminDisclosure } from "@/components/admin-disclosure"
import { connectionStatus } from "@/components/provider-connection"

export function PlatformOverview({ summary: s }: { summary: PlatformSummary }) {
  return <section aria-labelledby="platform-summary" className="flex flex-col gap-4">
    <h2 id="platform-summary" className="font-heading text-xl font-semibold">Ringkasan platform</h2>
    <p className="text-sm text-muted-foreground">Seluruh waktu · nominal hanya dari transaksi sukses.</p>
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <Card><CardHeader><CardTitle>Pengguna</CardTitle><CardDescription>Akun terdaftar</CardDescription></CardHeader><CardContent><p className="font-heading text-3xl font-semibold">{s.user_count.toLocaleString("id-ID")}</p></CardContent><CardFooter><a href="/admin/pengguna" className="underline">Periksa pengguna dan riwayat</a></CardFooter></Card>
      <Card><CardHeader><CardTitle>Pembayaran pelanggan</CardTitle><CardDescription>{s.payment_count} transaksi · {s.successful_payment_count} sukses</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p className="font-heading text-3xl font-semibold">{s.active_payment_count.toLocaleString("id-ID")} aktif</p><p>Pokok sukses Rp{exactNumber(s.payment_principal_exact)}</p></CardContent><CardFooter><a href="/admin/transaksi?kind=payment" className="underline">Telusuri pembayaran pelanggan</a></CardFooter></Card>
      <Card><CardHeader><CardTitle>Pembelian Kredit</CardTitle><CardDescription>{s.purchase_count} permintaan pembelian</CardDescription></CardHeader><CardContent><p>Pokok sukses</p><p className="font-heading text-3xl font-semibold">Rp{exactNumber(s.purchase_principal_exact)}</p></CardContent><CardFooter><a href="/admin/transaksi?kind=credit_purchase" className="underline">Telusuri pembelian Kredit</a></CardFooter></Card>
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
  return <Card><CardHeader><CardTitle>Perlu perhatian</CardTitle><CardDescription>{s.problem_connection_count + s.failed_webhook_count + s.failed_batch_recipient_count === 0 ? "Tidak ada masalah tercatat pada ringkasan ini." : "Buka masalah untuk memeriksa sumber dan tindak lanjutnya."}</CardDescription></CardHeader><CardContent><ul className="flex flex-col gap-3 text-sm">
    <li className="flex flex-wrap justify-between gap-2"><p>Koneksi perlu perhatian: {s.problem_connection_count}</p><a href="/admin/operasional?connection_status=problem" className="underline">Periksa koneksi bermasalah</a></li>
    <li className="flex flex-wrap justify-between gap-2"><p>Run webhook gagal final: {s.failed_webhook_count}</p><a href="/admin/operasional?webhook_status=failed" className="underline">Selidiki webhook gagal</a></li>
    <li className="flex flex-wrap justify-between gap-2"><p>Penerima batch gagal: {s.failed_batch_recipient_count}</p><a href="/admin/operasional?batch_status=failed" className="underline">Periksa batch pemberian</a></li>
  </ul></CardContent></Card>
}

export function AdminTransactions({ initial }: { initial: string }) {
  return <OperationalList<TransactionResult> endpoint="/api/v1/admin/transactions" initial={initial} label="Hasil transaksi" fields={[
    { name: "q", label: "Email, ID transaksi, ID Pengguna, atau Reference ID" },
    { name: "kind", label: "Jenis transaksi", options: { payment: "Pembayaran pelanggan", credit_purchase: "Pembelian Kredit" } },
    { name: "status", label: "Status transaksi", options: { active: "Aktif", ...statusLabel } },
    { name: "user_id", label: "ID Pengguna" }, { name: "connection_id", label: "ID koneksi" },
  ]}>{(item, _index, query) => <Card key={item.payment.id}><CardHeader><CardTitle>{item.payment.merchant_name}</CardTitle><CardDescription>{item.payment.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran pelanggan"} · {operationTime(item.payment.created_at)}</CardDescription></CardHeader><CardContent className="flex flex-wrap items-center justify-between gap-3"><p className="min-w-0 break-all">{item.email}</p><p>{rupiah(item.payment.total)}</p><Badge variant="outline">{statusLabel[item.payment.status]}</Badge></CardContent><CardFooter><a href={transactionLink(item.payment.id, `/admin/transaksi?${query}`)} className="underline">Selidiki transaksi</a></CardFooter></Card>}</OperationalList>
}

export function WebhookRuns({ initial = "", owner = false }: { initial?: string; owner?: boolean }) {
  return <OperationalList<RunInspection> endpoint={owner ? "/api/v1/dashboard/webhook-failures" : "/api/v1/admin/webhook-runs"} initial={initial} label="Hasil webhook" fields={owner ? [] : [{ name: "status", label: "Status run webhook", options: { failed: "Gagal final", pending: "Menunggu / retry", delivered: "Diterima" } }, { name: "payment_id", label: "ID transaksi webhook" }, { name: "event_id", label: "ID event webhook" }]}>{run => <Card key={run.id} role="article">
    <CardHeader><CardTitle className="break-all">{owner ? `Run ${run.id}` : run.kind === "manual" ? "Replay manual" : "Pengiriman otomatis"}</CardTitle><CardDescription>{operationTime(run.created_at)}</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-3"><Badge variant="outline">{run.status === "failed" ? "Jendela retry berakhir" : run.status === "delivered" ? "Diterima (2xx)" : "Menunggu pengiriman / retry"}</Badge><p>Deadline: {operationTime(run.deadline)} · {run.attempts} upaya</p>
      {run.status === "pending" && <p>Upaya berikutnya: {operationTime(run.next_attempt_at)}. Belum gagal final.</p>}
      <PrunedWebhookNotice count={run.pruned_attempts} />
      {run.attempts === 0 && <p>Belum ada request terkirim.</p>}
      {owner ? <RunHistory run={run} /> : <AdminDisclosure title="Rincian run dan upaya"><RunHistory run={run} /></AdminDisclosure>}
    </CardContent><CardFooter><a href={owner ? `/transaksi/${encodeURIComponent(run.payment_id)}` : transactionLink(run.payment_id)} className="break-all underline">{owner ? `Buka transaksi ${run.payment_id}` : "Buka transaksi"}</a></CardFooter>
  </Card>}</OperationalList>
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
      <div className="flex flex-wrap items-center justify-between gap-3"><Badge variant="outline">{statusLabel[p.status]}</Badge><strong className="font-heading text-2xl">{rupiah(p.total)}</strong></div>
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

export function Operations({ filters, summary }: { filters: Record<string, string>; summary: PlatformSummary }) {
  return <>
    <AdminAttention summary={summary} />
    <p className="text-sm text-muted-foreground">Pilih area untuk memeriksa sumber masalah. Ringkasan berasal dari catatan tersimpan, bukan pemeriksaan langsung provider.</p>
    <AdminDisclosure title="Koneksi provider" defaultOpen={!!(filters.connection_status || filters.connection_q)}>
    <OperationalList<ConnectionDiagnostic> endpoint="/api/v1/admin/operations/connections" initial={new URLSearchParams({ status: filters.connection_status ?? (filters.connection_q ? "" : "problem"), q: filters.connection_q ?? "" }).toString()} label="Hasil koneksi" emptyTitle="Tidak ada koneksi sesuai filter" fields={[{ name: "q", label: "Email, ID Pengguna, atau ID koneksi" }, { name: "status", label: "Kondisi koneksi", options: { problem: "Perlu perhatian", ...connectionStatus } }]}>{c => <Card key={c.id}><CardHeader><CardTitle className="break-all">{c.email || "Koneksi Merchant Atlas"}</CardTitle><CardDescription>ShopeePay · {connectionStatus[c.status]}</CardDescription></CardHeader><CardContent className="flex flex-col gap-3">
      <p>Hasil pengecekan terakhir: {operationTime(c.last_checked_at)}</p>
      {c.incident_open && <p>Insiden kredensial masih terbuka. Periksa pembaruan token dan hasil akses berikutnya.</p>}
      <AdminDisclosure title="Investigasi koneksi"><p className="break-all">ID koneksi: {c.id}</p><p>Upaya terakhir: {operationTime(c.last_attempt_at)}</p><p>Keberhasilan akses terakhir: {operationTime(c.last_success_at)}</p><p>Kegagalan akses terakhir: {operationTime(c.last_failure_at)}</p><p>Error tersanitasi: {c.last_failure || "Tidak ada"}</p>
        <p>{c.diagnostic_state === "expired" ? "Diagnostik telah dibersihkan setelah retensi 7 hari. Kondisi koneksi dan riwayat transaksi tetap tersedia." : c.diagnostic_state === "unavailable" ? "Belum ada detail diagnostik tersimpan; ini bukan bukti bahwa koneksi sehat." : "Detail diagnostik tersanitasi tersedia."}</p>
        <p>Diagnostik: {c.diagnostic_state} · direkam {operationTime(c.diagnostic_recorded_at)} · retensi sampai {operationTime(c.diagnostic_expires_at)}</p>
        {c.diagnostic && <><p>{c.diagnostic.source === "shopeepay_http" ? "Diagnostik adapter HTTP ShopeePay; bukan verifikasi live oleh agen." : c.diagnostic.source === "synthetic" ? "Diagnostik sintetik — bukan provider live." : "Sumber diagnostik tidak tersedia."}</p><pre className="whitespace-pre-wrap break-all text-sm">{JSON.stringify(c.diagnostic, null, 2)}</pre></>}
        <p>Membaca halaman tidak menguji token. Berhasil digunakan bukan verifikasi kepemilikan QRIS.</p>
      </AdminDisclosure>
    </CardContent><CardFooter className="flex flex-wrap gap-4">{c.user_id ? <a href={userLink(c.user_id)} className="underline">Periksa pengguna</a> : <a href="/admin/merchant-atlas" className="underline">Merchant Atlas</a>}<a href={`/admin/transaksi?connection_id=${encodeURIComponent(c.id)}`} className="underline">Transaksi pada koneksi</a></CardFooter></Card>}</OperationalList>
    </AdminDisclosure>
    <AdminDisclosure title="Run webhook" defaultOpen={!!filters.webhook_status}><p>Gagal final berarti jendela retry berakhir. Kegagalan sementara masih dapat dicoba kembali.</p><WebhookRuns initial={new URLSearchParams({ status: filters.webhook_status ?? "failed" }).toString()} /></AdminDisclosure>
    <AdminDisclosure title="Pekerjaan persisten"><p>Status berasal dari antrean tersimpan, bukan heartbeat proses. Running hanya berarti lease belum kedaluwarsa.</p>
    <OperationalList<Job> endpoint="/api/v1/admin/operations/jobs" label="Hasil pekerjaan" fields={[{ name: "kind", label: "Jenis pekerjaan", options: { connection: "Provider", deadline: "Deadline pembayaran", webhook: "Pengiriman webhook", batch: "Batch Kredit", webhook_summary: "Ringkasan webhook", retention: "Retensi" } }, { name: "status", label: "Status pekerjaan", options: { due: "Due", running: "Running", retry: "Retry", scheduled: "Terjadwal", paused: "Kredensial ditolak", idle: "Tanpa transaksi aktif" } }]}>{j => <Card key={`${j.kind}/${j.id}`}><CardHeader><CardTitle>{j.kind} · {j.status}</CardTitle><CardDescription className="break-all">{j.id}</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Due: {operationTime(j.due_at)} · {j.attempts} {j.kind === "retention" ? "batch berhasil" : "upaya"} · lease sampai {operationTime(j.lease_until)}</p>{j.kind === "retention" && <p>Cleanup terakhir: {operationTime(j.last_completed_at)} · {j.last_cleaned} data · total dibersihkan: {j.total_cleaned}</p>}</CardContent>{j.kind !== "retention" && <CardFooter>{j.payment_id ? <a href={transactionLink(j.payment_id)} className="underline">Sumber transaksi</a> : j.batch_id ? <a href={`/admin/kredit-massal?batch_id=${encodeURIComponent(j.batch_id)}`} className="underline">Hasil batch</a> : <a href={`/admin/transaksi?connection_id=${j.id}`} className="underline">Transaksi koneksi</a>}</CardFooter>}</Card>}</OperationalList>
    </AdminDisclosure>
    <AdminDisclosure title="Batch pemberian Kredit" defaultOpen={!!filters.batch_status}><p>Daftar mencakup semua batch. Buka batch dengan penerima gagal untuk memeriksa hasil dan melanjutkan pemberian.</p>
    <OperationalList<Batch> endpoint="/api/v1/admin/credit-batches" label="Hasil batch">{b => <Card key={b.id}><CardHeader><CardTitle>{b.reason}</CardTitle><CardDescription>{b.status} · {operationTime(b.created_at)}</CardDescription></CardHeader><CardContent><p>Total {b.total} · berhasil {b.succeeded} · gagal {b.failed} · sisa {b.remaining}</p></CardContent><CardFooter><a href={`/admin/kredit-massal?batch_id=${encodeURIComponent(b.id)}`} className="underline">Periksa batch</a></CardFooter></Card>}</OperationalList>
    </AdminDisclosure>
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
  return <OperationalList<Audit> endpoint="/api/v1/admin/audit" label="Daftar audit" fields={[{ name: "action", label: "Tindakan (kode tepat)" }, { name: "target", label: "Sasaran (ID tepat)" }]}>{e => <Card key={e.id}><CardHeader><CardTitle className="break-all">{e.action}</CardTitle><CardDescription>{operationTime(e.occurred_at)}</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p className="break-all">Actor: {e.actor} · Sasaran: {e.target} · Hasil: {e.result}</p><p className="whitespace-pre-wrap break-words">{e.reason || "Tidak ada alasan tambahan."}</p></CardContent><CardFooter><a href={auditLink(e)} className="underline">Buka sumber tindakan</a></CardFooter></Card>}</OperationalList>
}
