import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react"
import { Link, useLocation } from "@tanstack/react-router"
import { Bell } from "lucide-react"
import { ContextPanel } from "@/components/context-panel"
import { formatDateTime } from "@/lib/date-format"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { notificationRequest, type NotificationPage } from "@/lib/notification"
import { isUserPath } from "@/lib/navigation"

const NotificationContext = createContext<{ active: boolean; count: number | null; setCount: (count: number | null) => void }>({ active: false, count: null, setCount: () => {} })

// Both transports only read Atlas state. Each refresh supersedes the previous
// request; a hidden tab or an obsolete filter cannot publish an old response.
function useVisibleRefresh(refresh: (signal: AbortSignal) => Promise<void>, enabled: boolean) {
  useEffect(() => {
    if (!enabled) return
    let controller: AbortController | undefined
    const run = () => {
      controller?.abort()
      if (document.visibilityState !== "visible") return
      controller = new AbortController()
      void refresh(controller.signal)
    }
    run()
    const timer = window.setInterval(run, 30000)
    document.addEventListener("visibilitychange", run)
    return () => { controller?.abort(); clearInterval(timer); document.removeEventListener("visibilitychange", run) }
  }, [refresh, enabled])
}

export function NotificationProvider({ children, enabled = true }: { children: ReactNode; enabled?: boolean }) {
  const pathname = useLocation({ select: location => location.pathname })
  const active = enabled && isUserPath(pathname)
  const [count, setCount] = useState<number | null>(null)
  useEffect(() => { if (!active) setCount(null) }, [active])
  const refresh = useCallback(async (signal: AbortSignal) => {
    try {
      const result = await notificationRequest<{ unread_count: number }>("/unread-count", signal)
      if (!signal.aborted) setCount(result.unread_count)
    } catch { if (!signal.aborted) setCount(null) }
  }, [])
  // The inbox supplies count and list from the same database snapshot. There is
  // no competing count poll that could overwrite a newly marked read state.
  useVisibleRefresh(refresh, active && pathname !== "/notifikasi")
  return <NotificationContext.Provider value={{ active, count, setCount }}>{children}</NotificationContext.Provider>
}

export function NotificationBell() {
  const { active, count } = useContext(NotificationContext)
  if (!active) return null
  return <Link to="/notifikasi" className={buttonVariants({ variant: "outline" })} aria-label={count === null ? "Notifikasi: jumlah belum tersedia" : `Notifikasi: ${count} belum dibaca`}>
    <Bell data-icon="inline-start" aria-hidden="true" /><span className="hidden sm:inline">Notifikasi</span>{" "}<Badge variant="secondary">{count ?? "…"}</Badge>
  </Link>
}

const kindLabel: Record<string, string> = { credential_rejected: "Koneksi provider", connection_recovered: "Pemulihan koneksi", negative_balance: "Saldo Kredit", credit_purchase: "Pembelian Kredit", admin_grant: "Pemberian Admin" }

