import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/onboarding")({
  beforeLoad: () => requireAccount("/onboarding"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Merchant pertama — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Onboarding,
})

function Onboarding() {
  const { user } = Route.useRouteContext()
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <p className="eyebrow">EMAIL TERVERIFIKASI · LANGKAH BERIKUTNYA</p><h1 className="section-heading">Siapkan Merchant pertama</h1>
    <p className="break-all">{user.email}</p>
    <p>Saldo layanan Anda: <strong data-testid="credit-balance">{user.credit_balance.toLocaleString("id-ID")} Kredit</strong>.</p>
    <Alert><AlertTitle>Konfigurasi Merchant belum tersedia</AlertTitle><AlertDescription>Form konfigurasi disediakan pada tahap berikutnya (tiket 04). Akun dan bonus Anda tersimpan. Dashboard dan pembuatan pembayaran tetap terkunci; tidak ada pembayaran percobaan yang diperlukan.</AlertDescription></Alert>
    <Button disabled>Konfigurasi Merchant</Button>
    <p className="text-sm text-muted-foreground">Siapkan QRIS statis khusus Atlas. Kredit tidak dapat ditransfer, dicairkan, atau direfund.</p>
    <LogoutButton />
  </main>
}
