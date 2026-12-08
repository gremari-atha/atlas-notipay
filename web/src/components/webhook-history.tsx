import { useEffect, useRef, useState } from "react"
import { Link } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { formatDateTime } from "@/lib/date-format"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { ContextPanel } from "@/components/context-panel"

type Attempt = { number: number; started_at: string; finished_at: string | null; destination: string; configuration_version: number; http_status: number | null; outcome: string }
export type WebhookRun = { id: string; kind: "automatic" | "manual"; active: boolean; created_at: string; deadline: string; next_attempt_at: string; attempts: number; pruned_attempts: number; status: "pending" | "delivered" | "failed"; history: Attempt[] }
type Run = WebhookRun
type Event = { id: string; occurred_at: string; status_version: number; body: string; webhook_configured: boolean; runs: Run[] }
const runLabel = { pending: "Menunggu pengiriman / retry", delivered: "Diterima (2xx)", failed: "Jendela retry berakhir" }
const time = (value: string) => formatDateTime(value, true)

export function PrunedWebhookNotice({ count }: { count: number }) {
  if (!count) return null
  return <Alert><AlertTitle>Log upaya dibersihkan</AlertTitle><AlertDescription><p>{count} log upaya telah dibersihkan setelah retensi 30 hari.</p><p>Hasil run dan jumlah seluruh upaya tetap tersimpan. Event ID dan body asli tetap tersedia untuk kirim ulang.</p></AlertDescription></Alert>
}

export function WebhookHistory({ paymentID, statusVersion }: { paymentID: string; statusVersion: number }) {
  const [events, setEvents] = useState<Event[] | null>(null)
  const [error, setError] = useState("")
  const [reload, setReload] = useState(0)
  useEffect(() => {
    let active = true
    let controller: AbortController | null = null
    async function refresh() {
      if (controller || document.visibilityState !== "visible") return
      controller = new AbortController()
      try {
        const response = await fetch(`/api/v1/dashboard/transactions/${encodeURIComponent(paymentID)}/events`, { cache: "no-store", credentials: "same-origin", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(8000)]) })
        const result = await response.json()
        if (!response.ok) throw new Error(result.error?.message ?? "Riwayat webhook belum tersedia.")
        if (active) { setEvents(result.data); setError("") }
      } catch (error) {
        if (active && !controller.signal.aborted) setError(error instanceof Error ? error.message : "Riwayat webhook belum tersedia.")
      } finally { controller = null }
    }
    void refresh()
    const timer = setInterval(() => void refresh(), 10000)
    const visibility = () => { if (document.visibilityState === "visible") void refresh() }
    document.addEventListener("visibilitychange", visibility)
    return () => { active = false; controller?.abort(); clearInterval(timer); document.removeEventListener("visibilitychange", visibility) }
  }, [paymentID, statusVersion, reload])
  return <Card>
    <CardHeader><CardTitle><h2>Riwayat webhook</h2></CardTitle><CardDescription>Event asli tidak berubah saat retry atau kirim ulang. Pengiriman dapat berulang dan tiba tidak berurutan; penerima harus melakukan deduplikasi event ID dan memeriksa status version. Kirim ulang tidak mengubah pembayaran atau Kredit.</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-5">
      {error && <Alert variant="destructive"><AlertTitle>Riwayat belum dapat dimuat</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
      {!events && !error && <p role="status">Memuat riwayat webhook…</p>}
      {!error && events?.length === 0 && <Empty><EmptyHeader><EmptyTitle>Belum ada event tersimpan.</EmptyTitle></EmptyHeader></Empty>}
      {/* Hide stale history on errors, but keep replay children mounted so an
          unresolved POST key survives failed polling and can be confirmed. */}
      <div hidden={!!error}><div className="flex min-w-0 flex-col gap-5">
      {events?.map(event => <section key={event.id} aria-label={`Event versi ${event.status_version}`} className="flex min-w-0 flex-col gap-3">
        <h3>{JSON.parse(event.body).type}</h3>
        <p className="break-all">Event ID: {event.id} · status version {event.status_version} · contract version {JSON.parse(event.body).contract_version}</p>
        <p>Waktu kejadian: <time dateTime={event.occurred_at}>{time(event.occurred_at)}</time></p>
        <ContextPanel title="Body event asli"><pre aria-label="Body event immutable" className="whitespace-pre-wrap break-all text-sm">{event.body}</pre></ContextPanel>
        <ReplayEvent key={`${paymentID}/${event.id}`} paymentID={paymentID} event={event} onSaved={() => setReload(value => value + 1)} />
        {event.runs.length === 0 && <p>Tidak ada run otomatis: URL belum tersedia saat event dibuat.</p>}
        {event.runs.map(run => <Card key={run.id} size="sm">
          <CardHeader><CardTitle className="break-all">Run: {run.id}</CardTitle><CardDescription>{run.kind === "manual" ? "Run manual" : "Run otomatis"}</CardDescription><CardDescription>Dibuat: {time(run.created_at)} · deadline: {time(run.deadline)}</CardDescription></CardHeader>
          <CardContent className="flex min-w-0 flex-col gap-3"><Badge variant="outline">{run.status === "pending" && !run.active ? runLabel.failed : runLabel[run.status]}</Badge>
          <p>Jumlah upaya: {run.attempts}{run.active ? ` · pengecekan berikutnya: ${time(run.next_attempt_at)}` : ""}</p>
          <PrunedWebhookNotice count={run.pruned_attempts} />
          {run.attempts === 0 && <p>Belum ada request. URL kosong menunggu konfigurasi dalam sisa jendela yang sama.</p>}
          <ol className="flex min-w-0 flex-col gap-3" aria-label="Upaya pengiriman">{run.history.map(attempt => <li key={attempt.number} className="flex min-w-0 flex-col gap-1">
            <p>Upaya {attempt.number} · {time(attempt.started_at)}{attempt.finished_at && ` → ${time(attempt.finished_at)}`}</p>
            <p className="break-all">{attempt.destination}</p><p>Versi konfigurasi: {attempt.configuration_version}</p>
            <p>{attempt.http_status ? `HTTP ${attempt.http_status}` : "Tanpa status HTTP"} · {attempt.outcome}</p>
          </li>)}</ol></CardContent>
        </Card>)}
      </section>)}
      </div></div>
      <Button variant="outline" className="self-start" onClick={() => setReload(value => value + 1)}>Muat ulang riwayat webhook</Button>
    </CardContent>
  </Card>
}

