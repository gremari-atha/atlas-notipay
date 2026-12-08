import { useNavigate, useRouter } from "@tanstack/react-router"
import { MerchantForm } from "@/components/merchant-management"
import { Button } from "@/components/ui/button"
import type { Merchant, ProviderConnection } from "@/lib/merchant"
import { merchantReturnTo } from "@/lib/merchant-navigation"

export function MerchantEditorPage({ merchant, connections, returnTo }: { merchant?: Merchant; connections: ProviderConnection[]; returnTo?: string }) {
  const router = useRouter()
  const navigate = useNavigate()
  const destination = merchantReturnTo(returnTo)
  async function back(saved?: Merchant) {
    await router.invalidate()
    const query = new URL(destination, "https://internal.invalid").searchParams
    await navigate({ to: "/merchant", search: { q: query.get("q") ?? "", scope: query.get("scope") ?? "all", focus: saved?.id ?? merchant?.id ?? "" } })
  }
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <Button variant="ghost" className="self-start" onClick={() => void back()}>Kembali ke Merchant</Button>
    <header className="flex flex-col gap-2"><h1 className="section-heading">{merchant ? "Edit Merchant" : "Tambah Merchant"}</h1><p className="text-sm text-muted-foreground">{merchant?.name ?? "Siapkan identitas toko dan penerimaan pembayaran."}</p></header>
    <MerchantForm key={merchant?.id ?? "new"} merchant={merchant} connections={connections} onCancel={() => back()} onSaved={saved => { void back(saved) }} />
  </main>
}
