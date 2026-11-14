import { useEffect, useState } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyHeader, EmptyTitle } from "@/components/ui/empty"

type Attempt = { number: number; started_at: string; finished_at: string | null; destination: string; configuration_version: number; http_status: number | null; outcome: string }
type Run = { id: string; created_at: string; deadline: string; next_attempt_at: string; attempts: number; status: "pending" | "delivered" | "failed"; history: Attempt[] }
type Event = { id: string; occurred_at: string; status_version: number; body: string; runs: Run[] }
const runLabel = { pending: "Menunggu pengiriman / retry", delivered: "Diterima (2xx)", failed: "Jendela retry berakhir" }
const time = (value: string) => `${new Date(value).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB`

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
        if (active && !controller.signal.aborted) { setEvents(null); setError(error instanceof Error ? error.message : "Riwayat webhook belum tersedia.") }
      } finally { controller = null }
    }
    void refresh()
    const timer = setInterval(() => void refresh(), 10000)
    const visibility = () => { if (document.visibilityState === "visible") void refresh() }
    document.addEventListener("visibilitychange", visibility)
    return () => { active = false; controller?.abort(); clearInterval(timer); document.removeEventListener("visibilitychange", visibility) }
  }, [paymentID, statusVersion, reload])
  return <Card>
    <CardHeader><CardTitle><h2>Riwayat webhook</h2></CardTitle><CardDescription>Event asli tidak berubah saat retry. Pengiriman dapat berulang dan tiba tidak berurutan; penerima harus melakukan deduplikasi event ID dan memeriksa status version.</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-5">
      {error && <Alert variant="destructive"><AlertTitle>Riwayat belum dapat dimuat</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
      {!events && !error && <p role="status">Memuat riwayat webhook…</p>}
      {events?.length === 0 && <Empty><EmptyHeader><EmptyTitle>Belum ada event tersimpan.</EmptyTitle></EmptyHeader></Empty>}
      {events?.map(event => <section key={event.id} aria-label={`Event versi ${event.status_version}`} className="flex min-w-0 flex-col gap-3">
        <h3>{JSON.parse(event.body).type}</h3>
        <p className="break-all">Event ID: {event.id} · status version {event.status_version} · contract version {JSON.parse(event.body).contract_version}</p>
        <p>Waktu kejadian: <time dateTime={event.occurred_at}>{time(event.occurred_at)}</time></p>
        <details><summary className="cursor-pointer underline">Body event asli</summary><pre aria-label="Body event immutable" className="mt-3 whitespace-pre-wrap break-all text-sm">{event.body}</pre></details>
        {event.runs.length === 0 && <p>Tidak ada run otomatis: URL belum tersedia saat event dibuat.</p>}
        {event.runs.map(run => <Card key={run.id} size="sm">
          <CardHeader><CardTitle className="break-all">Run: {run.id}</CardTitle><CardDescription>Dibuat: {time(run.created_at)} · deadline: {time(run.deadline)}</CardDescription></CardHeader>
          <CardContent className="flex min-w-0 flex-col gap-3"><Badge variant="outline">{runLabel[run.status]}</Badge>
          <p>Jumlah upaya: {run.attempts}{run.status === "pending" ? ` · pengecekan berikutnya: ${time(run.next_attempt_at)}` : ""}</p>
          {run.attempts === 0 && <p>Belum ada request. URL kosong menunggu konfigurasi dalam sisa jendela yang sama.</p>}
          <ol className="flex min-w-0 flex-col gap-3" aria-label="Upaya pengiriman">{run.history.map(attempt => <li key={attempt.number} className="flex min-w-0 flex-col gap-1">
            <p>Upaya {attempt.number} · {time(attempt.started_at)}{attempt.finished_at && ` → ${time(attempt.finished_at)}`}</p>
            <p className="break-all">{attempt.destination}</p><p>Versi konfigurasi: {attempt.configuration_version}</p>
            <p>{attempt.http_status ? `HTTP ${attempt.http_status}` : "Tanpa status HTTP"} · {attempt.outcome}</p>
          </li>)}</ol></CardContent>
        </Card>)}
      </section>)}
      <Button variant="outline" className="self-start" onClick={() => setReload(value => value + 1)}>Muat ulang riwayat webhook</Button>
    </CardContent>
  </Card>
}
