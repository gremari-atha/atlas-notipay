import { useState, type FormEvent } from "react"
import { Link } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { accountAction, AuthError } from "@/lib/session"

export function AuthForm({ registering = false }: { registering?: boolean }) {
  const [error, setError] = useState<AuthError | null>(null)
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

export function AccountUnavailable() {
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Akses akun belum tersedia</h1>
    <p>Layanan sedang terganggu atau akses akun dibatasi. Coba lagi atau hubungi Atlas. Dashboard tidak dibuka tanpa pemeriksaan server.</p>
    <a href="" className="underline">Coba muat ulang</a><LogoutButton />
  </main>
}
