import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { WebhookRuns } from "@/components/admin-operations"
import { queryStrings } from "@/lib/admin-operations"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/webhook-gagal")({
  beforeLoad: () => requireAccount("/dashboard"),
  validateSearch: search => queryStrings(search, ["merchant_id", "window"]),
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Kegagalan webhook — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/notifikasi" className="underline">Inbox notifikasi</Link><h1 className="section-heading">Kegagalan webhook</h1><p>Pengiriman yang gagal final setelah jendela retry berakhir, bukan semua aktivitas webhook dan bukan kegagalan pembayaran. Daftar dikelompokkan berdasarkan jam deadline Merchant. Memperbaiki konfigurasi atau replay tidak menghapus kegagalan historis.</p><Link to="/merchant" className="underline">Perbaiki konfigurasi webhook</Link><WebhookRuns owner initial={new URLSearchParams(Route.useSearch()).toString()} /></main>,
})
