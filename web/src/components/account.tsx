import { useState, type FormEvent } from "react"
import { Link, useLocation } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { accountAction, AuthError } from "@/lib/session"
import { isUserPath } from "@/lib/navigation"
import { useNavigationSession } from "@/components/session-navigation"

const googleErrors = new Map([
  ["google_unconfigured", "Login Google belum dikonfigurasi. Gunakan metode akun Anda atau hubungi Atlas."],
  ["google_callback_invalid", "Login Google tidak valid atau kedaluwarsa. Mulai kembali dari tombol Google."],
  ["google_cancelled", "Login Google dibatalkan atau ditolak. Anda dapat mencoba lagi."],
  ["google_login_failed", "Google belum berhasil mengautentikasi akun. Silakan coba lagi."],
  ["google_email_unverified", "Email Google belum terverifikasi. Verifikasi email di Google sebelum mencoba lagi."],
  ["google_identity_conflict", "Identitas Google tidak cocok dengan email akun yang tersimpan. Hubungi Atlas."],
  ["login_method_mismatch", "Email ini menggunakan metode login email dan password. Masuk dengan password Anda."],
  ["account_frozen", "Akses akun dibekukan. Hubungi Atlas."],
])

export function AuthForm({ registering = false, googleError }: { registering?: boolean; googleError?: string }) {
  const [error, setError] = useState<AuthError | null>(() => googleError ? new AuthError(googleError, googleErrors.get(googleError) ?? "Login Google belum berhasil. Silakan coba lagi.") : null)
  const [pending, setPending] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const values = new FormData(event.currentTarget)
    setPending(true)
    setError(null)
    try {
      const user = await accountAction(registering ? "register" : "login", { email: values.get("email"), password: values.get("password") })
      window.location.assign(user.next_path)
    } catch (error) {
      setError(error instanceof AuthError ? error : new AuthError("unexpected_error", "Layanan akun belum tersedia. Silakan coba lagi."))
      setPending(false)
    }
  }
  return <form onSubmit={submit} noValidate className="w-full max-w-md">
    <FieldGroup>
      {error && <Alert variant="destructive"><AlertTitle>Belum berhasil</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      <Button type="button" variant="outline" disabled={pending} onClick={async () => {
        setPending(true)
        setError(null)
        try {
          const result = await accountAction<{ authorization_url: string }>("google/start")
          window.location.assign(result.authorization_url)
        } catch (error) {
          setError(error instanceof AuthError ? error : new AuthError("google_login_failed", "Login Google belum berhasil. Silakan coba lagi."))
          setPending(false)
        }
      }}>Lanjutkan dengan Google</Button>
      <p className="text-sm text-muted-foreground">Atau gunakan email dan password. Gunakan metode yang sama seperti saat mendaftar.</p>
      <Field data-invalid={!!error?.fields.email}>
        <FieldLabel htmlFor="email">Email</FieldLabel>
        <Input id="email" name="email" type="email" autoComplete="email" required maxLength={254} aria-invalid={!!error?.fields.email} aria-describedby={error?.fields.email ? "email-error" : undefined} />
        {error?.fields.email && <FieldError id="email-error">{error.fields.email}</FieldError>}
      </Field>
      <Field data-invalid={!!error?.fields.password}>
        <FieldLabel htmlFor="password">Password</FieldLabel>
        <Input id="password" name="password" type="password" autoComplete={registering ? "new-password" : "current-password"} required aria-invalid={!!error?.fields.password} aria-describedby={error?.fields.password ? "password-error" : registering ? "password-help" : undefined} />
        {registering && <FieldDescription id="password-help">Minimal 12 karakter, maksimal 1.024 byte. Gunakan password unik.</FieldDescription>}
        {error?.fields.password && <FieldError id="password-error">{error.fields.password}</FieldError>}
      </Field>
      <Button type="submit" disabled={pending}>{pending ? "Memproses…" : registering ? "Buat akun" : "Masuk"}</Button>
      {!registering && <Link to="/lupa-password" className="underline">Lupa password?</Link>}
      {registering ? <p className="text-sm">Sudah punya akun? <Link to="/masuk" className="underline">Masuk</Link></p> : <p className="text-sm">Belum punya akun? <Link to="/mulai" className="underline">Buat akun</Link></p>}
      {error?.code === "email_send_failed" && <Link to="/verifikasi-email" className="underline">Buka halaman kirim ulang verifikasi</Link>}
      {registering && <p className="text-sm text-muted-foreground">Dengan mendaftar Anda menyetujui <Link to="/syarat" className="underline">syarat layanan</Link> dan <Link to="/privasi" className="underline">kebijakan privasi</Link>. Bonus 1.000 Kredit diberikan satu kali setelah email terverifikasi, bukan saldo yang dapat dicairkan.</p>}
    </FieldGroup>
  </form>
}

export function LogoutButton() {
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  return <div className="flex flex-col items-start gap-3">
    {error && <Alert variant="destructive"><AlertTitle>Belum keluar</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button variant="outline" disabled={pending} onClick={async () => {
      setPending(true)
      try { await accountAction("logout"); window.location.assign("/masuk") }
      catch { setError("Logout belum berhasil. Coba lagi agar sesi dicabut di server."); setPending(false) }
    }}>{pending ? "Memproses…" : "Keluar"}</Button>
  </div>
}

export function AccountUnavailable({ showLogout = true }: { showLogout?: boolean }) {
  const pathname = useLocation({ select: location => location.pathname })
  const { setupAccount } = useNavigationSession()
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Akses akun belum tersedia</h1>
    <p>Layanan sedang terganggu atau akses akun dibatasi. Coba lagi atau hubungi Atlas. Dashboard tidak dibuka tanpa pemeriksaan server.</p>
    <a href="" className="underline">Coba muat ulang</a>{showLogout && (!isUserPath(pathname) || setupAccount) && <LogoutButton />}
  </main>
}
