import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { MerchantManagement } from "@/components/merchant-management"
import { readMerchantManagement } from "@/lib/merchant"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/merchant")({
  beforeLoad: () => requireAccount("/dashboard"), loader: () => readMerchantManagement(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Kelola Merchant — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: MerchantPage,
})

function MerchantPage() {
  const { merchants, connections } = Route.useLoaderData()
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <nav aria-label="Pengelolaan"><div className="flex flex-wrap gap-4"><Link to="/dashboard">Dashboard</Link><Link to="/koneksi">Kelola koneksi</Link></div></nav>
    <h1 className="section-heading">Kelola Merchant</h1>
    <MerchantManagement initialMerchants={merchants} connections={connections} />
  </main>
}
