import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { MerchantEditorPage } from "@/components/merchant-editor-page"
import { readMerchantManagement } from "@/lib/merchant"
import { merchantReturnTo } from "@/lib/merchant-navigation"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/merchant_/baru")({
  validateSearch: search => ({ returnTo: merchantReturnTo(search.returnTo) }),
  beforeLoad: () => requireAccount("/dashboard"), loader: () => readMerchantManagement(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Tambah Merchant — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <MerchantEditorPage connections={Route.useLoaderData().connections} returnTo={Route.useSearch().returnTo} />,
})
