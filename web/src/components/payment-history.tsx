import { useEffect, useRef, useState, type FormEvent } from "react"
import { Link } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { rupiah, statusLabel } from "@/components/payment"
import type { Payment } from "@/lib/payment"

type FilterName = "kind" | "merchant_code" | "id" | "reference_id" | "status" | "created_from" | "created_before"
type Filters = Partial<Record<FilterName, string>>
type PaymentPage = { items: Payment[]; next_cursor: string }
const labels: Record<string, string> = { kind: "Jenis transaksi", merchant_code: "Merchant", status: "Status", id: "ID transaksi", reference_id: "Reference ID", created_from: "Dibuat sejak", created_before: "Dibuat sebelum" }
const historyStatus = { active: "Aktif (menunggu dan pengecekan)", ...statusLabel }
const statusNames = new Map(Object.entries(historyStatus))
const kindNames = new Map([["payment", "Pembayaran pelanggan"], ["credit_purchase", "Pembelian Kredit"]])

export function PaymentHistory({ initialFilters = {} }: { initialFilters?: Pick<Filters, "kind" | "status"> }) {
  const { kind = "", status = "" } = initialFilters
  const [selectedKind, setSelectedKind] = useState(kind)
  const [selectedStatus, setSelectedStatus] = useState(status)
  const [page, setPage] = useState<PaymentPage | null>(null)
  const [filters, setFilters] = useState<Filters>({})
  const [cursors, setCursors] = useState([""])
  const [pending, setPending] = useState(true)
  const [error, setError] = useState("")
  const form = useRef<HTMLFormElement>(null)
  const request = useRef<AbortController | null>(null)

  async function load(values: Filters, stack: string[]) {
    request.current?.abort()
    const controller = new AbortController()
    request.current = controller
    setPending(true); setError(""); setPage(null); setFilters(values); setCursors(stack)
    const query = new URLSearchParams({ ...values, limit: "10", cursor: stack[stack.length - 1] })
    try {
      const response = await fetch(`/api/v1/dashboard/transactions?${query}`, { credentials: "same-origin", cache: "no-store", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]) })
      const body = await response.json()
      if (!response.ok) throw new Error(body.error?.message ?? "Riwayat belum dapat dimuat.")
      if (!controller.signal.aborted) setPage(body.data)
    } catch (caught) {
      if (!controller.signal.aborted) setError(caught instanceof Error && caught.name === "Error" ? caught.message : "Koneksi bermasalah. Coba muat riwayat lagi; ini bukan daftar kosong.")
    } finally { if (!controller.signal.aborted) setPending(false) }
  }
  useEffect(() => {
    setSelectedKind(kind); setSelectedStatus(status)
    const initial: Filters = {}
    if (kind) initial.kind = kind
    if (status) initial.status = status
    void load(initial, [""])
    return () => request.current?.abort()
  }, [kind, status])

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const values: Filters = {}
    const data = new FormData(event.currentTarget)
    for (const key of ["kind", "merchant_code", "id", "reference_id", "status"] as const) {
      const value = data.get(key)
      if (typeof value === "string" && value !== "") values[key] = value
    }
    for (const key of ["created_from", "created_before"] as const) {
      const local = data.get(key)
      // datetime-local deliberately means WIB, regardless of browser timezone.
      if (typeof local === "string" && local !== "") values[key] = `${local.length === 16 ? `${local}:00` : local}+07:00`
    }
    void load(values, [""])
  }
  return <>
    <Card>
      <CardHeader><CardTitle>Cari transaksi</CardTitle><CardDescription>Semua filter digabungkan. Reference ID boleh dipakai beberapa percobaan pembayaran. Waktu dibuat ditampilkan dalam WIB.</CardDescription></CardHeader>
      <CardContent><form ref={form} onSubmit={search}><FieldGroup className="sm:grid sm:grid-cols-2">
        {[
          { name: "merchant_code", label: "Kode Merchant", max: 64 },
          { name: "id", label: "ID transaksi", max: 128 },
          { name: "reference_id", label: "Reference ID", max: 128 },
        ].map(field => <Field key={field.name} data-disabled={pending}><FieldLabel htmlFor={`history-${field.name}`}>{field.label}</FieldLabel><Input id={`history-${field.name}`} name={field.name} maxLength={field.max} disabled={pending} /><FieldDescription>Pencocokan tepat, bukan sebagian teks.</FieldDescription></Field>)}
        <Field data-disabled={pending}><FieldLabel htmlFor="history-kind">Jenis transaksi</FieldLabel><NativeSelect id="history-kind" name="kind" value={selectedKind} onChange={event => setSelectedKind(event.target.value)} disabled={pending}><NativeSelectOption value="">Semua jenis</NativeSelectOption>{Array.from(kindNames, ([value, label]) => <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>)}</NativeSelect></Field>
        <Field data-disabled={pending}><FieldLabel htmlFor="history-status">Status</FieldLabel><NativeSelect id="history-status" name="status" value={selectedStatus} onChange={event => setSelectedStatus(event.target.value)} disabled={pending}><NativeSelectOption value="">Semua status</NativeSelectOption>{Object.entries(historyStatus).map(([value, label]) => <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>)}</NativeSelect></Field>
        <Field data-disabled={pending}><FieldLabel htmlFor="history-from">Dibuat sejak (WIB, inklusif)</FieldLabel><Input id="history-from" name="created_from" type="datetime-local" disabled={pending} /></Field>
        <Field data-disabled={pending}><FieldLabel htmlFor="history-before">Dibuat sebelum (WIB, eksklusif)</FieldLabel><Input id="history-before" name="created_before" type="datetime-local" disabled={pending} /></Field>
        <div className="flex flex-wrap gap-3 sm:col-span-2"><Button type="submit" disabled={pending}>Cari transaksi</Button><Button type="button" variant="outline" disabled={pending} onClick={() => { form.current?.reset(); setSelectedKind(""); setSelectedStatus(""); void load({}, [""]) }}>Reset filter</Button></div>
      </FieldGroup></form></CardContent>
    </Card>
    <div aria-label="Filter aktif" className="flex flex-wrap gap-2">{Object.keys(filters).length === 0 ? <p>Tanpa filter aktif.</p> : Object.entries(filters).map(([key, value]) => <Badge key={key} variant="outline" className="max-w-full whitespace-normal break-all">{labels[key]}: {key === "status" ? statusNames.get(value) : key === "kind" ? kindNames.get(value) : value}</Badge>)}</div>
    {pending && <p role="status">Memuat riwayat transaksi…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Riwayat belum dapat dimuat</AlertTitle><AlertDescription>{error}<Button variant="outline" onClick={() => void load(filters, cursors)}>Coba lagi</Button></AlertDescription></Alert>}
    {page && <section aria-label="Hasil pencarian" className="flex min-w-0 flex-col gap-4">
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{Object.keys(filters).length ? "Tidak ada transaksi sesuai filter" : "Belum ada transaksi"}</EmptyTitle><EmptyDescription>Ubah atau reset filter untuk melihat riwayat lain. Merchant yang diarsipkan tetap dapat dicari.</EmptyDescription></EmptyHeader></Empty> : <ul className="flex min-w-0 flex-col gap-3">{page.items.map(payment => <li key={payment.id}><Card>
        <CardHeader><CardTitle>{payment.merchant_name} · {rupiah(payment.total)}</CardTitle><CardDescription>{statusLabel[payment.status]} · {new Date(payment.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</CardDescription></CardHeader>
        <CardContent className="flex min-w-0 flex-col gap-3"><p className="break-all">Merchant: {payment.merchant_code} · Reference ID: {payment.reference_id || "Tidak diisi"}</p><Link to="/transaksi/$id" params={{ id: payment.id }} className="break-all underline">Detail transaksi {payment.id}</Link></CardContent>
      </Card></li>)}</ul>}
      <nav aria-label="Halaman riwayat" className="flex flex-wrap items-center gap-3"><Button variant="outline" disabled={cursors.length === 1} onClick={() => void load(filters, cursors.slice(0, -1))}>Halaman sebelumnya</Button><p>Halaman {cursors.length}</p><Button variant="outline" disabled={!page.next_cursor} onClick={() => void load(filters, [...cursors, page.next_cursor])}>Halaman berikutnya</Button></nav>
      <p className="text-sm text-muted-foreground">10 transaksi per halaman, terbaru dahulu. Transaksi baru tidak menggeser halaman berikutnya; cari ulang untuk melihat yang terbaru. Status dapat berubah selama penelusuran.</p>
    </section>}
  </>
}
