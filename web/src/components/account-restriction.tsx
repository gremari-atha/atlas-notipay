import { useEffect, useRef, useState } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { restrictionLabels, restrictionRequest, type AccountDetail, type Restriction, type RestrictionAction, type RestrictionInput } from "@/lib/account-restriction"
import type { UserPage } from "@/lib/admin-credit-grant"
import { AuthError } from "@/lib/session"
import { AdminCreditHistory } from "@/components/admin-credit-history"
import { adminReturnTo, userLink } from "@/lib/admin-operations"
import { AdminDisclosure } from "@/components/admin-disclosure"

const storageKey = "atlas-admin-account-restriction-intent"
type Draft = { key: string; userID: string; email: string; input: RestrictionInput }
function remember(draft: Draft | null) {
  try { if (draft) sessionStorage.setItem(storageKey, JSON.stringify(draft)); else sessionStorage.removeItem(storageKey) }
  catch { /* In-memory intent still supports the same-key retry. */ }
}
const date = (value: string) => new Date(value).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" }) + " WIB"

export function AccountRestrictions({ initialUserID = "", initialQuery = "", returnTo = "" }: { initialUserID?: string; initialQuery?: string; returnTo?: string }) {
  const [query, setQuery] = useState(initialQuery)
  const [searched, setSearched] = useState(initialQuery)
  const [page, setPage] = useState<UserPage | null>(null)
  const [detail, setDetail] = useState<AccountDetail | null>(null)
  const [reason, setReason] = useState("")
  const [draft, setDraft] = useState<Draft | null>(null)
  const [result, setResult] = useState<Restriction | null>(null)
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(true)
  const busy = useRef(false)
  const locked = pending || !!draft
  useEffect(() => {
    let active = true
    async function restore() {
      let saved: Draft | null = null
      try { saved = JSON.parse(sessionStorage.getItem(storageKey) ?? "null") } catch { /* No stored intent. */ }
      if (saved && typeof saved.key === "string" && typeof saved.userID === "string" && typeof saved.email === "string" && typeof saved.input?.reason === "string" && Object.hasOwn(restrictionLabels, saved.input.action)) {
        if (active) { setDraft(saved); setReason(saved.input.reason) }
        try {
          const selected = await restrictionRequest<AccountDetail>(`users/${encodeURIComponent(saved.userID)}`)
          if (active) setDetail(selected)
        } catch (caught) { if (active) setError(caught as AuthError) }
      }
      if (!saved && initialUserID) {
        try { const selected = await restrictionRequest<AccountDetail>(`users/${encodeURIComponent(initialUserID)}`); if (active) setDetail(selected) }
        catch (caught) { if (active) setError(caught as AuthError) }
      }
      if (!saved && initialQuery) {
        try { const found = await restrictionRequest<UserPage>(`users?${new URLSearchParams({ q: initialQuery })}`); if (active) setPage(found) }
        catch (caught) { if (active) setError(caught as AuthError) }
      }
      if (active) setPending(false)
    }
    void restore()
    return () => { active = false }
  }, [initialUserID, initialQuery])
  async function search(cursor = "") {
    if (locked || busy.current) return
    busy.current = true; setPending(true); setError(null)
    try {
      const q = cursor ? searched : query.trim()
      const found = await restrictionRequest<UserPage>(`users?${new URLSearchParams({ q, cursor })}`)
      setSearched(q); setPage(current => cursor && current ? { items: [...current.items, ...found.items], next_cursor: found.next_cursor } : found)
      if (!cursor) { setDetail(null); setResult(null) }
    } catch (caught) { setError(caught as AuthError) }
    finally { busy.current = false; setPending(false) }
  }
  async function select(id: string) {
    if (locked || busy.current) return
    busy.current = true; setPending(true); setError(null); setResult(null); setDetail(null)
    try { setDetail(await restrictionRequest<AccountDetail>(`users/${encodeURIComponent(id)}`)); setReason("") }
    catch (caught) { setError(caught as AuthError) }
    finally { busy.current = false; setPending(false) }
  }
  async function submit(action?: RestrictionAction) {
    if (pending || busy.current || (!draft && (!detail || !action))) return
    if (!draft && !reason.trim()) { setError(new AuthError("validation_error", "Alasan internal wajib diisi.", { reason: "Isi alasan internal." })); return }
    const intent: Draft = draft ?? { key: crypto.randomUUID(), userID: detail!.user.id, email: detail!.user.email, input: { action: action!, reason } }
    busy.current = true; setPending(true); setError(null); setResult(null); setDraft(intent); remember(intent)
    try {
      const completed = await restrictionRequest<Restriction>(`users/${encodeURIComponent(intent.userID)}/restrictions`, intent.input, intent.key)
      setResult(completed)
      // Refresh current state separately from the immutable operation result.
      setDetail(await restrictionRequest<AccountDetail>(`users/${encodeURIComponent(intent.userID)}`))
      setDraft(null); remember(null); setReason("")
    } catch (caught) {
      const failure = caught as AuthError; setError(failure)
      if (["validation_error", "not_found", "origin_rejected"].includes(failure.code)) { setDraft(null); remember(null) }
    } finally { busy.current = false; setPending(false) }
  }
  return <>
    {returnTo && <a href={adminReturnTo(returnTo)} className="underline">Kembali ke transaksi</a>}
    <Card>
      <CardHeader><CardTitle>Cari dan periksa Pengguna</CardTitle><CardDescription>Temukan akun melalui email atau ID Pengguna.</CardDescription></CardHeader>
      <CardContent><form onSubmit={event => { event.preventDefault(); void search() }}><FieldGroup>
        <Field data-disabled={locked} data-invalid={!!error?.fields.q}><FieldLabel htmlFor="restriction-search">Cari Pengguna</FieldLabel><Input id="restriction-search" value={query} onChange={event => setQuery(event.target.value)} disabled={locked} maxLength={254} aria-invalid={!!error?.fields.q} />{error?.fields.q && <FieldError>{error.fields.q}</FieldError>}</Field>
        <Button type="submit" disabled={locked || !query.trim()}>Cari</Button>
      </FieldGroup></form></CardContent>
    </Card>
    {pending && <p role="status">Memuat atau memproses tindakan…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Tindakan belum dipastikan</AlertTitle><AlertDescription>{error.message}{error.code === "admin_unauthorized" && <a href="/admin/masuk" className="underline">Masuk Admin kembali, lalu buka pembatasan akun untuk memulihkan.</a>}</AlertDescription></Alert>}
    {page && <section aria-label="Hasil pencarian"><ul className="flex flex-col gap-3">{page.items.map(user => <li key={user.id}><Card>
      <CardHeader><CardTitle><span className="break-all">{user.email}</span></CardTitle><CardDescription>{user.email_verified ? "Terverifikasi" : "Belum verifikasi"}</CardDescription></CardHeader>
      <CardContent><p>{BigInt(user.balance_exact).toLocaleString("id-ID")} Kredit · {user.payments_blocked ? "Transaksi diblokir" : "Transaksi tidak diblokir"} · {user.access_frozen ? "Akses dibekukan" : "Akses aktif"}</p></CardContent>
      <CardFooter><Button variant="outline" aria-label={`Periksa ${user.email}`} disabled={locked} onClick={() => void select(user.id)}>Detail Pengguna</Button></CardFooter>
    </Card></li>)}</ul>{page.items.length === 0 && <Empty><EmptyHeader><EmptyTitle>Pengguna tidak ditemukan</EmptyTitle><EmptyDescription>Periksa email atau gunakan ID Pengguna yang tepat.</EmptyDescription></EmptyHeader></Empty>}{page.next_cursor && <Button variant="outline" disabled={locked} onClick={() => void search(page.next_cursor)}>Muat Pengguna berikutnya</Button>}</section>}
    {(detail || draft) && <Card>
      <CardHeader><CardTitle>Detail Pengguna: <span className="break-all">{draft?.email ?? detail!.user.email}</span></CardTitle><CardDescription>Alasan hanya untuk Admin. Setiap perubahan mengirim notifikasi persisten tanpa mengungkap alasan internal.</CardDescription></CardHeader>
      <CardContent className="flex flex-col gap-5">
        {detail && <>
          <p data-testid="restriction-state">{detail.user.payments_blocked ? "Transaksi diblokir" : "Transaksi tidak diblokir"} · {detail.user.access_frozen ? "Akses dibekukan" : "Akses aktif"}</p>
          <p>Saldo: {BigInt(detail.credits.balance_exact).toLocaleString("id-ID")} Kredit · {detail.user.email_verified ? "Email terverifikasi" : "Belum verifikasi"}</p>
          <div className="flex flex-wrap gap-3"><a className="underline" href={`/admin/kredit?${new URLSearchParams({ user_id: detail.user.id, returnTo: userLink(detail.user.id, { q: searched, returnTo }) })}`}>Berikan Kredit kepada Pengguna</a><a className="underline" href={`/admin/transaksi?user_id=${encodeURIComponent(detail.user.id)}`}>Lihat transaksi Pengguna</a></div>
          <AdminDisclosure title="Identitas Pengguna"><p>ID: <span className="break-all">{detail.user.id}</span> · Login: {detail.user.login_method}</p></AdminDisclosure>
          <details><summary>Riwayat Kredit (berhalaman dan berfilter)</summary><AdminCreditHistory userID={detail.user.id} /></details>
        </>}
        <p>Blokir hanya menghentikan pembayaran baru; login, riwayat, dan pembelian Kredit tetap tersedia. Freeze mencabut semua sesi serta menolak API key dan pembelian Kredit baru. Unfreeze memerlukan login baru; sesi lama tidak dipulihkan.</p>
        <FieldGroup><Field data-disabled={locked} data-invalid={!!error?.fields.reason}>
          <FieldLabel htmlFor="restriction-reason">Alasan internal</FieldLabel><Input id="restriction-reason" value={reason} onChange={event => setReason(event.target.value)} disabled={locked} maxLength={1000} aria-invalid={!!error?.fields.reason} aria-describedby="restriction-reason-help" />
          <FieldDescription id="restriction-reason-help">Wajib, maksimal 1.000 byte tanpa karakter kontrol. Jangan masukkan kredensial atau rahasia.</FieldDescription>{error?.fields.reason && <FieldError>{error.fields.reason}</FieldError>}
        </Field></FieldGroup>
        {draft && <p role="status">Tindakan {restrictionLabels[draft.input.action]} dipertahankan. Pulihkan hasil sebelum membuat tindakan berbeda.</p>}
      </CardContent>
      <CardFooter className="flex flex-wrap gap-3">{draft ? <Button disabled={pending} onClick={() => void submit()}>Ulangi tindakan yang sama</Button> : detail && <>
        <Button variant="outline" disabled={locked} onClick={() => void submit(detail.user.payments_blocked ? "unblock" : "block")}>{restrictionLabels[detail.user.payments_blocked ? "unblock" : "block"]}</Button>
        <Button variant="outline" disabled={locked} onClick={() => void submit(detail.user.access_frozen ? "unfreeze" : "freeze")}>{restrictionLabels[detail.user.access_frozen ? "unfreeze" : "freeze"]}</Button>
      </>}</CardFooter>
    </Card>}
    {result && <Alert data-testid="restriction-result"><AlertTitle>{result.changed ? "Pembatasan diperbarui" : "Tidak ada perubahan state"}</AlertTitle><AlertDescription>{restrictionLabels[result.action]} · ID {result.id} · {date(result.created_at)}. Hasil tindakan tersimpan; keadaan terkini ditampilkan terpisah.</AlertDescription></Alert>}
    {detail && <AdminDisclosure title="Riwayat pembatasan"><Card>
      <CardHeader><CardTitle>Riwayat pembatasan</CardTitle><CardDescription>Hingga 100 tindakan terbaru beserta hasil dan alasan internal. Retry key yang sama tidak menambah tindakan.</CardDescription></CardHeader>
      <CardContent><ol data-testid="restriction-history" className="flex flex-col gap-4">{detail.restrictions.map(item => <li key={item.id} className="flex flex-col gap-2 break-words"><p>{restrictionLabels[item.action]} · {item.changed ? "Berubah" : "Tanpa perubahan"} · {date(item.created_at)}</p><p>{item.reason}</p><p>ID: <span className="break-all">{item.id}</span></p></li>)}</ol>{detail.restrictions.length === 0 && <Empty><EmptyHeader><EmptyTitle>Belum ada tindakan pembatasan</EmptyTitle><EmptyDescription>Perubahan berikutnya akan tercatat bersama alasan dan hasilnya.</EmptyDescription></EmptyHeader></Empty>}</CardContent>
      <CardFooter><p>Transaksi aktif dan snapshot-nya tidak diubah oleh tindakan ini.</p></CardFooter>
    </Card></AdminDisclosure>}
  </>
}
