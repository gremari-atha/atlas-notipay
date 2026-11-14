import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { NotificationInbox } from "@/components/notification"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/notifikasi")({
  beforeLoad: () => requireAccount("/dashboard"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Notifikasi — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <nav aria-label="Pengelolaan"><Link to="/dashboard">Dashboard</Link></nav>
    <h1 className="section-heading">Notifikasi</h1>
    <p>Inbox operasional akun Anda. Diperbarui setiap 30 detik saat tab terlihat, dan segera saat kembali ke tab. Membaca inbox tidak menghubungi provider.</p>
    <NotificationInbox />
  </main>,
})
