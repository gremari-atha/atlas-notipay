import { createFileRoute, getRouteApi, redirect } from "@tanstack/react-router"
import { AuthForm, AccountUnavailable } from "@/components/account"
import { buttonVariants } from "@/components/ui/button"
import { readSession } from "@/lib/session"

export const Route = createFileRoute("/mulai")({
  beforeLoad: async () => { const user = await readSession(); if (user) throw redirect({ href: user.next_path }) },
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Buat akun — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Begin,
})

function Begin() {
  const settings = getRouteApi("__root__").useLoaderData().settings
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <p className="eyebrow">MULAI DENGAN INFORMASI YANG JELAS</p><h1 className="section-heading">Buat akun Atlas Notipay</h1>
    <p>Daftar, verifikasi email, lalu siapkan Merchant pertama. Dashboard dan pembuatan pembayaran tetap terkunci sampai onboarding selesai.</p>
    <AuthForm registering />
    {settings?.support_email ? <a href={`mailto:${settings.support_email}`} className={buttonVariants()}>Hubungi Atlas: {settings.support_email}</a> : <p className="text-muted-foreground">Kontak Atlas belum dikonfigurasi oleh operator. Kanal bantuan dan identitas operator harus dilengkapi sebelum layanan dibuka untuk publik.</p>}
    <p className="text-sm text-muted-foreground">Dana pembayaran diterima langsung melalui QRIS Anda. Atlas bukan tempat pencairan dana maupun layanan refund uang Pembayar.</p>
  </main>
}
