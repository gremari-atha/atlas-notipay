import { createFileRoute, useLocation, useNavigate } from "@tanstack/react-router"
import { useSyncExternalStore } from "react"
import { AccountUnavailable } from "@/components/account"
import { CreditPurchases } from "@/components/credit-purchase"
import { readPurchases } from "@/lib/credit-purchase"
import { requireAccount } from "@/lib/session"
import { readCredits } from "@/lib/credit"
import { CreditHistory } from "@/components/credit-history"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"

const subscribeHash = (changed: () => void) => {
  window.addEventListener("hashchange", changed)
  window.addEventListener("popstate", changed)
  return () => { window.removeEventListener("hashchange", changed); window.removeEventListener("popstate", changed) }
}
const browserHash = () => window.location.hash.slice(1)

export const Route = createFileRoute("/kredit")({
  beforeLoad: () => requireAccount("/dashboard"),
  loader: async () => { const [purchases, credits] = await Promise.all([readPurchases(), readCredits()]); return { purchases, credits } },
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Kredit — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Page,
})

function Page() {
  const { user } = Route.useRouteContext()
  const { purchases, credits } = Route.useLoaderData()
  // Router navigations trigger a render; native fragment changes notify the
  // external store too. The browser URL, not a mirrored state, owns the hash.
  useLocation({ select: location => location.hash })
  const activeHash = useSyncExternalStore(subscribeHash, browserHash, () => "")
  const navigate = useNavigate()
  const tab = ["pembelian", "riwayat"].includes(activeHash) ? activeHash : "isi"
  return <main id="main" className="page-section flex min-w-0 max-w-5xl flex-col gap-6"><h1 className="section-heading">Kredit</h1>
    <Card><CardHeader><CardTitle>Saldo Kredit</CardTitle><CardDescription>Saldo layanan: 1 Kredit membayar Rp1 biaya layanan, bukan dana yang dapat dicairkan.</CardDescription></CardHeader><CardContent><strong data-testid="credit-balance" className="break-words text-3xl tabular-nums">{BigInt(credits.balance_exact).toLocaleString("id-ID")} Kredit</strong>{BigInt(credits.balance_exact) < 0n && <p className="mt-3">Isi Kredit sebelum membuat pembayaran baru. Transaksi aktif tetap diproses.</p>}</CardContent></Card>
    <Tabs value={tab} onValueChange={value => { if (typeof value === "string") void navigate({ to: "/kredit", hash: value, resetScroll: false }) }}>
      <TabsList aria-label="Bagian Kredit" className="w-full flex-wrap"><TabsTrigger value="isi">Beli Kredit</TabsTrigger><TabsTrigger value="pembelian">Riwayat pembelian</TabsTrigger><TabsTrigger value="riwayat">Mutasi Kredit</TabsTrigger></TabsList>
      <CreditPurchases owner={user.id} initial={purchases} />
      <TabsContent value="riwayat" keepMounted className="data-[hidden]:hidden"><CreditHistory history={credits} /></TabsContent>
    </Tabs>
  </main>
}
