import { createFileRoute, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { AdminNavigation, AdminTransactions } from "@/components/admin-operations"
import { readAdmin } from "@/lib/admin"
import { queryStrings } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/transaksi")({
  validateSearch: search => queryStrings(search, ["q", "kind", "status", "user_id", "connection_id"]),
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Penyelidikan transaksi — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-5xl flex-col gap-6"><AdminNavigation /><h1 className="section-heading">Penyelidikan transaksi</h1><p>Pembayaran pelanggan dan pembelian Kredit tetap memiliki jenis dan riwayat terpisah.</p><AdminTransactions initial={new URLSearchParams(Route.useSearch()).toString()} /></main>,
})
