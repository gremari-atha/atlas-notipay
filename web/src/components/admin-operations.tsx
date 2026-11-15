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

export function AdminNavigation() {
  return <nav aria-label="Fitur Admin" className="flex flex-wrap gap-4">
    {[["/admin", "Ringkasan"], ["/admin/transaksi", "Transaksi"], ["/admin/operasional", "Operasional"], ["/admin/audit", "Audit terpadu"], ["/admin/pengguna", "Pengguna dan pembatasan akun"], ["/admin/merchant-atlas", "Konfigurasi Merchant Atlas"], ["/admin/kredit", "Pemberian Kredit"], ["/admin/kredit-massal", "Pemberian Kredit massal"], ["/admin/penyesuaian-kredit", "Penyesuaian Kredit"], ["/admin/pengaturan", "Pengaturan global"]].map(([href, text]) => <a key={href} href={href} className="underline">{text}</a>)}
  </nav>
}

export function PlatformOverview({ summary: s }: { summary: PlatformSummary }) {
  return <section aria-labelledby="platform-summary" className="flex flex-col gap-4">
    <h2 id="platform-summary" className="font-heading text-xl font-semibold">Ringkasan platform</h2>
    <p>Seluruh waktu, dari data persisten. Nominal sukses dipisahkan dari aktivitas yang masih menunggu atau kedaluwarsa. Kredit bukan saldo uang yang dapat dicairkan.</p>
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <Card><CardHeader><CardTitle>Pengguna</CardTitle><CardDescription>{s.user_count.toLocaleString("id-ID")} akun</CardDescription></CardHeader><CardContent>Saldo Kredit keseluruhan: {exactNumber(s.credit_balance_exact)} Kredit.</CardContent><CardFooter><a href="/admin/pengguna" className="underline">Periksa pengguna dan riwayat</a></CardFooter></Card>
      <Card><CardHeader><CardTitle>Pembayaran pelanggan</CardTitle><CardDescription>{s.payment_count} transaksi · {s.active_payment_count} aktif · {s.successful_payment_count} sukses</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Nominal pokok sukses: Rp{exactNumber(s.payment_principal_exact)}</p><p>Total sukses termasuk Kode unik: Rp{exactNumber(s.payment_total_exact)}</p></CardContent><CardFooter><a href="/admin/transaksi?kind=payment" className="underline">Telusuri pembayaran pelanggan</a></CardFooter></Card>
      <Card><CardHeader><CardTitle>Pembelian Kredit</CardTitle><CardDescription>{s.purchase_count} permintaan pembelian; bukan pemberian Admin.</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Nominal pokok sukses: Rp{exactNumber(s.purchase_principal_exact)}</p><p>Total sukses: Rp{exactNumber(s.purchase_total_exact)}</p><p>Kode unik tidak dikreditkan.</p></CardContent><CardFooter><a href="/admin/transaksi?kind=credit_purchase" className="underline">Telusuri pembelian Kredit</a></CardFooter></Card>
      <Card><CardHeader><CardTitle>Aktivitas Kredit</CardTitle><CardDescription>Posting ledger, bukan estimasi biaya transaksi pending.</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Biaya layanan: {exactNumber(s.service_fees_exact)} Kredit</p><p>Pemberian Admin: {exactNumber(s.grants_exact)} Kredit</p><p>Bonus pendaftaran: {exactNumber(s.registration_bonus_exact)} Kredit</p><p>Penyesuaian bersih: {exactNumber(s.adjustments_exact)} Kredit</p></CardContent><CardFooter><a href="/admin/penyesuaian-kredit" className="underline">Periksa penyesuaian</a></CardFooter></Card>
      <Card><CardHeader><CardTitle>Masalah operasional</CardTitle><CardDescription>Kegagalan sementara bukan gagal final webhook.</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Koneksi perlu perhatian: {s.problem_connection_count}</p><p>Run webhook gagal final: {s.failed_webhook_count}</p><p>Penerima batch gagal: {s.failed_batch_recipient_count}</p></CardContent><CardFooter className="flex flex-wrap gap-4"><a href="/admin/operasional?webhook_status=failed" className="underline">Selidiki webhook gagal</a><a href="/admin/operasional?connection_status=problem" className="underline">Periksa koneksi bermasalah</a></CardFooter></Card>
    </div>
  </section>
}

