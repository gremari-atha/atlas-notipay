import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { AdminCreditGrants } from "@/components/admin-credit-grant"
import { readAdmin } from "@/lib/admin"

export const Route = createFileRoute("/admin_/kredit")({
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pemberian Kredit — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/admin" className="underline">Dashboard Admin</Link><h1 className="section-heading">Pemberian Kredit</h1><AdminCreditGrants /></main>,
})
