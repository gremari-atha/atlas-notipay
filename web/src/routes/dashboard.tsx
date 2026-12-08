import { createFileRoute, Link, useNavigate, useLocation } from "@tanstack/react-router"
import { useEffect, useState } from "react"
import { ArrowRight, Plus, RefreshCw, Store } from "lucide-react"
import { AccountUnavailable } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { readDashboard, type Dashboard as DashboardData } from "@/lib/merchant"
import { Button, buttonVariants } from "@/components/ui/button"
import { requireAccount } from "@/lib/session"
import { DashboardSummary } from "@/components/dashboard-summary"
import { PaymentList } from "@/components/payment-list"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { LoadingState } from "@/components/loading-state"

export const Route = createFileRoute("/dashboard")({
  beforeLoad: () => requireAccount("/dashboard"),
  loader: () => readDashboard(),
  pendingComponent: () => <main id="main" className="page-section"><LoadingState label="Memuat ringkasan dashboard…" dashboard /></main>,
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Dashboard — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Dashboard,
})

function Dashboard() {
  const navigate = useNavigate()
  const hash = useLocation({ select: location => location.hash })
  useEffect(() => {
    if (hash === "kredit") void navigate({ to: "/kredit", hash: "riwayat", replace: true })
    if (hash === "merchant") void navigate({ to: "/merchant", replace: true })
  }, [hash, navigate])
  const initial = Route.useLoaderData()
  const [data, setData] = useState<DashboardData | null>(initial)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  useEffect(() => { setData(initial) }, [initial])
  async function refresh() {
    setPending(true); setError(""); setData(null)
    try {
      const response = await fetch("/api/v1/dashboard", { credentials: "same-origin", cache: "no-store", signal: AbortSignal.timeout(10000) })
      const body = await response.json()
      if (!response.ok) throw new Error(body.error?.message ?? "Dashboard belum tersedia atau akses akun dibatasi.")
      setData(body.data)
    } catch (caught) {
      setError(caught instanceof Error && caught.name === "Error" ? caught.message : "Koneksi bermasalah. Coba muat dashboard lagi; ini bukan ringkasan kosong.")
    } finally { setPending(false) }
  }
  if (!data) return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <h1 className="section-heading">Dashboard</h1>
    {pending && <LoadingState label="Memuat ringkasan dashboard…" dashboard />}
    {error && <Alert variant="destructive"><AlertTitle>Ringkasan belum dapat dimuat</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button className="self-start" disabled={pending} onClick={() => void refresh()}>Coba muat dashboard lagi</Button>
  </main>
  return <DashboardContent data={data} onRefresh={() => void refresh()} />
}

function DashboardContent({ data, onRefresh }: { data: DashboardData; onRefresh: () => void }) {
  const [configured, setConfigured] = useState(false)
  useEffect(() => {
    try {
      if (sessionStorage.getItem("atlas-merchant-saved") === data.user.id) {
        setConfigured(true); sessionStorage.removeItem("atlas-merchant-saved")
      }
    } catch { /* This optional guidance does not gate the dashboard. */ }
  }, [data.user.id])
  return <main id="main" className="page-section flex min-w-0 max-w-none flex-col gap-6">
    <section id="ringkasan" className="flex flex-wrap items-center justify-between gap-4">
      <div><h1 className="section-heading">Dashboard</h1><p className="page-description">Ringkasan pembayaran dan Merchant Anda.</p></div>
      <div className="flex flex-wrap gap-2"><Button variant="outline" size="icon" aria-label="Perbarui dashboard" onClick={onRefresh}><RefreshCw aria-hidden="true" /></Button><Link to="/transaksi/baru" className={buttonVariants()}><Plus data-icon="inline-start" aria-hidden="true" />Buat pembayaran</Link></div>
    </section>
    {configured && <Alert><AlertTitle>Konfigurasi tersimpan</AlertTitle><AlertDescription>Penyimpanan belum menguji koneksi atau membuktikan kepemilikan QRIS. <Link to="/transaksi/baru" className="underline">Buat pembayaran terkontrol (opsional)</Link>. Anda tetap dapat memakai dashboard tanpa trial.</AlertDescription></Alert>}
    <DashboardSummary summary={data.summary} paymentsBlocked={data.user.payments_blocked} />
    <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_16rem]">
    <Card id="pembayaran" role="region" aria-labelledby="payments-heading">
      <CardHeader className="flex flex-row items-center justify-between gap-3"><CardTitle><h2 id="payments-heading">Pembayaran terbaru</h2></CardTitle><Link to="/transaksi" className={buttonVariants({ variant: "link" })}>Lihat semua<ArrowRight data-icon="inline-end" aria-hidden="true" /></Link></CardHeader>
      <CardContent>
      {data.payments.length ? <PaymentList table compact payments={data.payments.slice(0, 5)} returnTo="/dashboard" /> : <Empty><EmptyHeader><EmptyTitle>Belum ada pembayaran pelanggan</EmptyTitle><EmptyDescription>Mulai dari tautan pembayaran pertama Anda.</EmptyDescription></EmptyHeader><EmptyContent><Link to="/transaksi/baru" className="underline">Buat pembayaran pertama</Link></EmptyContent></Empty>}
      </CardContent>
    </Card>
    <Card><CardHeader><CardTitle><h2>Merchant Anda</h2></CardTitle><CardDescription>{data.summary.active_merchant_count.toLocaleString("id-ID")} Merchant aktif</CardDescription></CardHeader><CardContent className="flex flex-col gap-4">{data.merchants.slice(0, 3).map(merchant => <div key={merchant.id} className="flex items-center justify-between gap-3"><span className="flex min-w-0 items-center gap-2 text-sm"><Store className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" /><span className="break-words">{merchant.name}</span></span><Badge variant={merchant.archived ? "outline" : merchant.configuration_ready ? "success" : "warning"}>{merchant.archived ? "Diarsipkan" : merchant.configuration_ready ? "Siap" : "Perlu tindakan"}</Badge></div>)}{!data.merchants.length && <p className="text-sm text-muted-foreground">Belum ada Merchant pada ringkasan ini.</p>}</CardContent><CardFooter><Link to="/merchant" className={buttonVariants({ variant: "outline" })}>Kelola Merchant<ArrowRight data-icon="inline-end" aria-hidden="true" /></Link></CardFooter></Card>
    </div>
  </main>
}