export function NotificationInbox() {
  const { setCount } = useContext(NotificationContext)
  const [page, setPage] = useState<NotificationPage | null>(null)
  const [unread, setUnread] = useState(false)
  const [cursors, setCursors] = useState<string[]>([""])
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(true)
  const [pending, setPending] = useState(false)
  const [revision, setRevision] = useState(0)
  const cursor = cursors[cursors.length - 1]
  const refresh = useCallback(async (signal: AbortSignal) => {
    setLoading(true)
    try {
      const query = new URLSearchParams({ unread: String(unread), cursor })
      const result = await notificationRequest<NotificationPage>(`?${query}`, signal)
      if (!signal.aborted) { setPage(result); setCount(result.unread_count); setError("") }
    } catch {
      if (!signal.aborted) { setPage(null); setCount(null); setError("Inbox belum dapat dimuat. Coba muat ulang; status sebelumnya tidak dianggap sebagai hasil terbaru.") }
    } finally { if (!signal.aborted) setLoading(false) }
  }, [cursor, unread, revision, setCount])
  useVisibleRefresh(refresh, !pending)
  async function markRead(id?: string) {
    setPending(true); setError("")
    try {
      await notificationRequest(id ? `/${id}/read` : "/read-all", undefined, "POST")
      setCursors([""]); setRevision(value => value + 1)
    } catch { setError("Hasil penandaan belum dipastikan. Muat ulang untuk memeriksa hasil; mengulang tandai dibaca aman.") }
    finally { setPending(false) }
  }
  function filter(values: string[]) {
    if (!values.length) return
    setUnread(values[0] === "unread"); setCursors([""]); setPage(null)
  }
  return <>
    <div className="flex flex-wrap items-center gap-3">
      <ToggleGroup variant="outline" value={[unread ? "unread" : "all"]} onValueChange={filter} disabled={pending} aria-label="Filter notifikasi">
        <ToggleGroupItem value="all">Semua</ToggleGroupItem><ToggleGroupItem value="unread">Belum dibaca</ToggleGroupItem>
      </ToggleGroup>
      <Button variant="outline" disabled={pending || loading} onClick={() => { setCursors([""]); setRevision(value => value + 1) }}>Muat ulang inbox</Button>
      <Button disabled={pending || loading || !page?.unread_count} onClick={() => void markRead()}>Tandai semua dibaca</Button>
    </div>
    {error && <Alert variant="destructive"><AlertTitle>Periksa notifikasi</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    {loading && <p role="status">Memuat notifikasi…</p>}
    {page && <>
      <p>{page.unread_count} belum dibaca · waktu WIB</p>
      <p className="text-sm text-muted-foreground">Tandai dibaca hanya mengubah status pesan, bukan menyelesaikan masalah layanan.</p>
      {page.pruned_count > 0 && <Alert><AlertTitle>Retensi inbox</AlertTitle><AlertDescription><p>{page.pruned_count} notifikasi telah dibersihkan setelah retensi 90 hari.</p><p>Riwayat pembayaran dan Kredit tetap tersedia; jumlah belum dibaca hanya menghitung pesan yang masih tersimpan.</p></AlertDescription></Alert>}
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{unread ? "Tidak ada notifikasi belum dibaca" : page.pruned_count > 0 ? "Tidak ada notifikasi tersimpan" : "Belum ada notifikasi"}</EmptyTitle><EmptyDescription>Informasi layanan dan pesan Atlas akan muncul di sini.</EmptyDescription></EmptyHeader><EmptyContent>{unread ? <Button variant="outline" onClick={() => filter(["all"])}>Lihat semua notifikasi</Button> : <Link to="/dashboard" className="underline">Kembali ke ringkasan</Link>}</EmptyContent></Empty> : <ul aria-label="Daftar notifikasi" className="flex min-w-0 flex-col gap-4" aria-busy={loading || pending}>
        {page.items.map(item => <li key={item.id}><Card>
          <CardHeader><CardTitle><h2 className="break-words">{item.title}</h2></CardTitle><CardDescription>{kindLabel[item.kind] ?? "Notifikasi pengguna"} · <time dateTime={item.created_at}>{formatDateTime(item.created_at)}</time></CardDescription></CardHeader>
          <CardContent className="flex flex-col gap-3">
            <Badge variant={item.read_at ? "outline" : "secondary"}>{item.read_at ? "Dibaca" : "Belum dibaca"}</Badge>
            {item.body.length > 180 ? <><p className="whitespace-pre-wrap break-words">{item.body.slice(0, 180)}…</p><ContextPanel title="Baca pesan lengkap"><p className="whitespace-pre-wrap break-words">{item.body}</p></ContextPanel></> : <p className="whitespace-pre-wrap break-words">{item.body}</p>}
            {item.object_state === "archived" && <p>Objek telah diarsipkan; riwayat tetap tersedia.</p>}
            {item.object_state === "unavailable" && <p>Objek terkait tidak tersedia atau data diagnostik telah dibersihkan. Pesan ini tetap tersimpan.</p>}
          </CardContent>
          <CardFooter className="flex flex-wrap gap-3">
            {item.link && <a href={item.link} className="underline">Buka objek terkait</a>}
            {!item.read_at && <Button variant="outline" disabled={pending || loading} onClick={() => void markRead(item.id)}>Tandai dibaca</Button>}
          </CardFooter>
        </Card></li>)}
      </ul>}
      <nav aria-label="Halaman notifikasi" className="flex flex-wrap gap-3">
        <Button variant="outline" disabled={pending || loading || cursors.length === 1} onClick={() => { setCursors(values => values.slice(0, -1)); setPage(null) }}>Sebelumnya</Button>
        <Button variant="outline" disabled={pending || loading || !page.next_cursor} onClick={() => { setCursors(values => [...values, page.next_cursor]); setPage(null) }}>Berikutnya</Button>
      </nav>
    </>}
  </>
}
