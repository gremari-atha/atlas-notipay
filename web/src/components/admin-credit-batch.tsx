import { useEffect, useRef, useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLegend, FieldSet } from "@/components/ui/field"
import { FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { grantRequest, type AdminUser, type UserPage } from "@/lib/admin-credit-grant"
import type { Batch, BatchInput, BatchPage, BatchResults } from "@/lib/admin-credit-batch"
import { AuthError } from "@/lib/session"

const storageKey = "atlas-admin-credit-batch-intent"
type Recipient = Pick<AdminUser, "id" | "email">
type Draft = { key: string; input: BatchInput; recipients: Recipient[]; resultID?: string }
const empty = { amount: "", reason: "", title: "", body: "" }
const number = (value: number | string) => (typeof value === "string" ? BigInt(value) : value).toLocaleString("id-ID")
function remember(draft: Draft | null) {
  try { if (draft) sessionStorage.setItem(storageKey, JSON.stringify(draft)); else sessionStorage.removeItem(storageKey) }
  catch { /* In-memory recovery still retains the original key and intent. */ }
}

export function AdminCreditBatches({ initialBatchID = "" }: { initialBatchID?: string }) {
  const [audience, setAudience] = useState<BatchInput["audience"]>("selected")
  const [recipients, setRecipients] = useState<Recipient[]>([])
  const [query, setQuery] = useState("")
  const [searched, setSearched] = useState("")
  const [users, setUsers] = useState<UserPage | null>(null)
  const [values, setValues] = useState(empty)
  const [draft, setDraft] = useState<Draft | null>(null)
  const [id, setID] = useState(initialBatchID)
  const [batch, setBatch] = useState<Batch | null>(null)
  const [results, setResults] = useState<BatchResults | null>(null)
  const [resultsPending, setResultsPending] = useState(false)
  const [cursors, setCursors] = useState([""])
  const [history, setHistory] = useState<BatchPage | null>(null)
  const [historyPending, setHistoryPending] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(true)
  const [ready, setReady] = useState(false)
  const busy = useRef(false)
  const historyBusy = useRef(false)
  const locked = pending || !!draft || !!id

  async function loadHistory(cursor = "") {
    if (historyBusy.current) return
    historyBusy.current = true; setHistoryPending(true)
    try {
      const page = await grantRequest<BatchPage>(`credit-batches?${new URLSearchParams({ cursor })}`)
      setHistory(current => cursor && current ? { items: [...current.items, ...page.items], next_cursor: page.next_cursor } : page)
    } finally { historyBusy.current = false; setHistoryPending(false) }
  }
  useEffect(() => {
    let active = true
    async function restore() {
      let saved: Draft | null = null
      try { saved = JSON.parse(sessionStorage.getItem(storageKey) ?? "null") } catch { /* No valid draft. */ }
      if (saved && typeof saved.key === "string" && ["selected", "all_verified"].includes(saved.input?.audience) && Array.isArray(saved.input.user_ids) && saved.input.user_ids.every(value => typeof value === "string") && Number.isSafeInteger(saved.input.amount) && [saved.input.reason, saved.input.title, saved.input.body].every(value => typeof value === "string") && Array.isArray(saved.recipients)) {
        setDraft(saved); setAudience(saved.input.audience); setRecipients(saved.recipients)
        setValues({ amount: String(saved.input.amount), reason: saved.input.reason, title: saved.input.title, body: saved.input.body })
        if (saved.resultID) setID(saved.resultID)
      }
      try { const page = await grantRequest<BatchPage>("credit-batches"); if (active) setHistory(page) }
      catch (caught) { if (active) setError(caught as AuthError) }
      if (active) { setPending(false); setReady(true) }
    }
    void restore()
    return () => { active = false }
  }, [])

  useEffect(() => {
    if (!id) return
    let active = true
    let timer: ReturnType<typeof setTimeout>
    async function refresh() {
      setResultsPending(true)
      try {
        // Read the completion fence first. Pages fetched in parallel with it
        // could precede the final snapshot chunk yet accidentally enable paging.
        const progress = await grantRequest<Batch>(`credit-batches/${encodeURIComponent(id)}`)
        const pages = await Promise.all(cursors.map(cursor => grantRequest<BatchResults>(`credit-batches/${encodeURIComponent(id)}/recipients?${new URLSearchParams({ cursor })}`)))
        if (active) { setBatch(progress); setResults({ items: pages.flatMap(page => page.items), next_cursor: pages.at(-1)!.next_cursor }) }
      } catch (caught) { if (active) setError(caught as AuthError) }
      finally { if (active) setResultsPending(false) }
      if (active) timer = setTimeout(() => void refresh(), 2000)
    }
    void refresh()
    return () => { active = false; clearTimeout(timer) }
  }, [id, cursors])

  async function search(cursor = "") {
    if (locked || busy.current) return
    busy.current = true; setPending(true); setError(null)
    try {
      const q = cursor ? searched : query.trim()
      const page = await grantRequest<UserPage>(`users?${new URLSearchParams({ q, cursor })}`)
      setSearched(q); setUsers(current => cursor && current ? { items: [...current.items, ...page.items], next_cursor: page.next_cursor } : page)
    } catch (caught) { setError(caught as AuthError) }
    finally { busy.current = false; setPending(false) }
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!ready || pending || busy.current || id) return
    const input: BatchInput = draft?.input ?? { audience, user_ids: audience === "selected" ? recipients.map(user => user.id) : [], amount: Number(values.amount), reason: values.reason, title: values.title, body: values.body }
    if (!draft) {
      if (audience === "selected" && recipients.length === 0) { setError(new AuthError("validation_error", "Pilih setidaknya satu Pengguna.")); return }
      if (!/^[0-9]+$/.test(values.amount) || !Number.isSafeInteger(input.amount) || input.amount <= 0) { setError(new AuthError("validation_error", "Isi jumlah Kredit integer positif yang valid.", { amount: "Gunakan integer positif tanpa pemisah." })); return }
      if (!input.reason.trim()) { setError(new AuthError("validation_error", "Alasan internal wajib diisi.", { reason: "Isi alasan internal." })); return }
      if ((input.title || input.body) && (!input.title.trim() || !input.body.trim())) { setError(new AuthError("validation_error", "Pesan opsional memerlukan judul dan isi bersama.", { title: "Isi judul dan isi, atau kosongkan keduanya.", body: "Isi judul dan isi, atau kosongkan keduanya." })); return }
    }
    const intent = draft ?? { key: crypto.randomUUID(), input, recipients }
    busy.current = true; setPending(true); setError(null); setDraft(intent); remember(intent)
    try {
      const created = await grantRequest<Batch>("credit-batches", input, intent.key)
      const saved = { ...intent, resultID: created.id }
      setDraft(saved); remember(saved); setID(created.id); setBatch(created); setResults(null); setCursors([""])
      await loadHistory()
    } catch (caught) {
      const failure = caught as AuthError; setError(failure)
      if (["validation_error", "origin_rejected"].includes(failure.code)) { setDraft(null); remember(null) }
    } finally { busy.current = false; setPending(false) }
  }
  function newBatch() {
    remember(null); setDraft(null); setID(""); setBatch(null); setResults(null); setCursors([""]); setValues(empty); setRecipients([]); setUsers(null); setError(null)
    void loadHistory().catch(caught => setError(caught as AuthError))
  }
  function openBatch(batchID: string) {
    if (pending || (draft && !draft.resultID)) return
    remember(null); setDraft(null); setBatch(null); setResults(null); setCursors([""]); setID(batchID); setError(null)
  }
  async function resume() {
    if (pending || busy.current) return
    busy.current = true; setPending(true); setError(null)
    try { setBatch(await grantRequest<Batch>(`credit-batches/${encodeURIComponent(id)}/resume`, {})) }
    catch (caught) { setError(caught as AuthError) }
    finally { busy.current = false; setPending(false) }
  }

  return <>
    {error && <Alert variant="destructive"><AlertTitle>Tindakan belum dipastikan</AlertTitle><AlertDescription>{error.message}{error.code === "admin_unauthorized" && <a href="/admin/masuk" className="underline">Masuk Admin kembali, lalu pulihkan pada tab ini.</a>}</AlertDescription></Alert>}
    {pending && <p role="status">Memuat atau menyimpan tindakan…</p>}
    {id && !batch && <p role="status">Memuat batch tersimpan…</p>}
    {resultsPending && <p role="status">Memuat hasil penerima…</p>}
    {!id && <>
      <Card><CardHeader><CardTitle>Penerima batch</CardTitle><CardDescription>Daftar penerima tetap sejak tindakan dimulai. Pilihan semua tidak menyertakan akun yang baru terverifikasi saat worker berjalan.</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-5">
          <FieldSet disabled={locked}><FieldLegend>Pilihan penerima</FieldLegend><ToggleGroup value={[audience]} onValueChange={value => { if (value[0] === "selected" || value[0] === "all_verified") setAudience(value[0]) }} variant="outline" className="flex-wrap">
            <ToggleGroupItem value="selected">Daftar pilihan</ToggleGroupItem><ToggleGroupItem value="all_verified">Semua terverifikasi</ToggleGroupItem>
          </ToggleGroup></FieldSet>
          {audience === "selected" && <>
            <form onSubmit={event => { event.preventDefault(); void search() }}><FieldGroup><Field data-disabled={locked} data-invalid={!!error?.fields.q}><FieldLabel htmlFor="batch-search">Cari Pengguna</FieldLabel><Input id="batch-search" value={query} onChange={event => setQuery(event.target.value)} disabled={locked} maxLength={254} aria-invalid={!!error?.fields.q} />{error?.fields.q && <FieldError>{error.fields.q}</FieldError>}</Field><Button type="submit" disabled={locked || !query.trim()}>Cari</Button></FieldGroup></form>
            {users && (users.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Pengguna tidak ditemukan</EmptyTitle><EmptyDescription>Periksa email atau gunakan ID Pengguna yang tepat.</EmptyDescription></EmptyHeader></Empty> : <ul aria-label="Hasil pencarian" className="flex flex-col gap-3">{users.items.map(user => <li key={user.id} className="flex flex-wrap items-center justify-between gap-2"><p className="break-all">{user.email} · {number(user.balance_exact)} Kredit</p><Button variant="outline" disabled={locked || recipients.some(item => item.id === user.id) || recipients.length >= 1000} aria-label={`Tambahkan ${user.email}`} onClick={() => setRecipients(current => current.some(item => item.id === user.id) ? current : [...current, { id: user.id, email: user.email }])}>Tambahkan</Button></li>)}</ul>)}
            {users?.next_cursor && <Button variant="outline" disabled={locked} onClick={() => void search(users.next_cursor)}>Pengguna berikutnya</Button>}
            <section aria-label="Penerima terpilih" data-testid="batch-selected"><p>{recipients.length} penerima terpilih (maksimal 1.000).</p><ul className="flex flex-col gap-2">{recipients.map(user => <li key={user.id} className="flex flex-wrap items-center justify-between gap-2"><span className="break-all">{user.email}</span><Button variant="outline" disabled={locked} aria-label={`Hapus ${user.email}`} onClick={() => setRecipients(current => current.filter(item => item.id !== user.id))}>Hapus</Button></li>)}</ul></section>
          </>}
        </CardContent><CardFooter><p>Kredit layanan, bukan pembelian, transfer, atau dana yang dapat ditarik.</p></CardFooter>
      </Card>
      <Card><CardHeader><CardTitle>Jumlah dan pesan bersama</CardTitle><CardDescription>Satu jumlah dan pesan yang sama berlaku untuk seluruh penerima.</CardDescription></CardHeader><CardContent>
        {draft && <p role="status">Intent dipertahankan. Ulangi dengan input dan key yang sama sebelum membuat operasi lain.</p>}
        <form id="credit-batch-form" onSubmit={submit} noValidate autoComplete="off"><FieldGroup>{([
          { name: "amount", label: "Jumlah Kredit", max: 16, help: "Integer positif tanpa pemisah. Menambah saldo bertanda, termasuk saldo negatif." },
          { name: "reason", label: "Alasan internal", max: 1000, help: "Wajib; maksimal 1.000 byte. Untuk audit, tidak dikirim kepada penerima. Jangan masukkan rahasia." },
          { name: "title", label: "Judul pesan (opsional)", max: 200, help: "Maksimal 200 byte teks biasa; wajib bersama isi bila mengirim pesan." },
          { name: "body", label: "Isi pesan (opsional)", max: 4000, help: "Maksimal 4.000 byte teks biasa. Kosongkan kedua field pesan untuk pemberian tanpa notifikasi." },
        ] as const).map(field => <Field key={field.name} data-disabled={locked} data-invalid={!!error?.fields[field.name]}><FieldLabel htmlFor={`batch-${field.name}`}>{field.label}</FieldLabel>{field.name === "body" ? <Textarea id={`batch-${field.name}`} value={values[field.name]} onChange={event => setValues(current => ({ ...current, [field.name]: event.target.value }))} disabled={locked} maxLength={field.max} aria-invalid={!!error?.fields[field.name]} aria-describedby={`batch-${field.name}-help`} /> : <Input id={`batch-${field.name}`} value={values[field.name]} onChange={event => setValues(current => ({ ...current, [field.name]: event.target.value }))} disabled={locked} maxLength={field.max} inputMode={field.name === "amount" ? "numeric" : undefined} aria-invalid={!!error?.fields[field.name]} aria-describedby={`batch-${field.name}-help`} />}<FieldDescription id={`batch-${field.name}-help`}>{field.help}</FieldDescription>{error?.fields[field.name] && <FieldError>{error.fields[field.name]}</FieldError>}</Field>)}</FieldGroup></form>
      </CardContent><CardFooter><Button form="credit-batch-form" type="submit" disabled={!ready || pending}>Mulai batch</Button></CardFooter></Card>
    </>}
    {batch && <Card data-testid="batch-progress"><CardHeader><CardTitle>{batch.status === "completed" ? "Batch selesai" : batch.status === "completed_with_errors" ? "Batch dengan kegagalan" : batch.status === "snapshotting" ? "Menyiapkan snapshot penerima" : "Batch berjalan"}</CardTitle><CardDescription>Proses persisten berjalan tanpa halaman ini tetap terbuka. Pembacaan progres tidak memposting Kredit.</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-3"><p>ID batch: <span data-testid="batch-id" className="break-all">{batch.id}</span></p><div role="status"><p>Total: {number(batch.total)}{!batch.snapshot_done && " (sementara; snapshot belum selesai)"}</p><p>Selesai: {number(batch.succeeded)}</p><p>Gagal: {number(batch.failed)}</p><p>Sisa: {number(batch.remaining)}</p></div><p>Jumlah: {number(batch.amount)} Kredit per penerima</p><p>Alasan internal: {batch.reason}</p>{batch.title ? <><p className="break-words">{batch.title}</p><p className="whitespace-pre-wrap break-words">{batch.body}</p></> : <p>Tanpa pesan; tidak ada notifikasi pemberian.</p>}{batch.failed > 0 && <p>Hasil gagal menyimpan kode aman dan waktu retry. Worker mencoba kembali otomatis dengan backoff; lanjutkan untuk mencoba lebih cepat setelah masalah diperbaiki.</p>}</CardContent>
      <CardFooter className="flex-wrap gap-3"><Button variant="outline" disabled={pending || !batch.failed} onClick={() => void resume()}>Lanjutkan penerima gagal</Button><Button variant="outline" disabled={pending} onClick={newBatch}>Batch baru</Button></CardFooter>
    </Card>}
    {results && <section aria-label="Hasil per penerima" className="flex flex-col gap-4"><h2 className="font-heading text-xl font-semibold">Hasil per penerima</h2>{results.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{batch?.snapshot_done ? "Tidak ada penerima" : "Menyiapkan daftar penerima"}</EmptyTitle><EmptyDescription>{batch?.snapshot_done ? "Tidak ada akun yang termasuk snapshot tindakan ini." : "Worker sedang menyalin snapshot tetap secara bertahap. Total masih sementara."}</EmptyDescription></EmptyHeader></Empty> : <ul data-testid="batch-results" className="flex flex-col gap-3">{results.items.map(result => <li key={result.user_id}><Card><CardHeader><CardTitle><span className="break-all">{result.email}</span></CardTitle><CardDescription><span className="break-all">{result.user_id}</span></CardDescription></CardHeader><CardContent className="flex flex-col gap-2"><p>{result.status === "success" ? "Berhasil" : result.status === "failed" ? "Gagal" : "Menunggu"} · percobaan {result.attempts}</p>{result.balance_after_exact !== null && <p>Saldo sesudah: {number(result.balance_after_exact)} Kredit</p>}{result.ledger_id && <p className="break-all">Posting: {result.ledger_id}</p>}{result.error_code && <p>Kode: {result.error_code}</p>}</CardContent></Card></li>)}</ul>}{!batch?.snapshot_done && <p>Halaman berikutnya tersedia setelah snapshot selesai agar batas halaman tetap.</p>}{results.next_cursor && <Button variant="outline" disabled={!batch?.snapshot_done} onClick={() => setCursors(current => current.includes(results.next_cursor) ? current : [...current, results.next_cursor])}>Penerima berikutnya</Button>}</section>}
    {history && <section aria-label="Riwayat batch" aria-busy={historyPending} className="flex flex-col gap-4"><h2 className="font-heading text-xl font-semibold">Riwayat batch tersimpan</h2>{historyPending && <p role="status">Memuat riwayat batch…</p>}{history.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Belum ada batch</EmptyTitle><EmptyDescription>Mulai pemberian massal; tindakan tersimpan dapat ditemukan kembali di sini.</EmptyDescription></EmptyHeader></Empty> : <ul className="flex flex-col gap-3">{history.items.map(item => <li key={item.id}><Button variant="outline" className="h-auto max-w-full whitespace-normal break-all" aria-label={`Buka batch ${item.id}`} disabled={pending || !!draft && !draft.resultID} onClick={() => openBatch(item.id)}>Batch {item.id} · {item.reason}</Button></li>)}</ul>}{history.next_cursor && <Button variant="outline" disabled={historyPending} onClick={() => void loadHistory(history.next_cursor).catch(caught => setError(caught as AuthError))}>Batch berikutnya</Button>}</section>}
  </>
}
