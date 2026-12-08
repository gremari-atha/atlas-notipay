import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { MerchantManagement } from "@/components/merchant-management"
import { readMerchantManagement } from "@/lib/merchant"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/merchant")({
  validateSearch: (search): { q?: string; scope?: string; focus?: string } => ({ q: typeof search.q === "string" ? search.q.slice(0, 100) : "", scope: ["all", "active", "archived"].includes(String(search.scope)) ? String(search.scope) : "all", focus: typeof search.focus === "string" ? search.focus : "" }),
  beforeLoad: () => requireAccount("/dashboard"), loader: () => readMerchantManagement(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Kelola Merchant — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: MerchantPage,
})

function MerchantPage() {
  const { merchants } = Route.useLoaderData()
  const { q, scope, focus } = Route.useSearch()
  return <main id="main" className="page-section flex max-w-6xl flex-col gap-6">
    <header className="flex flex-col gap-2"><h1 className="section-heading">Merchant</h1><p className="text-sm text-muted-foreground">Kelola toko dan pengaturan penerimaan pembayaran.</p></header>
    <MerchantManagement initialMerchants={merchants} query={q} scope={scope} focus={focus} />
  </main>
}
