import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { AtlasMerchantForm } from "@/components/atlas-merchant"
import { readAdmin, readAtlasMerchant } from "@/lib/admin"

export const Route = createFileRoute("/admin_/merchant-atlas")({
  loader: async () => {
    if (!await readAdmin()) throw redirect({ to: "/admin/masuk" })
    return readAtlasMerchant()
  },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Merchant Atlas — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/admin" className="underline">Dashboard Admin</Link><h1 className="section-heading">Konfigurasi Merchant Atlas</h1><AtlasMerchantForm initial={Route.useLoaderData()} /></main>,
})
