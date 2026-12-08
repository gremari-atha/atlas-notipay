import { createFileRoute, redirect } from "@tanstack/react-router"
import { formatDateTime } from "@/lib/date-format"
import { AdminUnavailable } from "@/components/admin"
import { Button, buttonVariants } from "@/components/ui/button"
import { readAdmin } from "@/lib/admin"
import { restrictionLabels } from "@/lib/account-restriction"
import { PlatformOverview } from "@/components/admin-operations"
import { ArrowRight, Search } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"

export const Route = createFileRoute("/admin")({
  loader: async () => {
    const dashboard = await readAdmin()
    if (!dashboard) throw redirect({ to: "/admin/masuk" })
    return dashboard
  },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Dashboard Admin — Atlas Notipay" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: Dashboard,
})

const actions: Record<string, string> = { global_settings_updated: "Pengaturan global diubah", admin_totp_initialized: "Inisialisasi TOTP", admin_totp_reset: "Pemulihan TOTP", atlas_merchant_configured: "Konfigurasi Merchant Atlas", admin_credit_granted: "Pemberian Kredit Admin", admin_credit_adjusted: "Penyesuaian Kredit", admin_credit_batch_created: "Batch Pemberian Kredit dibuat", admin_credit_batch_recipient_granted: "Penerima batch diberi Kredit" }
const date = (value: string) => formatDateTime(value, true)

function Dashboard() {
  const dashboard = Route.useLoaderData()
  return <main id="main" className="page-section flex max-w-none flex-col gap-6">
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div><h1 className="section-heading">Dashboard Admin</h1><p className="page-description">Pantau platform dan tindak lanjuti masalah yang perlu perhatian.</p></div>
      <Button render={<a href="/admin/pengguna" />}><Search data-icon="inline-start" aria-hidden="true" />Temukan Pengguna</Button>
    </div>
    <PlatformOverview summary={dashboard.summary} />
    <Card role="region" aria-labelledby="audit-heading">
      <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-3"><CardTitle><h2 id="audit-heading">Aktivitas terbaru</h2></CardTitle><a href="/admin/audit" className={buttonVariants({ variant: "link" })}>Lihat semua audit<ArrowRight data-icon="inline-end" aria-hidden="true" /></a></CardHeader>
      <CardContent>{dashboard.audit.length === 0 ? <p className="text-sm text-muted-foreground">Belum ada aktivitas Admin.</p> : <ol className="flex flex-col divide-y">
        {dashboard.audit.slice(0, 3).map(event => <li key={event.id} className="flex flex-wrap items-center justify-between gap-2 py-3 text-sm first:pt-0 last:pb-0">
          <div className="flex flex-wrap items-center gap-2"><p>{actions[event.action] ?? restrictionLabels[event.action.replace(/^account_/, "") as keyof typeof restrictionLabels] ?? event.action}</p><Badge variant={event.result === "success" ? "success" : event.result === "unchanged" ? "secondary" : "destructive"}>{event.result === "success" ? "Berhasil" : event.result === "unchanged" ? "Tanpa perubahan" : "Gagal"}</Badge></div><time dateTime={event.occurred_at} className="text-xs text-muted-foreground">{date(event.occurred_at)}</time>
        </li>)}
      </ol>}</CardContent>
    </Card>
  </main>
}
