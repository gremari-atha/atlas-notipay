import { useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { adminAction } from "@/lib/admin"

export function AdminLogin() {
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const values = new FormData(form)
    setPending(true)
    setError("")
    try {
      await adminAction("login", { token: values.get("token"), code: values.get("code") })
      form.reset()
      window.location.assign("/admin")
    } catch (error) {
      setError(error instanceof Error ? error.message : "Login belum berhasil. Coba lagi dengan kode TOTP baru.")
      setPending(false)
    }
  }
  return <form onSubmit={submit} className="w-full max-w-md">
    <FieldGroup>
      {error && <Alert variant="destructive"><AlertTitle>Belum berhasil masuk</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
      <Field data-invalid={!!error}>
        <FieldLabel htmlFor="admin-token">Token Admin</FieldLabel>
        <Input id="admin-token" name="token" type="password" autoComplete="off" required maxLength={4096} aria-invalid={!!error} />
      </Field>
      <Field data-invalid={!!error}>
        <FieldLabel htmlFor="admin-code">Kode TOTP</FieldLabel>
        <Input id="admin-code" name="code" inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{6}" minLength={6} maxLength={6} required aria-invalid={!!error} aria-describedby="admin-code-help" />
        <FieldDescription id="admin-code-help">Enam digit dari authenticator. Kode yang sudah dipakai tidak dapat digunakan kembali.</FieldDescription>
      </Field>
      <Button type="submit" disabled={pending}>{pending ? "Memproses…" : "Masuk Admin"}</Button>
      <p className="text-sm text-muted-foreground">Kedua faktor wajib. Jika TOTP belum disiapkan atau perangkat hilang, gunakan CLI melalui akses server. Tidak ada jalur login tanpa TOTP.</p>
    </FieldGroup>
  </form>
}

export function AdminLogout() {
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  return <div className="flex flex-col items-start gap-3">
    {error && <Alert variant="destructive"><AlertTitle>Belum keluar</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    <Button variant="outline" disabled={pending} onClick={async () => {
      setPending(true)
      try { await adminAction("logout"); window.location.assign("/admin/masuk") }
      catch { setError("Logout belum berhasil. Coba lagi agar sesi dicabut di server."); setPending(false) }
    }}>{pending ? "Memproses…" : "Keluar Admin"}</Button>
  </div>
}

export function AdminUnavailable() {
  return <main id="main" className="page-section flex max-w-3xl flex-col items-start gap-6">
    <h1 className="section-heading">Akses Admin belum tersedia</h1>
    <p>Layanan sedang terganggu. Dashboard tidak dibuka tanpa pemeriksaan sesi oleh backend.</p>
    <a href="" className="underline">Coba muat ulang</a><AdminLogout />
  </main>
}
