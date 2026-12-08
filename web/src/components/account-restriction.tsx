import { useEffect, useRef, useState } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { formatDateTime } from "@/lib/date-format"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Badge } from "@/components/ui/badge"
import { Separator } from "@/components/ui/separator"
import { Ban, CircleCheck, Coins, Info, LockKeyhole, Receipt, ShieldCheck, UserRound } from "lucide-react"
import { restrictionLabels, restrictionRequest, type AccountDetail, type Restriction, type RestrictionAction, type RestrictionInput } from "@/lib/account-restriction"
import type { UserPage } from "@/lib/admin-credit-grant"
import { AuthError } from "@/lib/session"
import { AdminCreditHistory } from "@/components/admin-credit-history"
import { adminReturnTo, userLink } from "@/lib/admin-operations"
import { AdminDisclosure } from "@/components/admin-disclosure"
import { RecordTable } from "@/components/record-table"
import { useNavigate } from "@tanstack/react-router"
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from "@/components/ui/alert-dialog"

const storageKey = "atlas-admin-account-restriction-intent"
type Draft = { key: string; userID: string; email: string; input: RestrictionInput }
function remember(draft: Draft | null) {
  try { if (draft) sessionStorage.setItem(storageKey, JSON.stringify(draft)); else sessionStorage.removeItem(storageKey) }
  catch { /* In-memory intent still supports the same-key retry. */ }
}
const date = (value: string) => formatDateTime(value, true)

