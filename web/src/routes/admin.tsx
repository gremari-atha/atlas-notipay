import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AdminLogout, AdminUnavailable } from "@/components/admin"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { readAdmin } from "@/lib/admin"
import { restrictionLabels } from "@/lib/account-restriction"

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
const date = (value: string) => new Date(value).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" }) + " WIB"

function Dashboard() {
  const dashboard = Route.useLoaderData()
  return <main id="main" className="page-section flex flex-col gap-6">
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div className="flex flex-col gap-3"><p className="eyebrow">RUANG ADMIN</p><h1 className="section-heading">Dashboard Admin</h1><p>Satu Admin penuh.</p><Link to="/admin/merchant-atlas" className="underline">Konfigurasi Merchant Atlas</Link><Link to="/admin/kredit" className="underline">Pemberian Kredit</Link><Link to="/admin/kredit-massal" className="underline">Pemberian Kredit massal</Link></div>
      <AdminLogout />
    </div>
    <Link to="/admin/penyesuaian-kredit" className="underline">Penyesuaian Kredit</Link>
    <Link to="/admin/pengguna" className="underline">Pengguna dan pembatasan akun</Link>
    <Link to="/admin/pengaturan" className="underline">Pengaturan global</Link>
    <Card>
      <CardHeader><CardTitle>Keadaan autentikasi</CardTitle><CardDescription>Token tidak dikirim ulang pada operasi dashboard. Sesi tidak diperpanjang oleh aktivitas.</CardDescription></CardHeader>
      <CardContent className="flex flex-col items-start gap-4">
        <Badge variant="secondary">Sesi Admin aktif</Badge>
        <dl className="grid gap-4 sm:grid-cols-2">
          <div><dt className="text-muted-foreground">Metode login</dt><dd>Token environment + TOTP</dd></div>
          <div><dt className="text-muted-foreground">TOTP</dt><dd>Sudah diinisialisasi</dd></div>
          <div><dt className="text-muted-foreground">Sesi berakhir (maksimal 1 jam)</dt><dd><time dateTime={dashboard.expires_at}>{date(dashboard.expires_at)}</time></dd></div>
          <div><dt className="text-muted-foreground">Generasi autentikasi</dt><dd>{dashboard.generation}</dd></div>
        </dl>
      </CardContent>
    </Card>
    <section aria-labelledby="audit-heading" className="flex flex-col gap-4">
      <h2 id="audit-heading" className="font-heading text-xl font-semibold">Audit Admin</h2>
      <p className="text-sm text-muted-foreground">Hingga 100 perubahan terbaru. Token dan secret TOTP tidak ditampilkan atau dicatat dalam audit.</p>
      <ol className="flex flex-col gap-4">
        {dashboard.audit.map(event => <li key={event.id}><Card>
          <CardHeader><CardTitle>{actions[event.action] ?? restrictionLabels[event.action.replace(/^account_/, "") as keyof typeof restrictionLabels] ?? event.action}</CardTitle><CardDescription><time dateTime={event.occurred_at}>{date(event.occurred_at)}</time></CardDescription></CardHeader>
          <CardContent className="flex flex-col gap-3">
            <dl className="grid gap-3 text-sm sm:grid-cols-3">
              <div><dt className="text-muted-foreground">Actor</dt><dd>{event.actor === "server_operator" ? "Operator server" : event.actor}</dd></div>
              <div><dt className="text-muted-foreground">Sasaran</dt><dd>{event.target}</dd></div>
              <div><dt className="text-muted-foreground">Hasil</dt><dd>{event.result === "success" ? "Berhasil" : event.result === "unchanged" ? "Tanpa perubahan" : "Gagal"}</dd></div>
            </dl>
            <p>{event.reason || "Tidak ada alasan tambahan."}</p>
          </CardContent>
        </Card></li>)}
      </ol>
    </section>
  </main>
}
