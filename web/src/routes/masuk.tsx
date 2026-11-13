import { createFileRoute, redirect } from "@tanstack/react-router"
import { AccountUnavailable, AuthForm } from "@/components/account"
import { readSession } from "@/lib/session"

export const Route = createFileRoute("/masuk")({
  validateSearch: (search: Record<string, unknown>): { google_error?: string } => ({ google_error: typeof search.google_error === "string" && search.google_error.length <= 64 ? search.google_error : undefined }),
  beforeLoad: async ({ search }) => { if (search.google_error) return; const user = await readSession(); if (user) throw redirect({ href: user.next_path }) },
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Masuk — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Login,
})

function Login() {
  const { google_error } = Route.useSearch()
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <p className="eyebrow">AKUN ATLAS</p><h1 className="section-heading">Masuk ke Atlas Notipay</h1>
    <AuthForm googleError={google_error} />
  </main>
}
