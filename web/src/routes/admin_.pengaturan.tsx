import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AdminUnavailable } from "@/components/admin"
import { GlobalSettingsForm } from "@/components/global-settings"
import { readAdmin } from "@/lib/admin"
import { readAdminSettings } from "@/lib/global-settings"

export const Route = createFileRoute("/admin_/pengaturan")({
  loader: async () => {
    if (!await readAdmin()) throw redirect({ to: "/admin/masuk" })
    return readAdminSettings()
  },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pengaturan global — Admin" }, { name: "robots", content: "noindex, nofollow" }] }),
  errorComponent: AdminUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/admin" className="underline">Dashboard Admin</Link><h1 className="section-heading">Pengaturan global</h1><GlobalSettingsForm initial={Route.useLoaderData()} /></main>,
})
