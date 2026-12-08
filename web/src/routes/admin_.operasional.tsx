import { createFileRoute, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { Operations } from "@/components/admin-operations"
import { readAdmin } from "@/lib/admin"
import { queryStrings } from "@/lib/admin-operations"

export const Route = createFileRoute("/admin_/operasional")({
  validateSearch: search => queryStrings(search, ["area", "webhook_status", "webhook_payment_id", "webhook_event_id", "webhook_cursor", "connection_status", "connection_q", "connection_cursor", "batch_status", "batch_cursor", "job_kind", "job_status", "job_cursor"]),
  loader: async () => { const dashboard = await readAdmin(); if (!dashboard) throw redirect({ to: "/admin/masuk" }); return dashboard.summary },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Operasional — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-5xl flex-col gap-6"><h1 className="section-heading">Operasional</h1><Operations summary={Route.useLoaderData()} filters={Route.useSearch()} /></main>,
})
