import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { MerchantEditorPage } from "@/components/merchant-editor-page"
import { readMerchantManagement } from "@/lib/merchant"
import { merchantReturnTo } from "@/lib/merchant-navigation"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/merchant_/$id/edit")({
  validateSearch: search => ({ returnTo: merchantReturnTo(search.returnTo) }),
  beforeLoad: () => requireAccount("/dashboard"), loader: () => readMerchantManagement(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Edit Merchant — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: EditPage,
})
function EditPage() {
  const { merchants, connections } = Route.useLoaderData()
  const { id } = Route.useParams()
  const { returnTo } = Route.useSearch()
  const merchant = merchants.find(item => item.id === id)
  if (!merchant) return <main id="main" className="page-section flex flex-col gap-4"><h1 className="section-heading">Merchant tidak ditemukan</h1><p>Merchant tidak tersedia atau bukan milik akun Anda.</p><a href="/merchant" className="underline">Kembali ke Merchant</a></main>
  return <MerchantEditorPage merchant={merchant} connections={connections} returnTo={returnTo} />
}
