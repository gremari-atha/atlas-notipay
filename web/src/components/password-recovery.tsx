import { useState, type FormEvent } from "react"
import { Link } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { accountAction, AuthError } from "@/lib/session"

export function RequestPasswordReset({ email }: { email?: string }) {
  const [error, setError] = useState<AuthError | null>(null)
  const [sent, setSent] = useState(false)
  const [pending, setPending] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const values = new FormData(event.currentTarget)
    setPending(true)
    setError(null)
    setSent(false)
    try {
      await accountAction("forgot-password", { email: email ?? values.get("email") })
      setSent(true)
    } catch (error) {
      setError(error instanceof AuthError ? error : new AuthError("unexpected_error", "Email reset belum berhasil dikirim. Coba lagi."))
    } finally { setPending(false) }
  }
  return <form onSubmit={submit} noValidate className="w-full max-w-md">
    <FieldGroup>
      {error && <Alert variant="destructive"><AlertTitle>Permintaan belum berhasil</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
      {sent && <Alert><AlertTitle>Periksa email Anda</AlertTitle><AlertDescription>Jika email terdaftar dengan password, tautan reset telah dikirim melalui layanan email. Periksa inbox dan spam. Tautan berlaku 1 jam dan hanya sekali pakai.</AlertDescription></Alert>}
      {!email && <Field data-invalid={!!error?.fields.email}>
        <FieldLabel htmlFor="recovery-email">Email</FieldLabel>
        <Input id="recovery-email" name="email" type="email" autoComplete="email" required maxLength={254} aria-invalid={!!error?.fields.email} aria-describedby={error?.fields.email ? "recovery-email-error" : undefined} />
        {error?.fields.email && <FieldError id="recovery-email-error">{error.fields.email}</FieldError>}
      </Field>}
      <Button type="submit" disabled={pending}>{pending ? "Mengirim…" : "Kirim tautan reset"}</Button>
    </FieldGroup>
  </form>
}

export function ResetPasswordForm({ token }: { token: string }) {
  const [error, setError] = useState<AuthError | null>(null)
  const [complete, setComplete] = useState(false)
  const [pending, setPending] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const values = new FormData(form)
    setPending(true)
    setError(null)
    try {
      await accountAction("reset-password", { token, password: values.get("password") })
      form.reset()
      setComplete(true)
    } catch (error) {
      setError(error instanceof AuthError ? error : new AuthError("unexpected_error", "Reset belum berhasil. Coba masuk dengan password baru atau minta tautan baru."))
    } finally { setPending(false) }
  }
  if (complete) return <>
    <Alert><AlertTitle>Password berhasil diganti</AlertTitle><AlertDescription>Seluruh sesi lama telah dicabut. Masuk kembali dengan password baru Anda.</AlertDescription></Alert>
    <Link to="/masuk" className="underline">Masuk kembali</Link>
  </>
  return <form onSubmit={submit} noValidate className="w-full max-w-md">
    <FieldGroup>
      {(error || !token) && <Alert variant="destructive"><AlertTitle>Password belum diganti</AlertTitle><AlertDescription>{error?.message ?? "Tautan reset tidak valid. Minta tautan baru."}</AlertDescription></Alert>}
      <Field data-invalid={!!error?.fields.password} data-disabled={pending || !token}>
        <FieldLabel htmlFor="new-password">Password baru</FieldLabel>
        <Input id="new-password" name="password" type="password" autoComplete="new-password" required disabled={pending || !token} aria-invalid={!!error?.fields.password} aria-describedby={`new-password-help${error?.fields.password ? " new-password-error" : ""}`} />
        <FieldDescription id="new-password-help">Minimal 12 karakter, maksimal 1.024 byte. Gunakan password unik.</FieldDescription>
        {error?.fields.password && <FieldError id="new-password-error">{error.fields.password}</FieldError>}
      </Field>
      <Button type="submit" disabled={pending || !token}>{pending ? "Menyimpan…" : "Simpan password baru"}</Button>
      <Link to="/lupa-password" className="underline">Minta tautan baru</Link>
      <Link to="/masuk" className="underline">Kembali ke halaman masuk</Link>
      <p className="text-sm text-muted-foreground">Koneksi terputus setelah menyimpan? Coba masuk dengan password baru. Jika belum berhasil dan tautan tidak bisa dipakai, minta tautan baru.</p>
    </FieldGroup>
  </form>
}
