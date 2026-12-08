import { useEffect, useRef, useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { formatDateTime } from "@/lib/date-format"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldSet, FieldLegend } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { adjustmentRequest, type Adjustment, type AdjustmentInput, type PurchaseInspection, type PurchaseSearch } from "@/lib/credit-adjustment"
import type { UserDetail } from "@/lib/admin-credit-grant"
import { AuthError } from "@/lib/session"
import { rupiah, statusLabel } from "@/components/payment"
import { AdminDisclosure } from "@/components/admin-disclosure"
import { RecordTable } from "@/components/record-table"

const storageKey = "atlas-credit-adjustment-intent"
type Draft = { key: string; input: AdjustmentInput; resultID?: string }
const empty = { user_id: "", delta: "", reason: "", source_reference: "", provider_id: "", confirmation: "" }
const number = (value: number | string) => (typeof value === "string" ? BigInt(value) : value).toLocaleString("id-ID")
function remember(draft: Draft | null) {
  try { if (draft) sessionStorage.setItem(storageKey, JSON.stringify(draft)); else sessionStorage.removeItem(storageKey) } catch { /* Retain the in-memory operation key. */ }
}

export function CreditAdjustments({ initialAdjustmentID = "" }: { initialAdjustmentID?: string }) {
  const [query, setQuery] = useState("")
  const [searched, setSearched] = useState("")
  const [page, setPage] = useState<PurchaseSearch | null>(null)
  const [inspection, setInspection] = useState<PurchaseInspection | null>(null)
  const [recipient, setRecipient] = useState<UserDetail | null>(null)
  const [values, setValues] = useState(empty)
  const [draft, setDraft] = useState<Draft | null>(null)
  const [result, setResult] = useState<Adjustment | null>(null)
  const [pending, setPending] = useState(true)
  const [error, setError] = useState<AuthError | null>(null)
  const submitting = useRef(false)
  const locked = pending || !!draft || !!result
  useEffect(() => {
    let active = true
    async function restore() {
      try {
        if (initialAdjustmentID) {
          const completed = await adjustmentRequest<Adjustment>(`credit-adjustments/${encodeURIComponent(initialAdjustmentID)}`)
          if (active) setResult(completed)
          return
        }
        const saved = JSON.parse(sessionStorage.getItem(storageKey) ?? "null") as Draft | null
        if (saved && typeof saved.key === "string" && Number.isSafeInteger(saved.input?.delta) && [saved.input.user_id, saved.input.reason, saved.input.source_reference, saved.input.payment_id, saved.input.provider_id].every(value => typeof value === "string") && typeof saved.input.payment_reviewed === "boolean") {
          setDraft(saved)
          setValues({ ...saved.input, delta: String(saved.input.delta), confirmation: saved.input.payment_reviewed ? "DIPERIKSA" : "" })
          if (saved.resultID) {
            const completed = await adjustmentRequest<Adjustment>(`credit-adjustments/${encodeURIComponent(saved.resultID)}`)
            if (active) setResult(completed)
          }
          if (saved.input.payment_id) {
            const selected = await adjustmentRequest<PurchaseInspection>(`credit-purchases/${encodeURIComponent(saved.input.payment_id)}`)
            if (active) setInspection(selected)
          }
        }
      } catch (caught) { if (active) setError(caught instanceof AuthError ? caught : new AuthError("restore_error", "Maksud tersimpan belum dapat dimuat. Jangan membuat koreksi pengganti sebelum hasil dipastikan.")) }
      finally { if (active) setPending(false) }
    }
    void restore()
    return () => { active = false }
  }, [initialAdjustmentID])

  async function search(cursor = "") {
    if (locked) return
    setPending(true); setError(null)
    try {
      const q = cursor ? searched : query.trim()
      const found = await adjustmentRequest<PurchaseSearch>(`credit-purchases?${new URLSearchParams({ q, status: "expired", cursor })}`)
      setSearched(q); setPage(current => cursor && current ? { items: [...current.items, ...found.items], next_cursor: found.next_cursor } : found)
    } catch (caught) { setError(caught as AuthError) } finally { setPending(false) }
  }
  async function inspect(id: string) {
    if (locked) return
    setPending(true); setError(null)
    try {
      const selected = await adjustmentRequest<PurchaseInspection>(`credit-purchases/${encodeURIComponent(id)}`)
      setInspection(selected); setRecipient(null)
      setValues({ ...empty, user_id: selected.user_id, delta: String(selected.payment.amount) })
      if (selected.payment.credit_adjustment) setResult(await adjustmentRequest<Adjustment>(`credit-adjustments/${encodeURIComponent(selected.payment.credit_adjustment.id)}`))
    } catch (caught) { setError(caught as AuthError) } finally { setPending(false) }
  }
  async function inspectRecipient() {
    if (locked) return
    setPending(true); setError(null); setRecipient(null)
    try { setRecipient(await adjustmentRequest<UserDetail>(`users/${encodeURIComponent(values.user_id)}`)) }
    catch (caught) { setError(caught as AuthError) } finally { setPending(false) }
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || submitting.current || result) return
    const input = draft?.input ?? { user_id: values.user_id, delta: Number(values.delta), reason: values.reason, source_reference: values.source_reference, payment_id: inspection?.payment.id ?? "", provider_id: values.provider_id, payment_reviewed: values.confirmation === "DIPERIKSA" }
    if (!draft) {
      if (!/^-?[0-9]+$/.test(values.delta) || !Number.isSafeInteger(input.delta) || input.delta === 0) { setError(new AuthError("validation_error", "Isi delta integer bertanda bukan nol.", { delta: "Integer bertanda, bukan nol; tanpa pemisah." })); return }
      if (inspection && !input.payment_reviewed) { setError(new AuthError("validation_error", "Periksa pembayaran, lalu ketik DIPERIKSA. Mengisi referensi bukan validasi bukti.", { payment_reviewed: "Ketik DIPERIKSA setelah pemeriksaan." })); return }
      if (!inspection && recipient?.user.id !== input.user_id) { setError(new AuthError("validation_error", "Periksa Pengguna penerima terlebih dahulu.", { user_id: "Periksa identitas dan riwayat penerima." })); return }
    }
    const intent = draft ?? { key: crypto.randomUUID(), input }
    submitting.current = true; setPending(true); setError(null); setDraft(intent); remember(intent)
    try {
      const completed = await adjustmentRequest<Adjustment>("credit-adjustments", input, intent.key)
      setResult(completed)
      const saved = { ...intent, resultID: completed.id }; setDraft(saved); remember(saved)
    } catch (caught) {
      const failure = caught as AuthError; setError(failure)
      if (["validation_error", "not_found", "credit_balance_overflow", "purchase_not_adjustable", "purchase_already_resolved", "provider_evidence_consumed", "origin_rejected"].includes(failure.code)) { setDraft(null); remember(null) }
    } finally { submitting.current = false; setPending(false) }
  }
  function reset() { remember(null); setDraft(null); setResult(null); setInspection(null); setRecipient(null); setValues(empty); setError(null) }

  const fields = [
    { name: "user_id", label: "ID Pengguna", help: "Koreksi umum memerlukan pemeriksaan identitas dan riwayat. Pembelian mengunci penerima asal.", disabled: !!inspection },
    { name: "delta", label: "Delta Kredit", help: "Boleh positif atau negatif. Penyelesaian pembelian hanya sebesar pokok, tanpa Kode unik.", disabled: !!inspection },
    { name: "reason", label: "Alasan internal", help: "Wajib, maksimal 1.000 byte. Hanya untuk Admin dan audit; jangan isi rahasia." },
    { name: "source_reference", label: "Referensi sumber", help: "Wajib, maksimal 500 byte. Terlihat di riwayat penerima; tanpa rahasia atau data pribadi yang tidak diperlukan." },
    ...(inspection ? [
      { name: "provider_id", label: "ID transaksi provider", help: "ID asli sebagai teks, termasuk nol di depan. Namespace memakai koneksi historis di atas." },
      { name: "confirmation", label: "Konfirmasi pemeriksaan", help: "Ketik DIPERIKSA setelah memeriksa pembayaran. Referensi saja bukan bukti valid; tindakan ini mencatat pemeriksaan Admin." },
    ] : []),
  ] as { name: keyof typeof empty; label: string; help: string; disabled?: boolean }[]
  const groups = [{ title: "Penerima dan perubahan saldo", fields: fields.slice(0, 2) }, { title: "Dasar koreksi", fields: fields.slice(2, 4) }, ...(inspection ? [{ title: "Pemeriksaan pembayaran", fields: fields.slice(4) }] : [])]
  return <>
    <Alert><AlertTitle>Koreksi melalui posting baru</AlertTitle><AlertDescription>Transaksi asal tetap expired dan riwayat Kredit lama tidak diedit. Periksa sumber sebelum mencatat koreksi; ini bukan refund.</AlertDescription></Alert>
    <Card>
      <CardHeader><CardTitle>Temukan pembelian expired</CardTitle><CardDescription>Cari email, ID Pengguna, atau ID pembelian.</CardDescription></CardHeader>
      <CardContent><form onSubmit={event => { event.preventDefault(); void search() }}><FieldGroup>
        <Field data-disabled={locked}><FieldLabel htmlFor="adjustment-search">Cari pembelian expired</FieldLabel><Input id="adjustment-search" value={query} onChange={event => setQuery(event.target.value)} disabled={locked} maxLength={254} /></Field>
        <Button type="submit" disabled={locked}>Cari pembelian</Button>
      </FieldGroup></form></CardContent>
      <CardFooter><Button variant="outline" className="h-auto max-w-full whitespace-normal text-left" disabled={pending || (!!draft && !result)} onClick={reset}>Koreksi pencatatan umum / tindakan baru</Button></CardFooter>
    </Card>
    {pending && <p role="status">Memuat atau memproses penyesuaian…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Penyesuaian belum dipastikan</AlertTitle><AlertDescription>{error.message}{error.code === "admin_unauthorized" && <a className="underline" href="/admin/masuk">Masuk Admin kembali, lalu pulihkan dengan key yang sama.</a>}</AlertDescription></Alert>}
    {page && <section aria-label="Hasil pencarian pembelian" className="flex flex-col gap-3">
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Pembelian tidak ditemukan</EmptyTitle><EmptyDescription>Periksa email atau ID; daftar ini hanya menampilkan pembelian expired.</EmptyDescription></EmptyHeader></Empty> : <RecordTable label="Pembelian expired" columns={["Pengguna", "Status", "Total / pokok", "Penyelesaian", "Aksi"]} rows={page.items.map(item => ({ id: item.payment.id, cells: [item.email, statusLabel[item.payment.status], `${rupiah(item.payment.total)} · pokok ${number(item.payment.amount)} Kredit`, item.payment.credit_adjustment ? "Sudah diselesaikan" : "Belum diselesaikan", <Button variant="outline" aria-label={`Periksa ${item.payment.id}`} disabled={locked} onClick={() => void inspect(item.payment.id)}>Periksa pembelian</Button>] }))} />}
      {page.next_cursor && <Button variant="outline" disabled={locked} onClick={() => void search(page.next_cursor)}>Muat pembelian berikutnya</Button>}
    </section>}
    {inspection && <Card data-testid="purchase-inspection">
      <CardHeader><CardTitle>Pembelian asal</CardTitle><CardDescription>{statusLabel[inspection.payment.status]} · {inspection.payment.merchant_name}</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-3">
        <p className="break-all">{inspection.email}</p>
        <p>Pokok {rupiah(inspection.payment.amount)} · Kode unik {inspection.payment.unique_code} · total {rupiah(inspection.payment.total)}</p>
        <p>{inspection.payment.merchant_name} · tenggat {formatDateTime(inspection.payment.expires_at)}</p>
        <AdminDisclosure title="Sumber pembayaran historis"><p className="break-all">ID pembelian: {inspection.payment.id} · ID Pengguna: {inspection.user_id}</p><p className="break-all">Sumber: {inspection.provider} / {inspection.connection_id} · filter outlet: {inspection.payment.outlet_filter || "Semua outlet"}</p></AdminDisclosure>
        {inspection.payment.provider_evidence ? <p className="break-all">Bukti provider: {inspection.payment.provider_evidence.id} · {rupiah(inspection.payment.provider_evidence.amount)}</p> : <p>Belum ada bukti provider yang dikaitkan. Periksa bukti pembayaran di sumber yang sesuai; referensi bukan validasi otomatis.</p>}
        <a href={`https://wa.me/${inspection.payment.whatsapp.replace(/\D/g, "")}`} className="underline" rel="noreferrer">Kontak bantuan Atlas historis</a>
      </CardContent>
    </Card>}
    {!result && <Card>
      <CardHeader><CardTitle>{inspection ? "Penyelesaian pembelian expired" : "Koreksi pencatatan umum"}</CardTitle><CardDescription>{inspection ? "Kredit ditambahkan melalui posting baru. Status dan event asal tidak diubah." : "Perbaiki kesalahan penambahan atau pengurangan melalui posting bertanda baru. Untuk pembayaran top-up expired, pilih pembelian di atas agar bukti dideduplikasi."}</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-4">
        {recipient && <div><p className="break-words">{recipient.user.email} · saldo saat diperiksa {number(recipient.credits.balance_exact)} Kredit</p><AdminDisclosure title="Riwayat penerima"><ul className="flex flex-col gap-2">{recipient.credits.entries.map(entry => <li key={entry.id}>{entry.kind} · {number(entry.delta)} Kredit · saldo sesudah {number(entry.balance_after_exact)}</li>)}</ul></AdminDisclosure></div>}
        {draft && !result && <p role="status">Intent dipertahankan. Ulangi dengan input dan key yang sama; jangan membuat koreksi pengganti sebelum hasil dipastikan.</p>}
        <form id="credit-adjustment-form" onSubmit={submit} noValidate autoComplete="off"><FieldGroup>
          {groups.map(group => <FieldSet key={group.title}><FieldLegend>{group.title}</FieldLegend><FieldGroup>{group.fields.map(field => {
            const message = error?.fields[field.name === "confirmation" ? "payment_reviewed" : field.name]
            return <Field key={field.name} data-disabled={locked || field.disabled} data-invalid={!!message}>
              <FieldLabel htmlFor={`adjustment-${field.name}`}>{field.label}</FieldLabel>
              <Input id={`adjustment-${field.name}`} value={values[field.name]} disabled={locked || field.disabled} aria-invalid={!!message} aria-describedby={`adjustment-${field.name}-help`} onChange={event => { setValues(current => ({ ...current, [field.name]: event.target.value })); if (field.name === "user_id") setRecipient(null) }} />
              <FieldDescription id={`adjustment-${field.name}-help`}>{field.help}</FieldDescription>
              {message && <FieldError>{message}</FieldError>}
            </Field>
          })}</FieldGroup></FieldSet>)}
          {!inspection && <Button type="button" variant="outline" disabled={locked || !values.user_id} onClick={() => void inspectRecipient()}>Periksa Pengguna</Button>}
        </FieldGroup></form>
      </CardContent>
      <CardFooter><Button type="submit" form="credit-adjustment-form" disabled={pending || !!result}>Catat Penyesuaian Kredit</Button></CardFooter>
    </Card>}
    {result && <Card data-testid="adjustment-result" role="status">
      <CardHeader><CardTitle>Penyesuaian tersimpan</CardTitle><CardDescription>Hasil posting historis, bukan jaminan saldo terkini. Retry tidak membuat posting baru.</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-3">
        <p className="break-words">{result.email} · {result.delta > 0 ? "+" : ""}{number(result.delta)} Kredit · saldo sesudah {number(result.balance_after_exact)} Kredit</p>
        <p>Alasan internal: {result.reason}</p><p>Referensi sumber: {result.source_reference}</p>
        {result.payment_id && <p>Pembelian asal tetap expired.</p>}
        <AdminDisclosure title="Referensi penyesuaian"><p className="break-all">ID: {result.id} · ledger: {result.ledger_id} · actor: {result.actor}</p>{result.payment_id && <><p className="break-all">Pembelian asal: {result.payment_id}</p><p className="break-all">Pemeriksaan Admin: {result.provider} / {result.connection_id} / {result.provider_id}</p></>}</AdminDisclosure>
      </CardContent>
      <CardFooter className="flex flex-wrap gap-3">{result.payment_id && <a href={`/admin/transaksi/${encodeURIComponent(result.payment_id)}`} className="underline">Buka transaksi asal</a>}<Button variant="outline" onClick={reset}>Penyesuaian baru</Button></CardFooter>
    </Card>}
  </>
}
