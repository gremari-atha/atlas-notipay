import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { RequestPasswordReset } from "@/components/password-recovery"
import { readSession } from "@/lib/session"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

export const Route = createFileRoute("/akun")({
  beforeLoad: async () => {
    const user = await readSession()
    if (!user) throw redirect({ to: "/masuk" })
    return { user }
  },
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Akun — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: AccountPage,
})

function AccountPage() {
  const { user } = Route.useRouteContext()
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <p className="eyebrow">IDENTITAS AKUN</p><h1 className="section-heading">Akun Anda</h1>
    <Card><CardHeader><CardTitle>Identitas akun</CardTitle></CardHeader><CardContent><dl className="flex max-w-full flex-col gap-4">
      <div><dt className="text-sm text-muted-foreground">Email</dt><dd className="break-all">{user.email}</dd></div>
      <div><dt className="text-sm text-muted-foreground">Metode login</dt><dd>{user.login_method === "password" ? "Email dan password" : "Google"}</dd></div>
    </dl></CardContent></Card>
    {user.login_method === "password" ? <Card><CardHeader><CardTitle><h2>Pengelolaan password</h2></CardTitle><CardDescription>Tautan reset berlaku 1 jam. Reset berhasil mengeluarkan seluruh sesi lama, termasuk browser ini.</CardDescription></CardHeader><CardContent><RequestPasswordReset email={user.email} /></CardContent></Card> : <Card><CardHeader><CardTitle>Keamanan Google</CardTitle></CardHeader><CardContent><p>Kelola keamanan akun melalui Google. Akun ini tidak memakai password Atlas.</p></CardContent></Card>}
    <Link to={user.next_path} className="underline">Kembali ke aktivitas akun</Link>
    {!user.onboarding_complete && <LogoutButton />}
  </main>
}