export function AdminTransactions({ initial }: { initial: string }) {
  return <OperationalList<TransactionResult> endpoint="/api/v1/admin/transactions" initial={initial} label="Hasil transaksi" fields={[
    { name: "q", label: "Email, ID transaksi, ID Pengguna, atau Reference ID" },
    { name: "kind", label: "Jenis transaksi", options: { payment: "Pembayaran pelanggan", credit_purchase: "Pembelian Kredit" } },
    { name: "status", label: "Status transaksi", options: { active: "Aktif", ...statusLabel } },
    { name: "user_id", label: "ID Pengguna" }, { name: "connection_id", label: "ID koneksi" },
  ]}>{item => <Card key={item.payment.id}><CardHeader><CardTitle>{item.payment.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran pelanggan"} · {item.payment.merchant_name}</CardTitle><CardDescription>{statusLabel[item.payment.status]} · {operationTime(item.payment.created_at)}</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p className="break-all">{item.email} · {item.payment.reference_id || "Tanpa Reference ID"}</p><p>Nominal pokok {rupiah(item.payment.amount)} · Kode unik {item.payment.unique_code} · Total {rupiah(item.payment.total)}</p></CardContent><CardFooter><a href={transactionLink(item.payment.id)} className="break-all underline">Selidiki transaksi {item.payment.id}</a></CardFooter></Card>}</OperationalList>
}

export function WebhookRuns({ initial = "", owner = false }: { initial?: string; owner?: boolean }) {
  return <OperationalList<RunInspection> endpoint={owner ? "/api/v1/dashboard/webhook-failures" : "/api/v1/admin/webhook-runs"} initial={initial} label="Hasil webhook" fields={owner ? [] : [{ name: "status", label: "Status run webhook", options: { failed: "Gagal final", pending: "Menunggu / retry", delivered: "Diterima" } }, { name: "payment_id", label: "ID transaksi webhook" }, { name: "event_id", label: "ID event webhook" }]}>{run => <Card key={run.id} role="article">
    <CardHeader><CardTitle className="break-all">Run {run.id}</CardTitle><CardDescription>{run.kind === "manual" ? "Replay manual" : "Run otomatis"} · {operationTime(run.created_at)}</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-3"><Badge variant="outline">{run.status === "failed" ? "Jendela retry berakhir" : run.status === "delivered" ? "Diterima (2xx)" : "Menunggu pengiriman / retry"}</Badge><p className="break-all">Event: {run.event_id}</p><p>Deadline: {operationTime(run.deadline)} · {run.attempts} upaya</p>
      {run.status === "pending" && <p>Upaya berikutnya: {operationTime(run.next_attempt_at)}. Belum gagal final.</p>}
      <PrunedWebhookNotice count={run.pruned_attempts} />
      {run.attempts === 0 && <p>Belum ada request terkirim.</p>}
      <ol aria-label="Upaya pengiriman" className="flex min-w-0 flex-col gap-3">{run.history.map(a => <li key={a.number}><p>Upaya {a.number} · {operationTime(a.started_at)} · HTTP {a.http_status ?? "—"} · {a.outcome}</p><p className="break-all">{a.destination}</p><p>Versi konfigurasi {a.configuration_version}</p></li>)}</ol>
    </CardContent><CardFooter><a href={owner ? `/transaksi/${encodeURIComponent(run.payment_id)}` : transactionLink(run.payment_id)} className="break-all underline">Buka transaksi {run.payment_id}</a></CardFooter>
  </Card>}</OperationalList>
}

export function AdminInspection({ id }: { id: string }) {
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
    <Card><CardHeader><CardTitle><h2>Snapshot transaksi</h2></CardTitle><CardDescription>Pemeriksaan hanya membaca; tidak mengubah status final atau memanggil provider.</CardDescription></CardHeader><CardContent className="flex min-w-0 flex-col gap-3">
      <p className="break-all">{p.id} · {detail.email}</p><p>{p.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran pelanggan"} · {statusLabel[p.status]} · versi {p.status_version}</p><p>{p.merchant_name} · {p.merchant_code}</p>
      <p>Nominal pokok {rupiah(p.amount)} + Kode unik {p.unique_code} = Total {rupiah(p.total)}</p><p>Tarif tersimpan {p.rate_percent}% · Biaya {p.fee} Kredit</p>
      <p>Dibuat {operationTime(p.created_at)} · Batas pembayaran {operationTime(p.expires_at)} · Akhir pengecekan {operationTime(p.checking_ends_at)}</p>
      <p className="break-all">Reference ID: {p.reference_id || "Tidak diisi"} · Koneksi {detail.connection_id} · Merchant {detail.merchant_id}</p>
      <details><summary className="cursor-pointer underline">Snapshot lengkap</summary><pre className="whitespace-pre-wrap break-all text-sm">{JSON.stringify(p, null, 2)}</pre></details>
    </CardContent><CardFooter className="flex flex-wrap gap-4"><a href={userLink(detail.user_id)} className="underline">Periksa pengguna</a><a href={`/admin/operasional?connection_q=${detail.connection_id}`} className="underline">Diagnostik koneksi</a>{p.kind === "credit_purchase" && <a href="/admin/merchant-atlas" className="underline">Merchant Atlas</a>}</CardFooter></Card>
    <Card><CardHeader><CardTitle>Bukti provider</CardTitle><CardDescription>{p.provider_evidence?.provenance.kind === "synthetic" ? "Bukti uji sintetik — bukan hasil provider live." : p.provider_evidence ? "Bukti pencocokan tersimpan, bukan identitas invoice resmi." : "Belum ada bukti pencocokan otomatis."}</CardDescription></CardHeader><CardContent><pre className="whitespace-pre-wrap break-all text-sm">{p.provider_evidence ? JSON.stringify(p.provider_evidence, null, 2) : "Tidak ada bukti otomatis; penyesuaian manual tetap terpisah."}</pre></CardContent></Card>
    <Card><CardHeader><CardTitle>Posting Kredit dan penyesuaian</CardTitle><CardDescription>Sumber ledger tertaut pada transaksi ini saja.</CardDescription></CardHeader><CardContent className="flex flex-col gap-3">
      {detail.adjustment && <><p className="break-all">Pemeriksaan manual terpisah · ID provider {detail.adjustment.provider_id} · Referensi {detail.adjustment.source_reference}</p><p>{detail.adjustment.reason}</p></>}
      {detail.postings.length === 0 && <p>Belum ada posting Kredit terkait.</p>}
      {detail.postings.map(entry => <div key={entry.id} className="flex flex-col gap-2"><p className="break-all">{entry.kind} · {entry.id}</p><p>{entry.delta} Kredit · saldo sesudah {exactNumber(entry.balance_after_exact)}</p>{entry.adjustment_id && <a href={`/admin/penyesuaian-kredit?adjustment_id=${entry.adjustment_id}`} className="underline">Periksa penyesuaian {entry.adjustment_id}</a>}</div>)}
    </CardContent></Card>
    <h2 className="font-heading text-xl font-semibold">Event dan run webhook</h2>
    {detail.events.map(event => <Card key={event.id}><CardHeader><CardTitle className="break-all">Event {event.id}</CardTitle><CardDescription>Versi status {event.status_version} · {operationTime(event.occurred_at)}</CardDescription></CardHeader><CardContent><details><summary className="cursor-pointer underline">Body event asli</summary><pre className="whitespace-pre-wrap break-all text-sm">{event.body}</pre></details></CardContent></Card>)}
    <WebhookRuns initial={new URLSearchParams({ payment_id: id }).toString()} />
  </>
}

export function Operations({ filters }: { filters: Record<string, string> }) {
  return <>
    <h2 className="font-heading text-xl font-semibold">Kondisi koneksi</h2><p>Hasil worker tersimpan; membaca halaman tidak menguji token atau memanggil provider. Status sehat bukan verifikasi kepemilikan QRIS.</p>
    <OperationalList<ConnectionDiagnostic> endpoint="/api/v1/admin/operations/connections" initial={new URLSearchParams({ status: filters.connection_status ?? "", q: filters.connection_q ?? "" }).toString()} label="Hasil koneksi" fields={[{ name: "q", label: "Email, ID Pengguna, atau ID koneksi" }, { name: "status", label: "Kondisi koneksi", options: { problem: "Perlu perhatian", healthy: "Berhasil digunakan", temporary_failure: "Gangguan sementara", credentials_rejected: "Kredensial ditolak", untested: "Belum diuji" } }]}>{c => <Card key={c.id}><CardHeader><CardTitle className="break-all">{c.id}</CardTitle><CardDescription>{c.email || "Koneksi Merchant Atlas"} · {c.status} · {c.provider}</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Upaya terakhir: {operationTime(c.last_attempt_at)}</p><p>Hasil pengecekan terakhir: {operationTime(c.last_checked_at)}</p><p>Keberhasilan akses terakhir: {operationTime(c.last_success_at)}</p><p>Error tersanitasi: {c.last_failure || "Tidak ada"} · {c.incident_open ? "Insiden kredensial terbuka" : "Tanpa insiden terbuka"}</p>
      <p>Kegagalan akses terakhir: {operationTime(c.last_failure_at)}</p><p>{c.diagnostic?.source === "shopeepay_http" ? "Diagnostik adapter HTTP ShopeePay (bukan verifikasi live oleh agen)." : c.diagnostic?.source === "synthetic" ? "Diagnostik sintetik — bukan provider live." : "Sumber diagnostik tidak tersedia; tidak diklaim sebagai hasil provider live."}</p><p>Diagnostik: {c.diagnostic_state} · direkam {operationTime(c.diagnostic_recorded_at)} · retensi sampai {operationTime(c.diagnostic_expires_at)}</p>
      {c.diagnostic && <pre className="whitespace-pre-wrap break-all text-sm">{JSON.stringify(c.diagnostic, null, 2)}</pre>}
    </CardContent><CardFooter className="flex flex-wrap gap-4">{c.user_id ? <a href={userLink(c.user_id)} className="underline">Periksa pengguna</a> : <a href="/admin/merchant-atlas" className="underline">Merchant Atlas</a>}<a href={`/admin/transaksi?connection_id=${c.id}`} className="underline">Transaksi pada koneksi</a></CardFooter></Card>}</OperationalList>
    <h2 className="font-heading text-xl font-semibold">Pekerjaan persisten</h2><p>Lease yang masih berlaku ditampilkan running. Pekerjaan singkat yang terkunci dalam transaksi tidak memiliki lease terpisah; statusnya adalah antrean tersimpan, bukan tebakan heartbeat proses.</p>
    <OperationalList<Job> endpoint="/api/v1/admin/operations/jobs" label="Hasil pekerjaan" fields={[{ name: "kind", label: "Jenis pekerjaan", options: { connection: "Provider", deadline: "Deadline pembayaran", webhook: "Pengiriman webhook", batch: "Batch Kredit", webhook_summary: "Ringkasan webhook", retention: "Retensi" } }, { name: "status", label: "Status pekerjaan", options: { due: "Due", running: "Running", retry: "Retry", scheduled: "Terjadwal", paused: "Kredensial ditolak", idle: "Tanpa transaksi aktif" } }]}>{j => <Card key={`${j.kind}/${j.id}`}><CardHeader><CardTitle>{j.kind} · {j.status}</CardTitle><CardDescription className="break-all">{j.id}</CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>Due: {operationTime(j.due_at)} · {j.attempts} {j.kind === "retention" ? "batch berhasil" : "upaya"} · lease sampai {operationTime(j.lease_until)}</p>{j.kind === "retention" && <p>Cleanup terakhir: {operationTime(j.last_completed_at)} · {j.last_cleaned} data · total dibersihkan: {j.total_cleaned}</p>}</CardContent>{j.kind !== "retention" && <CardFooter>{j.payment_id ? <a href={transactionLink(j.payment_id)} className="underline">Sumber transaksi</a> : j.batch_id ? <a href={`/admin/kredit-massal?batch_id=${encodeURIComponent(j.batch_id)}`} className="underline">Hasil batch</a> : <a href={`/admin/transaksi?connection_id=${j.id}`} className="underline">Transaksi koneksi</a>}</CardFooter>}</Card>}</OperationalList>
    <h2 className="font-heading text-xl font-semibold">Run webhook</h2><WebhookRuns initial={new URLSearchParams({ status: filters.webhook_status ?? "" }).toString()} />
    <h2 className="font-heading text-xl font-semibold">Hasil batch pemberian Kredit</h2>
    <OperationalList<Batch> endpoint="/api/v1/admin/credit-batches" label="Hasil batch">{b => <Card key={b.id}><CardHeader><CardTitle>{b.status}</CardTitle><CardDescription>{operationTime(b.created_at)}</CardDescription></CardHeader><CardContent><p>Total {b.total} · berhasil {b.succeeded} · gagal {b.failed} · sisa {b.remaining}</p></CardContent><CardFooter><a href={`/admin/kredit-massal?batch_id=${encodeURIComponent(b.id)}`} className="break-all underline">Periksa batch {b.id}</a></CardFooter></Card>}</OperationalList>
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
