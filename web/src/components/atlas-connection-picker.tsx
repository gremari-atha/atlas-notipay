import { useRef, useState } from "react"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { adminRequest } from "@/lib/admin-request"
import type { AdminUser, UserPage } from "@/lib/admin-credit-grant"
import { connectionStatus } from "@/components/provider-connection"

type Candidate = {
  id: string; provider: string; owner_id: string; owner_email: string
  status: keyof typeof connectionStatus; auth_state: string
  source_merchant_id: string; source_store_id: string
  eligible: boolean; unready_reason: string; merchant_codes: string[]
}
type CandidatePage = { items: Candidate[]; next_cursor: string }
export type InternalSelection = { id: string; ownerID: string; email: string; confirmed: boolean }

export function AtlasConnectionPicker({ disabled, onChange }: { disabled: boolean; onChange: (selection: InternalSelection | null) => void }) {
  const [query, setQuery] = useState("")
  const [users, setUsers] = useState<UserPage | null>(null)
  const [owner, setOwner] = useState<AdminUser | null>(null)
  const [connections, setConnections] = useState<CandidatePage | null>(null)
  const [selected, setSelected] = useState<Candidate | null>(null)
  const [confirmed, setConfirmed] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const generation = useRef(0)

  async function search(cursor = "") {
    const current = ++generation.current
    setBusy(true); setError("")
    setUsers(null); setOwner(null); setConnections(null); setSelected(null); setConfirmed(false); onChange(null)
    try {
      const result = await adminRequest<UserPage>(`users?q=${encodeURIComponent(query.trim())}${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`)
      if (generation.current === current) setUsers(result)
    } catch (error) { if (generation.current === current) setError(error instanceof Error ? error.message : "Pencarian belum tersedia.") }
    finally { if (generation.current === current) setBusy(false) }
  }
  async function chooseOwner(id: string, after = "") {
    if (!id) { ++generation.current; setOwner(null); setConnections(null); setSelected(null); setConfirmed(false); onChange(null); return }
    const user = users?.items.find(user => user.id === id) ?? owner
    if (!user) return
    const current = ++generation.current
    setOwner(user); setBusy(true); setError(""); setSelected(null); setConfirmed(false); onChange(null)
    if (!after) setConnections(null)
    try {
      const result = await adminRequest<CandidatePage>(`users/${encodeURIComponent(id)}/provider-connections${after ? `?after=${encodeURIComponent(after)}` : ""}`)
      if (generation.current === current) setConnections(result)
    } catch (error) { if (generation.current === current) setError(error instanceof Error ? error.message : "Koneksi belum dapat dimuat.") }
    finally { if (generation.current === current) setBusy(false) }
  }
  return <FieldGroup>
    <Field data-disabled={disabled || busy}>
      <FieldLabel htmlFor="atlas-internal-search">Email akun internal</FieldLabel>
      <Input id="atlas-internal-search" value={query} disabled={disabled || busy} onChange={event => setQuery(event.target.value)} onKeyDown={event => { if (event.key === "Enter") { event.preventDefault(); if (query.trim()) void search() } }} />
      <Button type="button" variant="outline" disabled={disabled || busy || !query.trim()} onClick={() => void search()}>Cari akun internal</Button>
    </Field>
    {users && <Field data-disabled={disabled || busy}>
      <FieldLabel htmlFor="atlas-internal-owner">Pilih akun internal</FieldLabel>
      <NativeSelect id="atlas-internal-owner" value={owner?.id ?? ""} disabled={disabled || busy} onChange={event => void chooseOwner(event.target.value)}>
        <NativeSelectOption value="">Pilih akun secara eksplisit</NativeSelectOption>
        {users.items.map(user => <NativeSelectOption key={user.id} value={user.id}>{user.email}</NativeSelectOption>)}
      </NativeSelect>
      {!users.items.length && <FieldDescription>Akun tidak ditemukan. Periksa email lalu cari kembali.</FieldDescription>}
      {users.next_cursor && <Button type="button" variant="outline" disabled={disabled || busy} onClick={() => void search(users.next_cursor)}>Akun berikutnya</Button>}
    </Field>}
    {connections && <Field data-disabled={disabled || busy}>
      <FieldLabel htmlFor="atlas-internal-connection">Pilih koneksi GoPay</FieldLabel>
      <NativeSelect id="atlas-internal-connection" value={selected?.id ?? ""} disabled={disabled || busy} onChange={event => {
        const connection = connections.items.find(item => item.id === event.target.value) ?? null
        setSelected(connection); setConfirmed(false)
        onChange(connection ? { id: connection.id, ownerID: connection.owner_id, email: connection.owner_email, confirmed: false } : null)
      }}>
        <NativeSelectOption value="">Pilih koneksi secara eksplisit</NativeSelectOption>
        {connections.items.map(connection => <NativeSelectOption key={connection.id} value={connection.id} disabled={!connection.eligible}>{connection.source_merchant_id || connection.id} · {connectionStatus[connection.status]}{connection.eligible ? "" : " · belum siap"}</NativeSelectOption>)}
      </NativeSelect>
      {!connections.items.length && <FieldDescription>Belum ada koneksi GoPay. Hubungkan melalui akun Pengguna internal terlebih dahulu.</FieldDescription>}
      {connections.items.filter(item => !item.eligible).map(item => <FieldDescription key={item.id}>{item.source_merchant_id || item.id}: {item.unready_reason}</FieldDescription>)}
      {connections.next_cursor && owner && <Button type="button" variant="outline" disabled={disabled || busy} onClick={() => void chooseOwner(owner.id, connections.next_cursor)}>Koneksi berikutnya</Button>}
    </Field>}
    {selected && <>
      <p className="break-words">{selected.owner_email} · GoPay · Merchant {selected.source_merchant_id}{selected.source_store_id ? ` · Outlet ${selected.source_store_id}` : ""}</p>
      <p>Kondisi: {connectionStatus[selected.status]} · Sesi: {selected.auth_state}. Dipakai oleh: {selected.merchant_codes.join(", ") || "belum ada Merchant Pengguna"}.</p>
      <Field data-disabled={disabled || busy}>
        <FieldLabel htmlFor="atlas-internal-confirmation">Konfirmasi penggunaan koneksi</FieldLabel>
        <FieldDescription>Dana pembelian Kredit diterima akun GoPay ini. Gangguan sesi memengaruhi kedua penggunaan. Kesiapan sesi bukan bukti kepemilikan QRIS.</FieldDescription>
        <NativeSelect id="atlas-internal-confirmation" value={confirmed ? "confirmed" : ""} disabled={disabled || busy} onChange={event => {
          const value = event.target.value === "confirmed"
          setConfirmed(value); onChange({ id: selected.id, ownerID: selected.owner_id, email: selected.owner_email, confirmed: value })
        }}>
          <NativeSelectOption value="">Belum dikonfirmasi</NativeSelectOption>
          <NativeSelectOption value="confirmed">Saya mengendalikan akun ini dan QRIS sesuai tujuan penerimaan</NativeSelectOption>
        </NativeSelect>
      </Field>
    </>}
    {busy && <p role="status">Memuat pilihan…</p>}
    {error && <FieldError>{error}</FieldError>}
  </FieldGroup>
}

