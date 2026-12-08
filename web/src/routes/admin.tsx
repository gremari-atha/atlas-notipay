import { createFileRoute, redirect } from "@tanstack/react-router"
import { formatDateTime } from "@/lib/date-format"
import { AdminUnavailable } from "@/components/admin"
import { Button } from "@/components/ui/button"
import { readAdmin } from "@/lib/admin"
import { restrictionLabels } from "@/lib/account-restriction"
import { PlatformOverview } from "@/components/admin-operations"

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
  return <main id="main" className="page-section flex flex-col gap-6">
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div className="flex flex-col gap-3"><p className="eyebrow">RUANG ADMIN</p><h1 className="section-heading">Dashboard Admin</h1><p>Pantau platform dan tindak lanjuti masalah yang perlu perhatian.</p></div>
      <Button render={<a href="/admin/pengguna" />}>Temukan Pengguna</Button>
    </div>
    <PlatformOverview summary={dashboard.summary} />
    <section aria-labelledby="audit-heading" className="flex flex-col gap-4 rounded-xl border bg-card p-4">
      <div className="flex flex-wrap items-center justify-between gap-3"><h2 id="audit-heading" className="font-heading text-xl font-semibold">Aktivitas terbaru</h2><a href="/admin/audit" className="underline">Lihat semua audit</a></div>
      {dashboard.audit.length === 0 ? <p>Belum ada aktivitas Admin.</p> : <ol className="flex flex-col gap-3">
        {dashboard.audit.slice(0, 3).map(event => <li key={event.id} className="flex flex-wrap justify-between gap-2 text-sm">
          <p>{actions[event.action] ?? restrictionLabels[event.action.replace(/^account_/, "") as keyof typeof restrictionLabels] ?? event.action} · {event.result === "success" ? "Berhasil" : event.result === "unchanged" ? "Tanpa perubahan" : "Gagal"}</p><time dateTime={event.occurred_at} className="text-muted-foreground">{date(event.occurred_at)}</time>
        </li>)}
      </ol>}
    </section>
  </main>
}
