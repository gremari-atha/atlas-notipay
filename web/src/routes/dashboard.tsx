import { createFileRoute } from "@tanstack/react-router"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/dashboard")({
  beforeLoad: () => requireAccount("/dashboard"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Dashboard — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6"><h1 className="section-heading">Dashboard</h1><p>Permukaan dashboard akan dilengkapi setelah konfigurasi Merchant tersedia.</p><LogoutButton /></main>,
})