function ReplayEvent({ paymentID, event, onSaved }: { paymentID: string; event: Event; onSaved: () => void }) {
  const intent = useRef<string | null>(null)
  const submitting = useRef(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const [message, setMessage] = useState("")
  const [lastRun, setLastRun] = useState("")
  const active = event.runs.some(run => run.active) || (!!lastRun && !event.runs.some(run => run.id === lastRun))
  async function replay() {
    if (submitting.current) return
    submitting.current = true
    setPending(true); setError(""); setMessage("")
    try {
      intent.current ??= crypto.randomUUID()
      const response = await fetch(`/api/v1/dashboard/transactions/${encodeURIComponent(paymentID)}/events/${encodeURIComponent(event.id)}/replay`, {
        method: "POST", credentials: "same-origin", headers: { "Idempotency-Key": intent.current }, signal: AbortSignal.timeout(10000),
      })
      const result = await response.json()
      if (!response.ok) throw new Error(result.error?.message ?? "Kirim ulang belum tersedia.")
      setLastRun(result.data.run_id)
      setMessage(response.status === 201 ? "Run manual dibuat dengan jendela satu jam. Pantau hasil di riwayat." : "Permintaan sudah tercatat; run yang sama dipakai tanpa tambahan deadline.")
      intent.current = null
      onSaved()
    } catch (error) {
      // Preserve the key after any uncertain response, even if the worker has
      // finished before the user retries. A fresh key could duplicate a run.
      setError(`Hasil kirim ulang belum dipastikan. Coba periksa kembali pengiriman yang sama. ${error instanceof Error ? error.message : "Koneksi terputus."}`)
    } finally { submitting.current = false; setPending(false) }
  }
  return <div className="flex flex-col gap-3">
    <Link to="/merchant" className="self-start underline">Perbaiki konfigurasi webhook</Link>
    {!event.webhook_configured && <Alert><AlertTitle>Konfigurasi webhook belum lengkap</AlertTitle><AlertDescription>Isi URL dan siapkan secret di Kelola Merchant. Kirim ulang boleh diantrekan sekarang, tetapi tetap berakhir satu jam sejak dibuat meski konfigurasi belum diperbaiki.</AlertDescription></Alert>}
    <p>Upaya berikutnya memakai URL/secret terbaru. Perubahan konfigurasi tidak mengirim otomatis event lama atau memperpanjang deadline. Request yang sudah terkirim tidak dapat ditarik kembali.</p>
    {active && <p role="status">Run aktif sudah tersedia; tidak membuat run identik tambahan.</p>}
    {message && <p role="status">{message}</p>}
    {error && <Alert variant="destructive"><AlertTitle>Kirim ulang belum dipastikan</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button variant="outline" className="self-start" disabled={pending || (active && !error)} aria-label={error ? `Pastikan hasil kirim ulang versi ${event.status_version}` : `Kirim ulang event versi ${event.status_version}`} onClick={() => void replay()}>{pending ? "Mencatat kirim ulang…" : error ? "Pastikan hasil kirim ulang" : "Kirim ulang event"}</Button>
  </div>
}
