import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { APIKeyManagement } from "@/components/api-key"
import { readAPIKeys } from "@/lib/api-key"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/api-key")({
  beforeLoad: () => requireAccount("/dashboard"), loader: () => readAPIKeys(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "API key — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: APIKeyPage,
})

function APIKeyPage() {
  const keys = Route.useLoaderData()
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <nav aria-label="Pengelolaan"><Link to="/dashboard">Dashboard</Link></nav>
    <h1 className="section-heading">API key</h1>
    <APIKeyManagement initialKeys={keys} />
  </main>
}
