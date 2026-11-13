import { createFileRoute, Link } from "@tanstack/react-router"
import { useState } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { accountAction } from "@/lib/session"

export const Route = createFileRoute("/verifikasi")({
  validateSearch: (search: Record<string, unknown>) => ({ token: typeof search.token === "string" && search.token.length <= 256 ? search.token : "" }),
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Konfirmasi verifikasi — Atlas Notipay" }, { name: "referrer", content: "no-referrer" }, { name: "robots", content: "noindex, nofollow" }] }),
  component: Verify,
})

function Verify() {
  const { token } = Route.useSearch()
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Verifikasi email Anda</h1>
    <p>Konfirmasikan tautan ini untuk memverifikasi email. Bonus pendaftaran 1.000 Kredit hanya diberikan sekali.</p>
    {(error || !token) && <Alert variant="destructive"><AlertTitle>Verifikasi belum berhasil</AlertTitle><AlertDescription>{error || "Tautan verifikasi tidak valid. Masuk untuk mengirim ulang email."}</AlertDescription></Alert>}
    <Button disabled={pending || !token} onClick={async () => {
      setPending(true)
      try { await accountAction("verify", { token }); window.location.replace("/onboarding") }
      catch (error) { setError(error instanceof Error ? error.message : "Verifikasi belum berhasil. Coba lagi."); setPending(false) }
    }}>{pending ? "Memverifikasi…" : "Verifikasi email"}</Button>
    <Link to="/verifikasi-email" className="underline">Kirim ulang email verifikasi</Link>
    <p className="text-sm text-muted-foreground">Membuka tautan di browser lain? <Link to="/masuk" className="underline">Masuk ke akun Anda</Link> untuk melanjutkan onboarding.</p>
  </main>
}
