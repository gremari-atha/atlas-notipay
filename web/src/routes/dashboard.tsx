import { createFileRoute, Link } from "@tanstack/react-router"
import { useEffect, useState } from "react"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { readDashboard, type Dashboard as DashboardData } from "@/lib/merchant"
import { Button } from "@/components/ui/button"
import { requireAccount } from "@/lib/session"
import { connectionStatus, ProviderConnectionDetail } from "@/components/provider-connection"
import { DashboardSummary } from "@/components/dashboard-summary"

export const Route = createFileRoute("/dashboard")({
  beforeLoad: () => requireAccount("/dashboard"),
  loader: () => readDashboard(),
  pendingComponent: () => <main id="main" className="page-section"><p role="status">Memuat ringkasan dashboard…</p></main>,
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Dashboard — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Dashboard,
})

const entryKind: Record<string, string> = { registration_bonus: "Bonus registrasi", credit_purchase: "Pembelian Kredit", admin_grant: "Pemberian Admin", service_fee: "Biaya layanan", credit_adjustment: "Penyesuaian Kredit" }
const number = (value: number | string) => (typeof value === "string" ? BigInt(value) : value).toLocaleString("id-ID")

function Dashboard() {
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
  const { user, merchants, credits, payments, summary } = data
  return <main id="main" className="page-section grid gap-8 lg:grid-cols-5">
    <aside className="flex min-w-0 flex-col items-start gap-5">
      <p className="eyebrow">RUANG PENGGUNA</p>
      <nav aria-label="Dashboard" className="flex flex-wrap gap-4 lg:flex-col">
        <a href="#ringkasan">Ringkasan</a><Link to="/transaksi/baru">Buat pembayaran</Link><Link to="/transaksi">Riwayat transaksi</Link><a href="#merchant">Merchant</a><Link to="/merchant">Kelola Merchant</Link><Link to="/koneksi">Kelola koneksi</Link><Link to="/api-key">API key</Link><Link to="/notifikasi">Inbox notifikasi</Link><Link to="/kredit">Beli Kredit</Link><a href="#kredit">Riwayat Kredit</a><Link to="/akun">Akun</Link>
      </nav>
      <p className="max-w-full break-all text-sm text-muted-foreground">{user.email}</p>
      <p className="text-sm">Metode login: <span>{user.login_method === "google" ? "Google" : "Email dan password"}</span></p>
      <LogoutButton />
    </aside>
    <div className="flex min-w-0 flex-col gap-6 lg:col-span-4">
      <section id="ringkasan" className="flex flex-col gap-3">
        <p className="eyebrow">AKTIVITAS ANDA</p><h1 className="section-heading">Dashboard</h1>
        <p>Merchant pertama Anda sudah tersimpan. Akses dashboard tetap tersedia jika koneksi bermasalah atau Merchant diarsipkan.</p>
        <Button variant="outline" className="self-start" onClick={onRefresh}>Perbarui dashboard</Button>
      </section>
      <DashboardSummary summary={summary} />
      <section id="pembayaran" className="flex min-w-0 flex-col gap-4" aria-labelledby="payments-heading">
        <h2 id="payments-heading" className="font-heading text-xl font-semibold">Pembayaran terbaru</h2>
        <p className="text-sm text-muted-foreground">Hingga 50 pembayaran terbaru, termasuk pembelian Kredit dan hasil final. Pratinjau ini bukan dasar angka ringkasan pembayaran pelanggan. <Link to="/transaksi" className="underline">Lihat seluruh riwayat transaksi</Link>.</p>
        {payments.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Belum ada pembayaran</EmptyTitle><EmptyDescription>Payment link yang Anda buat akan tersimpan di sini.</EmptyDescription></EmptyHeader><EmptyContent><Link to="/transaksi/baru" className="underline">Buat payment link pertama</Link></EmptyContent></Empty> : <ul className="flex flex-col gap-3">{payments.map(payment => <li key={payment.id}><Card>
          <CardHeader><CardTitle>{payment.merchant_name} · Total pembayaran Rp{number(payment.total)}</CardTitle><CardDescription>{payment.kind === "credit_purchase" ? "Pembelian Kredit" : "Pembayaran pelanggan"} · {payment.status} · {new Date(payment.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</CardDescription></CardHeader>
          <CardContent><Link to="/transaksi/$id" params={{ id: payment.id }} className="underline">Detail pembayaran <span className="break-all">{payment.id}</span></Link></CardContent>
        </Card></li>)}</ul>}
      </section>
      <section id="merchant" className="flex min-w-0 flex-col gap-4" aria-labelledby="merchant-heading">
        <h2 id="merchant-heading" className="font-heading text-xl font-semibold">Merchant Anda</h2>
        {merchants.map(merchant => <Card key={merchant.id}>
          <CardHeader><CardTitle>{merchant.name}</CardTitle><CardDescription><span className="break-all">{merchant.code}</span></CardDescription></CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex flex-wrap gap-2"><Badge variant="secondary">ShopeePay</Badge><Badge variant="outline">{connectionStatus[merchant.connection.status]}</Badge>{merchant.archived && <Badge variant="secondary">Diarsipkan</Badge>}</div>
            <dl className="grid gap-3 text-sm sm:grid-cols-2">
              <div><dt className="text-muted-foreground">Rentang Kode unik</dt><dd className="break-words">{BigInt(merchant.unique_code_min).toLocaleString("id-ID")}–{BigInt(merchant.unique_code_max).toLocaleString("id-ID")} (inklusif)</dd></div>
              <div><dt className="text-muted-foreground">WhatsApp</dt><dd className="break-all">{merchant.whatsapp}</dd></div>
              <div><dt className="text-muted-foreground">Filter outlet</dt><dd className="break-all">{merchant.outlet_filter || "Semua outlet"}</dd></div>
              <div><dt className="text-muted-foreground">Webhook</dt><dd className="break-all">{merchant.webhook_url || "Belum diisi"}</dd></div>
            </dl>
            <p className="text-sm text-muted-foreground">Token dan secret webhook disimpan terenkripsi dan disamarkan. Status koneksi bukan verifikasi kepemilikan QRIS.</p>
            <ProviderConnectionDetail connection={merchant.connection} />
            <Link to="/merchant" hash={`merchant-${merchant.id}`} className="underline">Kelola Merchant {merchant.code}</Link>
            {(merchant.connection.status === "temporary_failure" || merchant.connection.status === "credentials_rejected" || merchant.connection.credential_incident) && <Link to="/koneksi" hash={`connection-${merchant.connection.id}`} className="underline">Periksa koneksi {merchant.code}</Link>}
          </CardContent>
        </Card>)}
      </section>
      <section id="kredit" className="flex min-w-0 flex-col gap-4" aria-labelledby="kredit-heading">
        <h2 id="kredit-heading" className="font-heading text-xl font-semibold">Riwayat Kredit</h2>
        <ul data-testid="credit-history" className="flex flex-col gap-3">
          {credits.entries.map(entry => <li key={entry.id}><Card>
            <CardHeader><CardTitle>{entryKind[entry.kind] ?? entry.kind}</CardTitle><CardDescription><time dateTime={entry.created_at}>{new Date(entry.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</time></CardDescription></CardHeader>
            <CardContent className="flex flex-wrap justify-between gap-3"><p>{entry.delta > 0 ? "+" : ""}{number(entry.delta)} Kredit</p><p>Saldo sesudah: {number(entry.balance_after_exact)}</p>{entry.source_reference && <p className="break-words">Referensi: {entry.source_reference}</p>}{entry.payment_id && <a className="underline" href={`/transaksi/${entry.payment_id}`}>Pembelian asal</a>}</CardContent>
          </Card></li>)}
        </ul>
        <p className="text-sm text-muted-foreground">Menampilkan hingga 100 catatan terbaru dari API. Kredit tidak dapat ditransfer, dicairkan, atau direfund.</p>
      </section>
      <Alert><AlertTitle>Batas konfirmasi pembayaran</AlertTitle><AlertDescription>Adapter ShopeePay memakai HTTP langsung berdasarkan kontrak terbatas, bukan API resmi. Uji pembayaran QRIS Atlas pada aplikasi Pembayar Anda secara terkontrol sebelum pemakaian umum. Fixture tidak membuktikan dukungan semua aplikasi. Pengiriman webhook tetap tahap berikutnya.</AlertDescription></Alert>
    </div>
  </main>
}
