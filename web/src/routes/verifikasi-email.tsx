import { createFileRoute } from "@tanstack/react-router"
import { useState } from "react"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { accountAction, requireAccount } from "@/lib/session"

export const Route = createFileRoute("/verifikasi-email")({
  beforeLoad: () => requireAccount("/verifikasi-email"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Verifikasi email — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: VerificationPending,
})

function VerificationPending() {
  const { user } = Route.useRouteContext()
  const [message, setMessage] = useState("")
  const [pending, setPending] = useState(false)
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Periksa email Anda</h1>
    <p>Tautan verifikasi dikirim ke:</p><p className="break-all font-semibold">{user.email}</p>
    <p>Tautan berlaku 24 jam. Periksa folder spam. Setelah verifikasi Anda memperoleh bonus 1.000 Kredit satu kali, lalu menuju konfigurasi Merchant pertama.</p>
    {message && <Alert><AlertTitle>Status pengiriman</AlertTitle><AlertDescription>{message}</AlertDescription></Alert>}
    <Button disabled={pending} onClick={async () => {
      setPending(true)
      try { await accountAction("resend-verification"); setMessage("Email verifikasi baru telah diterima layanan pengiriman. Periksa kotak masuk Anda.") }
      catch (error) { setMessage(error instanceof Error ? error.message : "Email belum berhasil dikirim. Coba lagi.") }
      finally { setPending(false) }
    }}>{pending ? "Mengirim…" : "Kirim ulang email"}</Button>
    <a href="/onboarding" className="underline">Saya sudah memverifikasi email</a>
    <LogoutButton />
  </main>
}
