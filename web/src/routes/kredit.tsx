import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { CreditPurchases } from "@/components/credit-purchase"
import { readPurchases } from "@/lib/credit-purchase"
import { requireAccount } from "@/lib/session"
import { readCredits } from "@/lib/credit"
import { CreditHistory } from "@/components/credit-history"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

export const Route = createFileRoute("/kredit")({
  beforeLoad: () => requireAccount("/dashboard"),
  loader: async () => { const [purchases, credits] = await Promise.all([readPurchases(), readCredits()]); return { purchases, credits } },
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Beli Kredit — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Page,
})

function Page() {
  const { user } = Route.useRouteContext()
  const { purchases, credits } = Route.useLoaderData()
  return <main id="main" className="page-section flex min-w-0 max-w-4xl flex-col gap-6"><h1 className="section-heading">Pembelian Kredit</h1>
    <Card><CardHeader><CardTitle>Saldo Kredit</CardTitle><CardDescription>1 Kredit membayar Rp1 biaya layanan.</CardDescription></CardHeader><CardContent><strong data-testid="credit-balance" className="break-words text-3xl tabular-nums">{BigInt(credits.balance_exact).toLocaleString("id-ID")} Kredit</strong>{BigInt(credits.balance_exact) < 0n && <p className="mt-3">Isi Kredit sebelum membuat pembayaran baru. Transaksi aktif tetap diproses.</p>}</CardContent></Card>
    <CreditPurchases owner={user.id} initial={purchases} />
    <CreditHistory history={credits} />
  </main>
}
