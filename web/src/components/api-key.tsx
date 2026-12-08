import { useState, type FormEvent } from "react"
import { useBlocker } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { apiKeyAction, type APIKey, type CreatedAPIKey } from "@/lib/api-key"
import { AuthError } from "@/lib/session"
import { ContextPanel } from "@/components/context-panel"
import { formatDateTime } from "@/lib/date-format"
import { RecordTable } from "@/components/record-table"

const date = formatDateTime
const unexpected = (error: unknown) => error instanceof AuthError ? error : new AuthError("unexpected_error", "Hasil belum dipastikan. Muat ulang daftar sebelum mencoba lagi; secret tidak dapat dibaca ulang.")

export function APIKeyManagement({ initialKeys }: { initialKeys: APIKey[] }) {
  const [keys, setKeys] = useState(initialKeys)
  const [created, setCreated] = useState<CreatedAPIKey | null>(null)
  const [revoking, setRevoking] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  const [message, setMessage] = useState("")
  const [creating, setCreating] = useState(false)
  const leaving = useBlocker({ shouldBlockFn: () => !!created, enableBeforeUnload: !!created, withResolver: true })
  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || created) return
    const form = event.currentTarget
    const name = String(new FormData(form).get("name") ?? "")
    setPending(true); setError(null); setMessage("")
    try {
      const result = await apiKeyAction<CreatedAPIKey>("", { name })
      const { secret: _secret, ...identity } = result
      setKeys(items => [...items, identity])
      setCreated(result)
      setCreating(false)
      form.reset()
    } catch (error) { setError(unexpected(error)) } finally { setPending(false) }
  }
  async function revoke(id: string) {
    if (pending) return
    setPending(true); setError(null); setMessage("")
    try {
      const result = await apiKeyAction<APIKey>(`/${id}/revoke`, {})
      setKeys(items => items.map(item => item.id === id ? result : item))
      if (created?.id === id) setCreated(null)
      setRevoking(null)
      setMessage("Akses API key dicabut. Identitas dan riwayat tetap disimpan.")
    } catch (error) { setError(unexpected(error)) } finally { setPending(false) }
  }
  return <>
    <AlertDialog open={leaving.status === "blocked"} onOpenChange={open => { if (!open) leaving.reset?.() }}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>API key sudah disimpan?</AlertDialogTitle><AlertDialogDescription>Meninggalkan halaman menghilangkan secret sekali tampil. Secret tidak dapat dibaca ulang; pilih Tetap di sini untuk menyimpannya dahulu.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel onClick={() => leaving.reset?.()}>Tetap di sini</AlertDialogCancel><AlertDialogAction onClick={() => leaving.proceed?.()}>Ya, tinggalkan halaman</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>
    {error && <Alert variant="destructive"><AlertTitle>API key belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
    <p role="status" aria-live="polite">{message}</p>
    {created && <Card>
      <CardHeader><CardTitle>Simpan API key sekarang</CardTitle><CardDescription>Hanya ditampilkan sekali. Setelah ditutup, meninggalkan halaman, atau reload, secret tidak dapat dibaca ulang.</CardDescription></CardHeader>
      <CardContent><Field>
        <FieldLabel htmlFor="new-api-key">API key baru</FieldLabel>
        <Input id="new-api-key" value={created.secret} readOnly autoComplete="off" spellCheck={false} aria-describedby="new-api-key-help" />
        <FieldDescription id="new-api-key-help">Simpan di secret manager server Anda. Jangan letakkan key di URL, kode frontend, atau log.</FieldDescription>
      </Field></CardContent>
      <CardFooter className="flex flex-wrap gap-3">
        <Button onClick={async () => {
          try { await navigator.clipboard.writeText(created.secret); setMessage("API key disalin. Simpan di tempat aman.") }
          catch { setMessage("Clipboard belum tersedia. Pilih dan salin nilai API key secara manual sebelum menutup tampilan.") }
        }}>Salin API key</Button>
        <Button variant="outline" onClick={() => { setCreated(null); setMessage("") }}>Saya sudah menyimpan</Button>
      </CardFooter>
    </Card>}
    <ContextPanel title="Buat key bernama" description="Akses integrasi server ke Merchant dan Kredit akun Anda." open={creating} onOpenChange={value => { if (!value || !created) setCreating(value) }}>
      <form id="api-key-form" onSubmit={create} noValidate autoComplete="off"><FieldGroup>
        {error && <Alert variant="destructive"><AlertTitle>API key belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
        <Field data-invalid={!!error?.fields.name} data-disabled={pending || !!created}>
          <FieldLabel htmlFor="api-key-name">Nama API key</FieldLabel>
          <Input id="api-key-name" name="name" required maxLength={100} disabled={pending || !!created} aria-invalid={!!error?.fields.name} aria-describedby={error?.fields.name ? "api-key-name-error" : "api-key-name-help"} />
          <FieldDescription id="api-key-name-help">Contoh: Production atau Staging. Simpan key baru sebelum membuat berikutnya.</FieldDescription>
          {error?.fields.name && <FieldError id="api-key-name-error">{error.fields.name}</FieldError>}
        </Field>
        <Button type="submit" disabled={pending || !!created}>{pending ? "Memproses…" : "Buat API key"}</Button>
      </FieldGroup></form>
    </ContextPanel>
    {keys.length === 0 ? <Empty className="border"><EmptyHeader><EmptyTitle>Belum ada API key</EmptyTitle><EmptyDescription>Buka Buat key bernama untuk integrasi server Anda.</EmptyDescription></EmptyHeader></Empty> : <RecordTable label="Daftar API key" columns={["Nama / prefix", "Status", "Dibuat", "Aksi"]} rows={keys.map(key => ({ id: key.id, cells: [
      <div><h2 className="font-medium">{key.name}</h2><p>{key.prefix}</p></div>, <div><Badge variant="secondary">{key.revoked_at ? "Dicabut" : "Aktif"}</Badge>{key.revoked_at && <p>Dicabut: {date(key.revoked_at)}</p>}</div>, <time dateTime={key.created_at}>{date(key.created_at)}</time>,
      <div className="flex min-w-0 flex-col gap-3"><ContextPanel title={`Identitas key ${key.name}`}><p className="break-all">ID: {key.id}</p></ContextPanel>
      {!key.revoked_at && <AlertDialog open={revoking === key.id} onOpenChange={open => { if (!pending) { setError(null); setRevoking(open ? key.id : null) } }}>
        <AlertDialogTrigger render={<Button variant="outline" disabled={pending} aria-label={`Cabut ${key.name}`} />}>Cabut akses</AlertDialogTrigger>
        <AlertDialogContent>
          <AlertDialogHeader><AlertDialogTitle>Cabut akses {key.name}?</AlertDialogTitle><AlertDialogDescription>Key berhenti mengautentikasi request berikutnya. Tindakan ini tidak dapat dibatalkan; identitas dan riwayat tetap dipertahankan.</AlertDialogDescription></AlertDialogHeader>
          {error && <Alert variant="destructive"><AlertTitle>Pencabutan belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
          <AlertDialogFooter><AlertDialogCancel disabled={pending}>Batal</AlertDialogCancel><AlertDialogAction variant="destructive" disabled={pending} onClick={() => revoke(key.id)}>Ya, cabut akses</AlertDialogAction></AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>}</div>,
    ] }))} />}
    <ContextPanel title="Panduan API integrasi v1"><p className="text-sm text-muted-foreground">Semua key mempunyai akses yang sama, tanpa akses Admin.</p><p className="text-sm">
      Gunakan header <code>Authorization: Bearer &lt;API_KEY&gt;</code> melalui HTTPS untuk <code>GET /api/v1/merchants</code> dan <code>GET /api/v1/credit-balance</code>. Saldo dapat negatif. Key tidak menggantikan sesi dashboard. Jika respons pembuatan terputus, muat ulang daftar, cabut key yang belum pasti, lalu buat key baru.
    </p></ContextPanel>
  </>
}
