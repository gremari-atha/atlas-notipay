import { createFileRoute, getRouteApi, Link } from "@tanstack/react-router"
import { useState } from "react"
import { ArrowDown, ArrowRight, Check, CircleAlert, RefreshCw, ScanLine, ShieldCheck, Wallet } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { formatRate, readPublicSettings } from "@/lib/public-settings"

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
    <section className="page-section grid items-center gap-12 py-16 md:grid-cols-2 md:py-24">
      <div className="flex flex-col items-start gap-6">
        <Badge variant="secondary">QRIS milik Anda · ShopeePay merchant</Badge>
        <h1 className="text-4xl leading-tight font-bold tracking-tight sm:text-5xl">QRIS Anda.<br /><span className="text-primary">Alur pembayaran lebih tertata.</span></h1>
        <p className="max-w-xl text-lg leading-relaxed text-muted-foreground">Hubungkan QRIS statis milik Anda. Atlas Notipay membantu mencatat dan mengenali pembayaran, tanpa menampung dana pembayaran Anda.</p>
        <div className="flex flex-wrap gap-3">
          <Link to="/mulai" className={buttonVariants({ size: "lg" })}>Kenali sebelum mulai <ArrowRight data-icon="inline-end" aria-hidden="true" /></Link>
          <a href="#cara-kerja" className={buttonVariants({ variant: "outline", size: "lg" })}>Lihat cara kerja <ArrowDown data-icon="inline-end" aria-hidden="true" /></a>
        </div>
        <p className="text-sm text-muted-foreground">Integrasi mandiri, bukan integrasi resmi provider atau Bank Indonesia.</p>
      </div>
      <Card>
        <CardHeader><CardTitle><h2>Dana tetap menuju QRIS Anda</h2></CardTitle><CardDescription>Alur konsep · bukan transaksi pembayaran nyata</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-5">
          <div className="flex items-start gap-4 rounded-xl bg-muted p-5"><ScanLine className="size-7 shrink-0 text-primary" aria-hidden="true" /><div><h3 className="font-semibold">Pembayar membayar total yang ditampilkan</h3><p className="mt-2 text-muted-foreground">Nominal pokok + Kode unik, langsung ke QRIS milik Pengguna.</p></div></div>
          <div className="flex items-start gap-4 rounded-xl bg-muted p-5"><ShieldCheck className="size-7 shrink-0 text-primary" aria-hidden="true" /><div><h3 className="font-semibold">Atlas mencocokkan bukti pembayaran</h3><p className="mt-2 text-muted-foreground">Nominal, sumber, status, dan waktu diperiksa. Pencocokan tetap memiliki risiko salah kait.</p></div></div>
          <div className="flex items-start gap-4 rounded-xl bg-muted p-5"><Wallet className="size-7 shrink-0 text-primary" aria-hidden="true" /><div><h3 className="font-semibold">Kredit membayar biaya layanan</h3><p className="mt-2 text-muted-foreground">Dipotong setelah pembayaran sukses, bukan saat transaksi dibuat.</p></div></div>
        </CardContent>
        <CardFooter><p>Atlas tidak menerbitkan invoice resmi provider.</p></CardFooter>
      </Card>
    </section>

    <section id="cara-kerja" className="border-y bg-muted/40">
      <div className="page-section flex flex-col gap-8">
        <div><p className="eyebrow">CARA KERJA</p><h2 className="section-heading">Dari QRIS statis ke alur yang tercatat.</h2></div>
        <ol className="grid gap-8 md:grid-cols-3">
          <li className="flex flex-col gap-3"><span className="step-number">01</span><h3>Siapkan Merchant Anda</h3><p>Masukkan QRIS statis dan Koneksi provider. Provider pertama yang dituju adalah ShopeePay merchant; verifikasi integrasi nyata belum selesai.</p></li>
          <li className="flex flex-col gap-3"><span className="step-number">02</span><h3>Buat permintaan pembayaran</h3><p>Atlas menambahkan Kode unik pada Nominal pokok dan menyiapkan QRIS bernominal melalui konversi lokal, tanpa ID invoice resmi provider.</p></li>
          <li className="flex flex-col gap-3"><span className="step-number">03</span><h3>Kenali hasilnya</h3><p>Catatan provider dicocokkan dengan aturan nominal, sumber, status sukses, dan waktu. Dashboard, API, serta webhook akan menyediakan hasil.</p></li>
        </ol>
      </div>
    </section>

    <section id="kredit" className="page-section grid gap-8 md:grid-cols-2">
      <div className="flex flex-col gap-5"><p className="eyebrow">TARIF & KREDIT</p><h2 className="section-heading">Bayar layanan dengan Kredit.</h2><p className="text-muted-foreground">Kredit adalah saldo layanan, bukan saldo uang yang dapat ditarik. Satu Kredit membayar Rp1 biaya layanan.</p><ul className="flex flex-col gap-4">{[
        "Biaya dihitung dari Nominal pokok, tidak termasuk Kode unik.",
        "Pembulatan ke Kredit terdekat; pecahan 0,5 dibulatkan naik.",
        "Tidak ada penahanan Kredit pada transaksi pending.",
        "Kredit tidak dapat ditransfer, dicairkan, atau direfund.",
      ].map(item => <li key={item} className="flex gap-3"><Check className="mt-1 size-4 shrink-0 text-primary" aria-hidden="true" />{item}</li>)}</ul></div>
      <Card>
        <CardHeader><CardTitle><h3>Tarif layanan saat ini</h3></CardTitle><CardDescription>Dibaca langsung dari konfigurasi layanan.</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-5">
          {settings && !failed ? <><p className="text-5xl font-bold text-primary" data-testid="current-tariff">{formatRate(settings.rate_percent)}</p><p>dari Nominal pokok transaksi pembayaran berhasil.</p><p className="text-sm text-muted-foreground">Batas pembayaran saat ini: {new Intl.NumberFormat("id-ID").format(settings.payment_expiry_seconds / 60)} menit, diikuti jendela penyelesaian pengecekan 2 menit untuk pembayaran tepat waktu.</p></> : <Alert variant="destructive"><CircleAlert aria-hidden="true" /><AlertTitle>Tarif belum dapat dimuat</AlertTitle><AlertDescription>Koneksi ke layanan bermasalah. Tidak ada tarif perkiraan yang ditampilkan.</AlertDescription></Alert>}
          <p className="text-sm text-muted-foreground">Transaksi menyimpan tarif dan batas waktu ketika dibuat. Perubahan pengaturan tidak mengubah transaksi yang sudah dibuat.</p>
          <Button variant="outline" disabled={pending} onClick={refresh}><RefreshCw data-icon="inline-start" aria-hidden="true" />{pending ? "Memuat tarif…" : "Perbarui tarif"}</Button>
          <noscript><p className="text-sm">Muat ulang halaman untuk membaca tarif terbaru.</p></noscript>
        </CardContent>
        <CardFooter><p>Pembelian Kredit: Rp10.000–Rp5.000.000, kelipatan Rp1.000. Nominal pokok pembelian menjadi Kredit, tanpa biaya layanan Atlas tambahan.</p></CardFooter>
      </Card>
    </section>

    <section id="batasan" className="page-section flex flex-col gap-6 pt-0">
      <div><p className="eyebrow">TRANSPARAN SEJAK AWAL</p><h2 className="section-heading">Pahami batasannya, bukan hanya kemudahannya.</h2></div>
      <Alert><CircleAlert aria-hidden="true" /><AlertTitle>QRIS tidak berhenti menerima dana ketika Atlas kedaluwarsa</AlertTitle><AlertDescription>Expiry hanya batas logis di Atlas. Pembayaran terlambat atau melalui salinan QRIS lama tetap bisa masuk ke provider, tetapi tidak membuka kembali transaksi Atlas yang sudah final.</AlertDescription></Alert>
      <div className="grid gap-6 text-sm leading-relaxed text-muted-foreground md:grid-cols-2"><p>Gunakan QRIS khusus Atlas. Catatan provider tidak terikat resmi dengan transaksi Atlas: pembayaran dari luar Atlas yang memenuhi aturan masih dapat salah dikaitkan. Kode unik membantu membedakan nominal, bukan jaminan identitas invoice.</p><p>Integrasi provider tidak resmi dapat mengalami perubahan, gangguan, atau token ditolak. Hasil konversi QRIS dan adapter ShopeePay masih memerlukan verifikasi live terkontrol. Jika pembayaran bermasalah, Pembayar menghubungi Pengguna penerima dana; pembelian Kredit menghubungi Atlas.</p></div>
      <Link to="/syarat" className="text-sm font-medium text-primary underline underline-offset-4">Baca syarat, risiko, dan kebijakan layanan</Link>
    </section>
  </main>
}
