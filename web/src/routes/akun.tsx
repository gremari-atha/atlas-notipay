import { createFileRoute, Link, redirect } from "@tanstack/react-router"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { RequestPasswordReset } from "@/components/password-recovery"
import { readSession } from "@/lib/session"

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
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <p className="eyebrow">IDENTITAS AKUN</p><h1 className="section-heading">Akun Anda</h1>
    <dl className="flex max-w-full flex-col gap-4">
      <div><dt className="text-sm text-muted-foreground">Email</dt><dd className="break-all">{user.email}</dd></div>
      <div><dt className="text-sm text-muted-foreground">Metode login</dt><dd>{user.login_method === "password" ? "Email dan password" : "Google"}</dd></div>
    </dl>
    {user.login_method === "password" ? <>
      <h2 className="font-heading text-xl font-semibold">Pengelolaan password</h2>
      <p>Untuk mengganti password, kirim tautan sekali pakai ke email akun Anda. Tautan berlaku 1 jam. Reset berhasil mengeluarkan seluruh sesi lama, termasuk browser ini.</p>
      <RequestPasswordReset email={user.email} />
    </> : <p>Akun ini masuk melalui Google. Kelola keamanan akun melalui Google; Atlas tidak menambahkan password ke akun ini.</p>}
    <Link to={user.next_path} className="underline">Kembali ke aktivitas akun</Link>
    {!user.onboarding_complete && <LogoutButton />}
  </main>
}
