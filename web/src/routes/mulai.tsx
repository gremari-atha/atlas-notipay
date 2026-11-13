import { createFileRoute, getRouteApi } from "@tanstack/react-router"
import { Info } from "lucide-react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { buttonVariants } from "@/components/ui/button"

export const Route = createFileRoute("/mulai")({
  head: () => ({ meta: [{ title: "Mulai & kontak — Atlas Notipay" }] }),
  component: Begin,
})

function Begin() {
  const settings = getRouteApi("__root__").useLoaderData().settings
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <p className="eyebrow">MULAI DENGAN INFORMASI YANG JELAS</p><h1 className="section-heading">Siapkan QRIS milik Anda.</h1>
    <p>Atlas Notipay sedang dibangun. Registrasi, login, dan pembuatan transaksi belum tersedia pada demo fondasi ini. Tidak ada data akun atau pembayaran yang diminta melalui halaman ini.</p>
    <Alert><Info aria-hidden="true" /><AlertTitle>Sebelum registrasi tersedia</AlertTitle><AlertDescription>Siapkan QRIS statis khusus Atlas dari provider Anda dan pahami risiko pencocokan serta expiry. Jangan kirim token provider melalui email atau kontak bantuan.</AlertDescription></Alert>
    {settings?.support_email ? <a href={`mailto:${settings.support_email}`} className={buttonVariants()}>Hubungi Atlas: {settings.support_email}</a> : <p className="text-muted-foreground">Kontak Atlas belum dikonfigurasi oleh operator. Kanal bantuan dan identitas operator harus dilengkapi sebelum layanan dibuka untuk publik.</p>}
    <p className="text-sm text-muted-foreground">Dana pembayaran diterima langsung melalui QRIS Anda. Atlas bukan tempat pencairan dana maupun layanan refund uang Pembayar.</p>
  </main>
}
