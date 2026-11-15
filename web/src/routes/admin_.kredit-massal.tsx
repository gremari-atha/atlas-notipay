import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { AdminCreditBatches } from "@/components/admin-credit-batch"
import { readAdmin } from "@/lib/admin"
import { queryStrings } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/kredit-massal")({
  validateSearch: search => queryStrings(search, ["batch_id"]),
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pemberian Kredit massal — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/admin" className="underline">Dashboard Admin</Link><h1 className="section-heading">Pemberian Kredit massal</h1><AdminCreditBatches key={Route.useSearch().batch_id} initialBatchID={Route.useSearch().batch_id} /></main>,
})
