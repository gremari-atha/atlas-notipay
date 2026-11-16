import { createFileRoute, Link, useNavigate, useLocation } from "@tanstack/react-router"
import { useEffect, useState } from "react"
import { AccountUnavailable } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { readDashboard, type Dashboard as DashboardData } from "@/lib/merchant"
import { Button, buttonVariants } from "@/components/ui/button"
import { requireAccount } from "@/lib/session"
import { DashboardSummary } from "@/components/dashboard-summary"
import { PaymentList } from "@/components/payment-list"

export const Route = createFileRoute("/dashboard")({
  beforeLoad: () => requireAccount("/dashboard"),
  loader: () => readDashboard(),
  pendingComponent: () => <main id="main" className="page-section"><p role="status">Memuat ringkasan dashboard…</p></main>,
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
    {pending && <p role="status">Memuat ringkasan dashboard…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Ringkasan belum dapat dimuat</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button className="self-start" disabled={pending} onClick={() => void refresh()}>Coba muat dashboard lagi</Button>
  </main>
  return <DashboardContent data={data} onRefresh={() => void refresh()} />
}

function DashboardContent({ data, onRefresh }: { data: DashboardData; onRefresh: () => void }) {
  return <main id="main" className="page-section flex min-w-0 flex-col gap-6">
    <section id="ringkasan" className="flex flex-wrap items-center justify-between gap-4">
      <div><p className="eyebrow">AKTIVITAS ANDA</p><h1 className="section-heading">Dashboard</h1></div>
      <div className="flex flex-wrap gap-3"><Button variant="outline" onClick={onRefresh}>Perbarui dashboard</Button><Link to="/transaksi/baru" className={buttonVariants()}>Buat pembayaran</Link></div>
    </section>
    <DashboardSummary summary={data.summary} />
    <section id="pembayaran" className="flex min-w-0 flex-col gap-4" aria-labelledby="payments-heading">
      <div className="flex flex-wrap items-center justify-between gap-3"><h2 id="payments-heading" className="font-heading text-xl font-semibold">Pembayaran terbaru</h2><Link to="/transaksi" className="underline">Lihat semua</Link></div>
      {data.payments.length ? <PaymentList payments={data.payments.slice(0, 5)} returnTo="/dashboard" /> : <Empty><EmptyHeader><EmptyTitle>Belum ada pembayaran pelanggan</EmptyTitle><EmptyDescription>Mulai dari payment link pertama Anda.</EmptyDescription></EmptyHeader><EmptyContent><Link to="/transaksi/baru" className="underline">Buat payment link pertama</Link></EmptyContent></Empty>}
    </section>
  </main>
}
