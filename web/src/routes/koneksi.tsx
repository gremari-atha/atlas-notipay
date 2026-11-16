import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { ConnectionManagement } from "@/components/merchant-management"
import { readMerchantManagement } from "@/lib/merchant"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/koneksi")({
  beforeLoad: () => requireAccount("/dashboard"), loader: () => readMerchantManagement(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Koneksi provider — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: ConnectionPage,
})

function ConnectionPage() {
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <h1 className="section-heading">Koneksi provider</h1>
    <p>Merchant dengan akun provider yang sama berbagi koneksi dan pekerjaan polling. Tanpa transaksi aktif tidak ada pengecekan provider. Membuka halaman ini tidak menguji akses.</p>
    <ConnectionManagement initialConnections={Route.useLoaderData().connections} />
  </main>
}
