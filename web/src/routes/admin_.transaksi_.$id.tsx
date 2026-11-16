import { createFileRoute, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { AdminInspection } from "@/components/admin-operations"
import { readAdmin } from "@/lib/admin"
import { adminReturnTo } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/transaksi_/$id")({
  validateSearch: search => ({ returnTo: adminReturnTo(search.returnTo) }),
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Sumber transaksi — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-5xl flex-col gap-6"><h1 className="section-heading">Sumber transaksi</h1><AdminInspection id={Route.useParams().id} returnTo={Route.useSearch().returnTo} /></main>,
})
