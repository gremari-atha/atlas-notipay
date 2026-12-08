import { createFileRoute, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { UnifiedAudit } from "@/components/admin-operations"
import { readAdmin } from "@/lib/admin"
import { queryStrings } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/audit")({
  validateSearch: search => queryStrings(search, ["action", "target", "cursor"]),
  loader: async () => { if (!await readAdmin()) throw redirect({ to: "/admin/masuk" }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Audit terpadu — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-5xl flex-col gap-6"><h1 className="section-heading">Audit terpadu</h1><p>Audit operasi yang telah diimplementasikan, tanpa menyalin ulang catatan historis atau menampilkan konfigurasi rahasia.</p><UnifiedAudit /></main>,
})