export function AccountRestrictions({ initialUserID = "", initialQuery = "", initialCursor = "", returnTo = "" }: { initialUserID?: string; initialQuery?: string; initialCursor?: string; returnTo?: string }) {
  const navigate = useNavigate()
  const [confirming, setConfirming] = useState<RestrictionAction | null>(null)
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
      // Browser Back from a selected account must restore the search surface.
      // A recoverable financial/access intent still takes precedence over URL.
      if (!saved && !initialUserID && active) { setDetail(null); setResult(null) }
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
        try { const found = await restrictionRequest<UserPage>(`users?${new URLSearchParams({ q: initialQuery, cursor: initialCursor })}`); if (active) setPage(found) }
        catch (caught) { if (active) setError(caught as AuthError) }
      }
      if (active) setPending(false)
    }
    void restore()
    return () => { active = false }
  }, [initialUserID, initialQuery, initialCursor])
  async function search(cursor = "") {
    if (locked || busy.current) return
    busy.current = true; setPending(true); setError(null)
    try {
      const q = cursor ? searched : query.trim()
      const found = await restrictionRequest<UserPage>(`users?${new URLSearchParams({ q, cursor })}`)
      setSearched(q); setPage(found)
      if (!cursor) { setDetail(null); setResult(null) }
      void navigate({ to: "/admin/pengguna", search: { q, ...(cursor ? { cursor } : {}), ...(returnTo ? { returnTo } : {}) } })
    } catch (caught) { setError(caught as AuthError) }
    finally { busy.current = false; setPending(false) }
  }
  async function select(id: string) {
    if (locked || busy.current) return
    busy.current = true; setPending(true); setError(null); setResult(null); setDetail(null)
    try { setDetail(await restrictionRequest<AccountDetail>(`users/${encodeURIComponent(id)}`)); setReason(""); void navigate({ to: "/admin/pengguna", search: { ...(searched ? { q: searched } : {}), ...(initialCursor ? { cursor: initialCursor } : {}), user_id: id, ...(returnTo ? { returnTo } : {}) } }) }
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
    {!detail && !draft && <Card>
      <CardHeader><CardTitle>Cari dan periksa Pengguna</CardTitle><CardDescription>Temukan akun melalui email atau ID Pengguna.</CardDescription></CardHeader>
      <CardContent><form onSubmit={event => { event.preventDefault(); void search() }}><FieldGroup>
        <Field data-disabled={locked} data-invalid={!!error?.fields.q}><FieldLabel htmlFor="restriction-search">Cari Pengguna</FieldLabel><Input id="restriction-search" value={query} onChange={event => setQuery(event.target.value)} disabled={locked} maxLength={254} aria-invalid={!!error?.fields.q} />{error?.fields.q && <FieldError>{error.fields.q}</FieldError>}</Field>
        <Button type="submit" disabled={locked || !query.trim()}>Cari</Button>
      </FieldGroup></form></CardContent>
    </Card>}
    {pending && <p role="status">Memuat atau memproses tindakan…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Tindakan belum dipastikan</AlertTitle><AlertDescription>{error.message}{error.code === "admin_unauthorized" && <a href="/admin/masuk" className="underline">Masuk Admin kembali, lalu buka pembatasan akun untuk memulihkan.</a>}</AlertDescription></Alert>}
    {page && !detail && !draft && <section aria-label="Hasil pencarian" className="flex flex-col gap-3"><RecordTable label="Daftar Pengguna" columns={["Pengguna", "Verifikasi", "Saldo Kredit", "Pembatasan", "Aksi"]} rows={page.items.map(user => ({ id: user.id, cells: [user.email, user.email_verified ? "Terverifikasi" : "Belum verifikasi", <strong className="block text-right tabular-nums">{BigInt(user.balance_exact).toLocaleString("id-ID")} Kredit</strong>, <p>{user.payments_blocked ? "Transaksi diblokir" : "Transaksi tidak diblokir"} · {user.access_frozen ? "Akses dibekukan" : "Akses aktif"}</p>, <Button variant="outline" aria-label={`Periksa ${user.email}`} disabled={locked} onClick={() => void select(user.id)}>Detail Pengguna</Button>] }))} />{page.items.length === 0 && <Empty><EmptyHeader><EmptyTitle>Pengguna tidak ditemukan</EmptyTitle><EmptyDescription>Periksa email atau gunakan ID Pengguna yang tepat.</EmptyDescription></EmptyHeader></Empty>}{initialCursor && <a href={userLink("", { q: searched, returnTo })} className="underline">Kembali ke awal hasil</a>}{page.next_cursor && <Button variant="outline" disabled={locked} onClick={() => void search(page.next_cursor)}>Muat Pengguna berikutnya</Button>}</section>}
    {(detail || draft) && <Button variant="outline" className="self-start" disabled={locked} onClick={() => { setDetail(null); setResult(null); void navigate({ to: "/admin/pengguna", search: { q: searched, ...(returnTo ? { returnTo } : {}) } }) }}>Kembali ke pencarian Pengguna</Button>}
    {(detail || draft) && <Card>
      <CardHeader><div className="flex items-start gap-3"><div className="stat-icon"><UserRound className="size-5" aria-hidden="true" /></div><div className="flex min-w-0 flex-col gap-3"><CardTitle>Detail Pengguna: <span className="break-all">{draft?.email ?? detail!.user.email}</span></CardTitle>{detail && <div className="flex flex-wrap gap-2"><div data-testid="restriction-state" className="flex flex-wrap gap-2"><Badge variant={detail.user.access_frozen ? "destructive" : "success"}><CircleCheck aria-hidden="true" />{detail.user.access_frozen ? "Akses dibekukan" : "Akses aktif"}</Badge><Badge variant={detail.user.payments_blocked ? "warning" : "outline"}><ShieldCheck aria-hidden="true" />{detail.user.payments_blocked ? "Transaksi diblokir" : "Transaksi tidak diblokir"}</Badge></div><Badge variant="warning"><Coins aria-hidden="true" />Saldo: {BigInt(detail.credits.balance_exact).toLocaleString("id-ID")} Kredit</Badge><Badge variant={detail.user.email_verified ? "secondary" : "outline"}>{detail.user.email_verified ? "Email terverifikasi" : "Belum verifikasi"}</Badge></div>}</div></div></CardHeader>
      <CardContent className="flex flex-col gap-5">
        <Alert role="note"><Info aria-hidden="true" /><AlertTitle className="sr-only">Privasi tindakan Admin</AlertTitle><AlertDescription>Alasan hanya untuk Admin. Setiap perubahan mengirim notifikasi persisten tanpa mengungkap alasan internal.</AlertDescription></Alert>
        {detail && <>
          <div className="flex flex-wrap gap-2"><a className={buttonVariants({ variant: "outline" })} href={`/admin/kredit?${new URLSearchParams({ user_id: detail.user.id, returnTo: userLink(detail.user.id, { q: searched, returnTo }) })}`}><Coins data-icon="inline-start" aria-hidden="true" />Berikan Kredit kepada Pengguna</a><a className={buttonVariants({ variant: "outline" })} href={`/admin/transaksi?user_id=${encodeURIComponent(detail.user.id)}`}><Receipt data-icon="inline-start" aria-hidden="true" />Lihat transaksi Pengguna</a>
          <AdminDisclosure title="Identitas Pengguna"><p>ID: <span className="break-all">{detail.user.id}</span> · Login: {detail.user.login_method}</p></AdminDisclosure>
          <AdminDisclosure title="Riwayat Kredit (berhalaman dan berfilter)"><AdminCreditHistory userID={detail.user.id} /></AdminDisclosure>
          </div><Separator />
        </>}
        <section aria-label="Dampak pembatasan" className="flex flex-col gap-3"><h3 className="text-sm font-semibold">Pilih dampak yang sesuai</h3><dl className="grid gap-3 sm:grid-cols-2"><div className="rounded-lg border p-4"><dt className="flex items-start gap-3 font-semibold"><Ban className="mt-0.5 size-5 shrink-0 text-destructive" aria-hidden="true" />Blokir transaksi</dt><dd className="mt-1 pl-8 text-sm leading-relaxed text-muted-foreground">Hanya menghentikan pembayaran pelanggan baru. Login, riwayat, dan pembelian Kredit tetap tersedia.</dd></div><div className="rounded-lg border p-4"><dt className="flex items-start gap-3 font-semibold"><LockKeyhole className="mt-0.5 size-5 shrink-0 text-destructive" aria-hidden="true" />Pembekuan akses akun</dt><dd className="mt-1 pl-8 text-sm leading-relaxed text-muted-foreground">Mencabut semua sesi serta menolak API key dan pembelian Kredit baru. Membuka pembekuan memerlukan login baru; sesi lama tidak dipulihkan.</dd></div></dl><p className="flex items-start gap-2 text-xs leading-relaxed text-muted-foreground"><Info className="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />Penyelesaian transaksi aktif, saldo, dan riwayat tetap dipertahankan pada kedua tindakan.</p></section>
        <FieldGroup><Field data-disabled={locked} data-invalid={!!error?.fields.reason}>
          <div className="flex items-center gap-2"><FieldLabel htmlFor="restriction-reason">Alasan internal</FieldLabel><Badge variant="warning">Wajib</Badge></div><Textarea id="restriction-reason" value={reason} onChange={event => setReason(event.target.value)} disabled={locked} maxLength={1000} rows={3} aria-invalid={!!error?.fields.reason} aria-describedby="restriction-reason-help" placeholder="Masukkan alasan internal tanpa kredensial atau rahasia" />
          <FieldDescription id="restriction-reason-help">{new TextEncoder().encode(reason).length} / 1.000 byte · Wajib, maksimal 1.000 byte tanpa karakter kontrol. Jangan masukkan kredensial atau rahasia.</FieldDescription>{error?.fields.reason && <FieldError>{error.fields.reason}</FieldError>}
        </Field></FieldGroup>
        {draft && <p role="status">Tindakan {restrictionLabels[draft.input.action]} dipertahankan. Pulihkan hasil sebelum membuat tindakan berbeda.</p>}
      </CardContent>
      <CardFooter className="flex flex-wrap gap-3">{draft ? <Button disabled={pending} onClick={() => void submit()}>Ulangi tindakan yang sama</Button> : detail && <>
        {([detail.user.payments_blocked ? "unblock" : "block", detail.user.access_frozen ? "unfreeze" : "freeze"] as RestrictionAction[]).map(action => <AlertDialog key={action} open={confirming === action} onOpenChange={open => setConfirming(open ? action : null)}><AlertDialogTrigger render={<Button variant={action === "block" || action === "freeze" ? "destructive" : "outline"} disabled={locked} />}>{action === "freeze" || action === "unfreeze" ? <LockKeyhole data-icon="inline-start" aria-hidden="true" /> : <Ban data-icon="inline-start" aria-hidden="true" />}{restrictionLabels[action]}</AlertDialogTrigger><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>{restrictionLabels[action]}?</AlertDialogTitle><AlertDialogDescription><span className="break-all">{detail.user.email}</span>. {action === "freeze" ? "Seluruh sesi dicabut; API key dan akses akun ditolak." : action === "unfreeze" ? "Pengguna harus login baru; sesi lama tetap dicabut." : action === "block" ? "Pembayaran pelanggan baru dihentikan; login dan riwayat tetap tersedia." : "Pembayaran pelanggan baru dapat dibuat kembali jika persyaratan lain terpenuhi."} Transaksi aktif, saldo dan riwayat tetap dipertahankan.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel>Batal</AlertDialogCancel><AlertDialogAction variant={action === "block" || action === "freeze" ? "destructive" : "default"} onClick={() => { setConfirming(null); void submit(action) }}>Ya, lanjutkan</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>)}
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
