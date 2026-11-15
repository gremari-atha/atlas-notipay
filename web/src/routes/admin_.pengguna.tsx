import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AccountRestrictions } from "@/components/account-restriction"
import { AdminUnavailable } from "@/components/admin"
import { readAdmin } from "@/lib/admin"
import { queryStrings } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/pengguna")({
  validateSearch: search => queryStrings(search, ["user_id"]),
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pengguna dan pembatasan akun — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/admin" className="underline">Dashboard Admin</Link><h1 className="section-heading">Pengguna dan pembatasan akun</h1><AccountRestrictions key={Route.useSearch().user_id} initialUserID={Route.useSearch().user_id} /></main>,
})
