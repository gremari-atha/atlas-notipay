import { createFileRoute, getRouteApi, Link } from "@tanstack/react-router"
import { useState } from "react"
import { ArrowDown, CircleAlert, RefreshCw } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { formatRate, readPublicSettings } from "@/lib/public-settings"
import { AccountCTA } from "@/components/session-navigation"

export const Route = createFileRoute("/")({ component: Landing })
const rootRoute = getRouteApi("__root__")

function Landing() {
  const initial = rootRoute.useLoaderData().settings
  const [fresh, setFresh] = useState(initial)
  const [pending, setPending] = useState(false)
  const [failed, setFailed] = useState(false)
  const settings = fresh ?? initial

  async function refresh() {
    setPending(true)
    try { setFresh(await readPublicSettings()); setFailed(false) }
    catch { setFresh(null); setFailed(true) }
    finally { setPending(false) }
  }

  return <main id="main">
    <section className="page-section py-16 md:py-20">
      <div className="flex flex-col items-start gap-6">
        <Badge variant="secondary">QRIS milik Anda · ShopeePay merchant</Badge>
        <h1 className="max-w-3xl text-4xl leading-tight font-bold tracking-tight sm:text-5xl">QRIS Anda.<br /><span className="text-primary">Alur pembayaran lebih tertata.</span></h1>
        <p className="max-w-xl text-lg leading-relaxed text-muted-foreground">Hubungkan QRIS statis milik Anda. Atlas Notipay membantu mencatat dan mengenali pembayaran, tanpa menampung dana pembayaran Anda.</p>
        <div className="flex flex-wrap gap-3">
          <AccountCTA primary />
          <a href="#cara-kerja" className={buttonVariants({ variant: "outline", size: "lg" })}>Lihat cara kerja <ArrowDown data-icon="inline-end" aria-hidden="true" /></a>
        </div>
        <p className="text-sm text-muted-foreground">Dana langsung menuju QRIS Anda. Kredit hanya untuk biaya layanan.</p>
      </div>
    </section>

    <section id="cara-kerja" className="border-y bg-muted/40">
      <div className="page-section flex flex-col gap-8">
        <div><p className="eyebrow">CARA KERJA</p><h2 className="section-heading">Dari QRIS statis ke alur yang tercatat.</h2></div>
        <ol className="grid gap-8 md:grid-cols-3">
          <li className="flex flex-col gap-3"><span className="step-number">01</span><h3>Siapkan Merchant</h3><p>Unggah QRIS statis, lalu hubungkan akun ShopeePay merchant Anda.</p></li>
          <li className="flex flex-col gap-3"><span className="step-number">02</span><h3>Bagikan payment link</h3><p>Buat pembayaran dari dashboard atau API. Pembayar memindai QRIS dengan total yang ditampilkan.</p></li>
          <li className="flex flex-col gap-3"><span className="step-number">03</span><h3>Pantau hasilnya</h3><p>Lihat status di dashboard atau API, dan atur webhook untuk menerima pembaruan.</p></li>
        </ol>
      </div>
    </section>

    <section id="kredit" className="page-section grid gap-8 md:grid-cols-2">
      <div className="flex flex-col gap-5"><p className="eyebrow">TARIF & KREDIT</p><h2 className="section-heading">Biaya hanya saat pembayaran berhasil.</h2><p className="text-muted-foreground">Satu Kredit membayar Rp1 biaya layanan. Biaya dihitung dari Nominal pokok, tanpa Kode unik.</p><p className="text-sm text-muted-foreground">Kredit adalah saldo layanan. Tidak dapat ditransfer, dicairkan, atau direfund.</p></div>
      <Card>
        <CardHeader><CardTitle><h3>Tarif layanan saat ini</h3></CardTitle><CardDescription>Per transaksi pembayaran berhasil.</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-5">
          {settings && !failed ? <><p className="text-5xl font-bold text-primary" data-testid="current-tariff">{formatRate(settings.rate_percent)}</p><p>dari Nominal pokok.</p></> : <Alert variant="destructive"><CircleAlert aria-hidden="true" /><AlertTitle>Tarif belum dapat dimuat</AlertTitle><AlertDescription>Koneksi ke layanan bermasalah. Coba muat tarif lagi.</AlertDescription></Alert>}
          <p className="text-sm text-muted-foreground">Transaksi memakai tarif saat dibuat.</p>
          <Button variant="outline" disabled={pending} onClick={refresh}><RefreshCw data-icon="inline-start" aria-hidden="true" />{pending ? "Memuat tarif…" : "Perbarui tarif"}</Button>
          <noscript><p className="text-sm">Muat ulang halaman untuk membaca tarif terbaru.</p></noscript>
        </CardContent>
        <CardFooter><p>Isi Kredit mulai Rp10.000, tanpa biaya layanan Atlas tambahan.</p></CardFooter>
      </Card>
    </section>

    <section id="batasan" className="page-section flex flex-col gap-6 pt-0">
      <h2 className="text-lg font-semibold">Sebelum menggunakan Atlas</h2>
      <p className="max-w-3xl text-sm leading-relaxed text-muted-foreground">Integrasi mandiri, bukan layanan resmi provider. Gunakan QRIS khusus Atlas dan uji pembayaran secara terkontrol sebelum pemakaian umum. Pencocokan memiliki risiko salah kait; kedaluwarsa di Atlas tidak menghentikan QRIS menerima dana.</p>
      <Link to="/syarat" className="text-sm font-medium text-primary underline underline-offset-4">Baca syarat, risiko, dan kebijakan layanan</Link>
    </section>
  </main>
}
