import { createFileRoute, redirect } from "@tanstack/react-router"
import { AccountUnavailable, AuthForm } from "@/components/account"
import { readSession } from "@/lib/session"

export const Route = createFileRoute("/masuk")({
  beforeLoad: async () => { const user = await readSession(); if (user) throw redirect({ href: user.next_path }) },
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Masuk — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <p className="eyebrow">AKUN ATLAS</p><h1 className="section-heading">Masuk ke Atlas Notipay</h1>
    <AuthForm />
  </main>,
})
