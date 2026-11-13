import { createFileRoute } from "@tanstack/react-router"
import { AdminLogin } from "@/components/admin"

export const Route = createFileRoute("/admin_/masuk")({
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Masuk Admin — Atlas Notipay" }, { name: "robots", content: "noindex, nofollow" }] }),
  component: () => <main id="main" className="page-section flex flex-col gap-6">
    <p className="eyebrow">RUANG ADMIN</p><h1 className="section-heading">Masuk Admin</h1>
    <p>Token environment dan TOTP membuka sesi Admin maksimal satu jam.</p>
    <AdminLogin />
  </main>,
})