export function AtlasDedicatedPicker({ disabled, onSelect }: { disabled: boolean; onSelect: (id: string) => void }) {
  const [page, setPage] = useState<CandidatePage | null>(null)
  const [selected, setSelected] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  async function load(after = "") {
    setBusy(true); setError(""); setSelected(""); onSelect(""); setPage(null)
    try { setPage(await adminRequest<CandidatePage>(`atlas-connections${after ? `?after=${encodeURIComponent(after)}` : ""}`)) }
    catch (error) { setError(error instanceof Error ? error.message : "Koneksi Atlas belum tersedia.") }
    finally { setBusy(false) }
  }
  return <FieldGroup>
    <Button type="button" variant="outline" disabled={disabled || busy} onClick={() => void load()}>Pilih koneksi khusus Atlas yang tersedia</Button>
    {page && <Field data-disabled={disabled || busy}><FieldLabel htmlFor="atlas-dedicated-choice">Koneksi khusus Atlas tersimpan</FieldLabel>
      <NativeSelect id="atlas-dedicated-choice" value={selected} disabled={disabled || busy} onChange={event => { setSelected(event.target.value); onSelect(event.target.value) }}>
        <NativeSelectOption value="">Pilih koneksi</NativeSelectOption>
        {page.items.map(item => <NativeSelectOption key={item.id} value={item.id}>{item.source_merchant_id || item.id} · {connectionStatus[item.status]} · {item.auth_state}</NativeSelectOption>)}
      </NativeSelect>
      {!page.items.length && <FieldDescription>Belum ada koneksi khusus Atlas. Hubungkan akun di bawah.</FieldDescription>}
      {page.next_cursor && <Button type="button" variant="outline" disabled={disabled || busy} onClick={() => void load(page.next_cursor)}>Koneksi Atlas berikutnya</Button>}
    </Field>}
    {error && <FieldError>{error}</FieldError>}
  </FieldGroup>
}
