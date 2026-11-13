import { createFileRoute } from "@tanstack/react-router"
import { ResetPasswordForm } from "@/components/password-recovery"

export const Route = createFileRoute("/reset-password")({
  validateSearch: (search: Record<string, unknown>) => ({ token: typeof search.token === "string" && search.token.length <= 256 ? search.token : "" }),
  headers: () => ({ "Cache-Control": "private, no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Reset password — Atlas Notipay" }, { name: "referrer", content: "no-referrer" }, { name: "robots", content: "noindex, nofollow" }] }),
  component: ResetPassword,
})

function ResetPassword() {
  const { token } = Route.useSearch()
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Reset password Anda</h1>
    <p>Tautan berlaku 1 jam dan sekali pakai. Menyimpan password baru mencabut seluruh sesi lama; Anda perlu masuk kembali.</p>
    <ResetPasswordForm key={token} token={token} />
  </main>
}
