import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { CreditAdjustments } from "@/components/credit-adjustment"
import { readAdmin } from "@/lib/admin"

export const Route = createFileRoute("/admin_/penyesuaian-kredit")({
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Penyesuaian Kredit — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/admin" className="underline">Dashboard Admin</Link><h1 className="section-heading">Penyesuaian Kredit</h1><CreditAdjustments /></main>,
})
