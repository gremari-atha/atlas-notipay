import { createFileRoute, Link } from "@tanstack/react-router"
import { RequestPasswordReset } from "@/components/password-recovery"

export const Route = createFileRoute("/lupa-password")({
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Lupa password — Atlas Notipay" }] }),
  component: ForgotPassword,
})

function ForgotPassword() {
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Lupa password?</h1>
    <p>Masukkan email akun email/password Anda untuk menerima tautan reset. Membuka tautan tidak mengganti password sampai Anda menyimpan password baru.</p>
    <RequestPasswordReset />
    <p className="text-sm text-muted-foreground">Menggunakan Google? Masuk dengan Google; reset ini tidak membuat metode login password.</p>
    <Link to="/masuk" className="underline">Kembali ke halaman masuk</Link>
  </main>
}
