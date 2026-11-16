import { createFileRoute, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { AdminCreditGrants } from "@/components/admin-credit-grant"
import { readAdmin } from "@/lib/admin"
import { queryStrings } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/kredit")({
  validateSearch: search => queryStrings(search, ["user_id", "returnTo"]),
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pemberian Kredit — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><h1 className="section-heading">Pemberian Kredit</h1><AdminCreditGrants key={Route.useSearch().user_id} initialUserID={Route.useSearch().user_id} returnTo={Route.useSearch().returnTo} /></main>,
})
