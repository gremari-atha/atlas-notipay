import { useEffect, useRef, useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { grantRequest, type Grant, type GrantInput, type UserDetail, type UserPage } from "@/lib/admin-credit-grant"
import { AuthError } from "@/lib/session"

const storageKey = "atlas-admin-credit-grant-intent"
type Draft = { key: string; input: GrantInput; email: string; resultID?: string }
const emptyValues = { amount: "", reason: "", title: "", body: "" }
const number = (value: number | string) => (typeof value === "string" ? BigInt(value) : value).toLocaleString("id-ID")
function remember(draft: Draft | null) {
  try { if (draft) sessionStorage.setItem(storageKey, JSON.stringify(draft)); else sessionStorage.removeItem(storageKey) }
  catch { /* Keep the same in-memory intent if browser storage is unavailable. */ }
}

export function AdminCreditGrants() {
  const [query, setQuery] = useState("")
  const [searched, setSearched] = useState("")
  const [page, setPage] = useState<UserPage | null>(null)
  const [detail, setDetail] = useState<UserDetail | null>(null)
  const [values, setValues] = useState(emptyValues)
  const [draft, setDraft] = useState<Draft | null>(null)
  const [result, setResult] = useState<Grant | null>(null)
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(true)
  const [restored, setRestored] = useState(false)
  const submitting = useRef(false)
  const key = useRef("")
  const locked = pending || !!draft
  useEffect(() => {
    let active = true
    async function restore() {
      key.current = crypto.randomUUID()
      let saved: Draft | null = null
      try { saved = JSON.parse(sessionStorage.getItem(storageKey) ?? "null") } catch { /* No stored draft. */ }
      if (saved && typeof saved.key === "string" && typeof saved.email === "string" && typeof saved.input?.user_id === "string" && Number.isSafeInteger(saved.input.amount) && [saved.input.reason, saved.input.title, saved.input.body].every(value => typeof value === "string")) {
        key.current = saved.key
        setDraft(saved); setValues({ amount: String(saved.input.amount), reason: saved.input.reason, title: saved.input.title, body: saved.input.body })
        try {
          if (saved.resultID) {
            const completed = await grantRequest<Grant>(`credit-grants/${encodeURIComponent(saved.resultID)}`)
            if (active) setResult(completed)
          }
          const selected = await grantRequest<UserDetail>(`users/${encodeURIComponent(saved.input.user_id)}`)
          if (active) setDetail(selected)
        } catch (caught) { if (active) setError(caught as AuthError) }
      }
      if (active) { setPending(false); setRestored(true) }
    }
    void restore()
    return () => { active = false }
  }, [])

  async function search(cursor = "") {
    if (locked || submitting.current) return
    setPending(true); setError(null)
    try {
      const q = cursor ? searched : query.trim()
      const found = await grantRequest<UserPage>(`users?${new URLSearchParams({ q, cursor })}`)
      setSearched(q); setPage(current => cursor && current ? { items: [...current.items, ...found.items], next_cursor: found.next_cursor } : found)
      if (!cursor) setDetail(null)
    } catch (caught) { setError(caught as AuthError) }
    finally { setPending(false) }
  }
  async function select(id: string) {
    if (locked || submitting.current) return
    setPending(true); setError(null); setDetail(null)
    try { setDetail(await grantRequest<UserDetail>(`users/${encodeURIComponent(id)}`)); setValues(emptyValues); key.current = crypto.randomUUID() }
    catch (caught) { setError(caught as AuthError) }
    finally { setPending(false) }
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current || pending || !restored || result || (!draft && !detail)) return
    const input = draft?.input ?? { user_id: detail!.user.id, amount: Number(values.amount), reason: values.reason, title: values.title, body: values.body }
    if (!draft) {
      if (!/^[0-9]+$/.test(values.amount) || !Number.isSafeInteger(input.amount) || input.amount <= 0) {
        setError(new AuthError("validation_error", "Isi jumlah Kredit integer positif yang valid.", { amount: "Gunakan integer positif tanpa pemisah." })); return
      }
      if (!input.reason.trim()) { setError(new AuthError("validation_error", "Alasan internal wajib diisi.", { reason: "Isi alasan internal." })); return }
      if ((input.title !== "" || input.body !== "") && (!input.title.trim() || !input.body.trim())) {
        setError(new AuthError("validation_error", "Pesan opsional memerlukan judul dan isi bersama.", { title: "Isi judul dan isi, atau kosongkan keduanya.", body: "Isi judul dan isi, atau kosongkan keduanya." })); return
      }
    }
    const intent: Draft = draft ?? { key: key.current || crypto.randomUUID(), input, email: detail!.user.email }
    key.current = intent.key; submitting.current = true; setPending(true); setError(null); setDraft(intent); remember(intent)
    try {
      const completed = await grantRequest<Grant>("credit-grants", input, intent.key)
      setResult(completed)
      const saved = { ...intent, resultID: completed.id }
      setDraft(saved); remember(saved)
    } catch (caught) {
      const failure = caught as AuthError
      setError(failure)
      // Only explicit non-ambiguous rejections release editing. Unknown responses,
      // session expiry and conflicts retain the original operation for recovery.
      if (["validation_error", "not_found", "credit_balance_overflow", "origin_rejected"].includes(failure.code)) { setDraft(null); remember(null) }
    } finally { submitting.current = false; setPending(false) }
  }
  async function newGrant() {
    remember(null); setDraft(null); setResult(null); setValues(emptyValues); setError(null); key.current = crypto.randomUUID()
    if (detail) {
      setPending(true)
      try { setDetail(await grantRequest<UserDetail>(`users/${encodeURIComponent(detail.user.id)}`)) }
      catch (caught) { setError(caught as AuthError); setDetail(null) }
      finally { setPending(false) }
    }
  }

  return <>
    <Card>
      <CardHeader><CardTitle>Pilih satu Pengguna</CardTitle><CardDescription>Cari email (termasuk sebagian) atau ID tepat. Periksa identitas, saldo, dan riwayat sebelum memberi Kredit.</CardDescription></CardHeader>
      <CardContent><form onSubmit={event => { event.preventDefault(); void search() }}><FieldGroup>
        <Field data-disabled={locked} data-invalid={!!error?.fields.q}>
          <FieldLabel htmlFor="grant-search">Cari Pengguna</FieldLabel>
          <Input id="grant-search" value={query} onChange={event => setQuery(event.target.value)} disabled={locked} maxLength={254} aria-invalid={!!error?.fields.q} />
          {error?.fields.q && <FieldError>{error.fields.q}</FieldError>}
        </Field>
        <Button type="submit" disabled={locked || !query.trim()}>Cari</Button>
      </FieldGroup></form></CardContent>
      <CardFooter><p>Hingga 50 hasil per halaman. Tidak menampilkan password, token, atau secret.</p></CardFooter>
    </Card>
    {pending && <p role="status">Memuat atau memproses tindakan…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Tindakan belum dipastikan</AlertTitle><AlertDescription>{error.message}{error.code === "admin_unauthorized" && <a href="/admin/masuk" className="underline">Masuk Admin kembali, lalu buka Pemberian Kredit untuk memulihkan.</a>}</AlertDescription></Alert>}
    {page && <section aria-label="Hasil pencarian" className="flex flex-col gap-4">
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Pengguna tidak ditemukan</EmptyTitle><EmptyDescription>Periksa email atau gunakan ID Pengguna yang tepat.</EmptyDescription></EmptyHeader></Empty> : <ul className="flex flex-col gap-3">{page.items.map(user => <li key={user.id}><Card>
        <CardHeader><CardTitle><span className="break-all">{user.email}</span></CardTitle><CardDescription><span className="break-all">{user.id}</span></CardDescription></CardHeader>
        <CardContent><p>{number(user.balance_exact)} Kredit · {user.email_verified ? "Terverifikasi" : "Belum verifikasi"}</p></CardContent>
        <CardFooter><Button variant="outline" aria-label={`Pilih ${user.email}`} disabled={locked} onClick={() => void select(user.id)}>Pilih Pengguna</Button></CardFooter>
      </Card></li>)}</ul>}
      {page.next_cursor && <Button variant="outline" disabled={locked} onClick={() => void search(page.next_cursor)}>Muat Pengguna berikutnya</Button>}
    </section>}
    {(detail || draft) && <Card>
      <CardHeader><CardTitle>Penerima: <span className="break-all">{draft?.email ?? detail!.user.email}</span></CardTitle><CardDescription>Kredit layanan, bukan pembelian, penyesuaian, transfer, atau dana yang dapat ditarik.</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-5">
        {detail && <>
          <p>ID: <span className="break-all">{detail.user.id}</span> · Login: {detail.user.login_method}</p>
          <p>Saldo saat diperiksa: <strong data-testid="recipient-balance">{number(detail.credits.balance_exact)} Kredit</strong></p>
          <p>{detail.user.email_verified ? "Email terverifikasi" : "Email belum terverifikasi"} · {detail.user.onboarding_complete ? "Onboarding selesai" : "Onboarding belum selesai"} · {detail.user.payments_blocked ? "Transaksi diblokir" : "Transaksi tidak diblokir"} · {detail.user.access_frozen ? "Akses dibekukan" : "Akses aktif"}</p>
          <details><summary>Riwayat Kredit (hingga 100 terbaru)</summary><ul data-testid="recipient-history" className="flex flex-col gap-2">{detail.credits.entries.map(entry => <li key={entry.id}>{entry.kind} · {number(entry.delta)} Kredit · saldo sesudah {number(entry.balance_after_exact)} · {new Date(entry.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</li>)}</ul></details>
        </>}
        {draft && !result && <p role="status">Intent dipertahankan. Ulangi dengan input dan key yang sama; jangan membuat operasi baru sebelum hasil dipastikan.</p>}
        <form id="credit-grant-form" onSubmit={submit} noValidate autoComplete="off"><FieldGroup>
          {([
            { name: "amount", label: "Jumlah Kredit", max: 16, help: "Integer positif tanpa pemisah; menambah saldo bertanda yang sudah ada, termasuk saldo negatif." },
            { name: "reason", label: "Alasan internal", max: 1000, help: "Wajib, maksimal 1.000 byte. Disimpan untuk audit, tidak dikirim kepada penerima. Jangan masukkan kredensial atau rahasia." },
            { name: "title", label: "Judul pesan (opsional)", max: 200, help: "Maksimal 200 byte teks biasa. Wajib bersama isi bila mengirim pesan." },
            { name: "body", label: "Isi pesan (opsional)", max: 4000, help: "Maksimal 4.000 byte teks biasa. Tanpa judul/isi tidak ada notifikasi pemberian." },
          ] as const).map(field => <Field key={field.name} data-disabled={locked} data-invalid={!!error?.fields[field.name]}>
            <FieldLabel htmlFor={`grant-${field.name}`}>{field.label}</FieldLabel>
            {field.name === "body" ? <Textarea id={`grant-${field.name}`} value={values[field.name]} onChange={event => setValues(current => ({ ...current, [field.name]: event.target.value }))} disabled={locked} maxLength={field.max} aria-invalid={!!error?.fields[field.name]} aria-describedby={`grant-${field.name}-help`} /> : <Input id={`grant-${field.name}`} value={values[field.name]} onChange={event => setValues(current => ({ ...current, [field.name]: event.target.value }))} disabled={locked} maxLength={field.max} inputMode={field.name === "amount" ? "numeric" : undefined} aria-invalid={!!error?.fields[field.name]} aria-describedby={`grant-${field.name}-help`} />}
            <FieldDescription id={`grant-${field.name}-help`}>{field.help}</FieldDescription>
            {error?.fields[field.name] && <FieldError>{error.fields[field.name]}</FieldError>}
          </Field>)}
        </FieldGroup></form>
      </CardContent>
      <CardFooter><Button type="submit" form="credit-grant-form" disabled={!restored || pending || !!result}>Berikan Kredit</Button></CardFooter>
    </Card>}
    {result && <Card data-testid="grant-result" role="status">
      <CardHeader><CardTitle>Pemberian berhasil</CardTitle><CardDescription>Hasil tersimpan, termasuk setelah retry. Saldo ini adalah saldo sesudah posting, bukan janji saldo terkini.</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-3">
        <p>ID tindakan: <span data-testid="grant-id" className="break-all">{result.id}</span></p>
        <p>Penerima: <span className="break-all">{result.email}</span> · +{number(result.amount)} Kredit</p>
        <p>Saldo sesudah: {number(result.balance_after_exact)} Kredit</p>
        <p>Alasan internal: {result.reason}</p>
        {result.title ? <><p>Pesan dikirim ke inbox setelah saldo bertambah.</p><p className="break-words">{result.title}</p><p className="whitespace-pre-wrap break-words">{result.body}</p></> : <p>Tanpa pesan; tidak ada notifikasi pemberian.</p>}
      </CardContent>
      <CardFooter><Button variant="outline" onClick={() => void newGrant()}>Pemberian baru</Button></CardFooter>
    </Card>}
  </>
}
