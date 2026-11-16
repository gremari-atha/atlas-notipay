import { useEffect, useRef, useState, type FormEvent } from "react"
import { useLocation } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { DetailSection } from "@/components/detail-section"
import { PaymentList } from "@/components/payment-list"
import { statusLabel } from "@/components/payment"
import { paymentFilterNames, type PaymentFilters, type PaymentSearch } from "@/lib/payment-search"
import type { Payment } from "@/lib/payment"

type PaymentPage = { items: Payment[]; next_cursor: string }
const labels: Record<string, string> = { kind: "Jenis transaksi", merchant_code: "Merchant", status: "Status", id: "ID transaksi", reference_id: "Reference ID", created_from: "Dibuat sejak", created_before: "Dibuat sebelum" }
const historyStatus = { active: "Aktif (menunggu dan pengecekan)", ...statusLabel }
const statusNames = new Map(Object.entries(historyStatus))
const kindNames = new Map([["payment", "Pembayaran pelanggan"], ["credit_purchase", "Pembelian Kredit"]])
const localWIB = (value?: string) => value ? value.replace(/\+07:00$/, "").slice(0, 16) : ""

export function PaymentHistory({ initialFilters = {}, onSearch }: { initialFilters?: PaymentSearch; onSearch: (search: PaymentSearch) => void }) {
  const { cursors = [""], ...filters } = initialFilters
  const href = useLocation({ select: location => location.href })
  const [page, setPage] = useState<PaymentPage | null>(null)
  const [pending, setPending] = useState(true)
  const [error, setError] = useState("")
  const [revision, setRevision] = useState(0)
  const request = useRef<AbortController | null>(null)
  const form = useRef<HTMLFormElement>(null)
  const key = JSON.stringify(initialFilters)

  useEffect(() => {
    request.current?.abort()
    const controller = new AbortController()
    request.current = controller
    setPending(true); setError(""); setPage(null)
    const { cursors = [""], ...values }: PaymentSearch = JSON.parse(key)
    const query = new URLSearchParams({ ...values, limit: "10", cursor: cursors[cursors.length - 1] })
    void (async () => {
      try {
        const response = await fetch(`/api/v1/dashboard/transactions?${query}`, { credentials: "same-origin", cache: "no-store", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]) })
        const body = await response.json()
        if (!response.ok) throw new Error(body.error?.message ?? "Riwayat belum dapat dimuat.")
        if (!controller.signal.aborted) setPage(body.data)
      } catch (caught) {
        if (!controller.signal.aborted) setError(caught instanceof Error && caught.name === "Error" ? caught.message : "Koneksi bermasalah. Coba muat riwayat lagi.")
      } finally { if (!controller.signal.aborted) setPending(false) }
    })()
    return () => controller.abort()
  }, [key, revision])

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const values: PaymentFilters = {}
    const data = new FormData(event.currentTarget)
    for (const name of paymentFilterNames) {
      const raw = data.get(name)
      if (typeof raw !== "string" || raw === "") continue
      // datetime-local deliberately means WIB, regardless of browser timezone.
      values[name] = name === "created_from" || name === "created_before" ? `${raw.length === 16 ? `${raw}:00` : raw}+07:00` : raw
    }
    if (JSON.stringify(values) === key) setRevision(value => value + 1)
    else onSearch(values)
  }
  return <>
    <Card>
      <CardHeader><CardTitle>Cari transaksi</CardTitle><CardDescription>Waktu dalam WIB. Kode Merchant, ID, dan referensi dicocokkan tepat.</CardDescription></CardHeader>
      <CardContent><form ref={form} key={key} onSubmit={search}><FieldGroup>
        <FieldGroup className="sm:grid sm:grid-cols-3">
          <Field data-disabled={pending}><FieldLabel htmlFor="history-merchant_code">Kode Merchant</FieldLabel><Input id="history-merchant_code" name="merchant_code" defaultValue={filters.merchant_code ?? ""} maxLength={64} disabled={pending} /></Field>
          <Field data-disabled={pending}><FieldLabel htmlFor="history-kind">Jenis transaksi</FieldLabel><NativeSelect id="history-kind" name="kind" defaultValue={filters.kind ?? ""} disabled={pending}><NativeSelectOption value="">Semua jenis</NativeSelectOption>{Array.from(kindNames, ([value, label]) => <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>)}</NativeSelect></Field>
          <Field data-disabled={pending}><FieldLabel htmlFor="history-status">Status</FieldLabel><NativeSelect id="history-status" name="status" defaultValue={filters.status ?? ""} disabled={pending}><NativeSelectOption value="">Semua status</NativeSelectOption>{Object.entries(historyStatus).map(([value, label]) => <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>)}</NativeSelect></Field>
        </FieldGroup>
        <DetailSection title="Filter lanjutan" defaultOpen={!!(filters.id || filters.reference_id || filters.created_from || filters.created_before)}>
          <FieldGroup className="sm:grid sm:grid-cols-2">
            {[{ name: "id", label: "ID transaksi" }, { name: "reference_id", label: "Reference ID" }].map(field => <Field key={field.name} data-disabled={pending}><FieldLabel htmlFor={`history-${field.name}`}>{field.label}</FieldLabel><Input id={`history-${field.name}`} name={field.name} defaultValue={filters[field.name as keyof PaymentFilters] ?? ""} maxLength={128} disabled={pending} /></Field>)}
            <Field data-disabled={pending}><FieldLabel htmlFor="history-from">Dibuat sejak (WIB, inklusif)</FieldLabel><Input id="history-from" name="created_from" defaultValue={localWIB(filters.created_from)} type="datetime-local" disabled={pending} /></Field>
            <Field data-disabled={pending}><FieldLabel htmlFor="history-before">Dibuat sebelum (WIB, eksklusif)</FieldLabel><Input id="history-before" name="created_before" defaultValue={localWIB(filters.created_before)} type="datetime-local" disabled={pending} /></Field>
          </FieldGroup>
          <FieldDescription>Reference ID dapat dipakai beberapa percobaan pembayaran; bukan pencarian sebagian teks.</FieldDescription>
        </DetailSection>
        <div className="flex flex-wrap gap-3"><Button type="submit" disabled={pending}>Cari transaksi</Button><Button type="button" variant="outline" disabled={pending} onClick={() => { form.current?.reset(); if (key === "{}") setRevision(value => value + 1); else onSearch({}) }}>Reset filter</Button></div>
      </FieldGroup></form></CardContent>
    </Card>
    <div aria-label="Filter aktif" className="flex flex-wrap gap-2">{Object.keys(filters).length === 0 ? <p className="text-sm text-muted-foreground">Tanpa filter aktif.</p> : Object.entries(filters).map(([key, value]) => <Badge key={key} variant="outline" className="max-w-full whitespace-normal break-all">{labels[key]}: {key === "status" ? statusNames.get(value) : key === "kind" ? kindNames.get(value) : value}</Badge>)}</div>
    {pending && <p role="status">Memuat riwayat transaksi…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Riwayat belum dapat dimuat</AlertTitle><AlertDescription>{error}<Button variant="outline" onClick={() => setRevision(value => value + 1)}>Coba lagi</Button></AlertDescription></Alert>}
    {page && <section aria-label="Hasil pencarian" className="flex min-w-0 flex-col gap-4">
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{Object.keys(filters).length ? "Tidak ada transaksi sesuai filter" : "Belum ada transaksi"}</EmptyTitle><EmptyDescription>Riwayat Merchant arsip tetap dapat dicari.</EmptyDescription></EmptyHeader><EmptyContent>{Object.keys(filters).length ? <Button variant="outline" onClick={() => onSearch({})}>Hapus filter</Button> : <a href="/transaksi/baru" className="underline">Buat pembayaran pertama</a>}</EmptyContent></Empty> : <PaymentList payments={page.items} returnTo={href} />}
      <nav aria-label="Halaman riwayat" className="flex flex-wrap items-center gap-3"><Button variant="outline" disabled={cursors.length === 1} onClick={() => onSearch({ ...filters, cursors: cursors.slice(0, -1) })}>Halaman sebelumnya</Button><p>Halaman {cursors.length}</p><Button variant="outline" disabled={!page.next_cursor} onClick={() => onSearch({ ...filters, cursors: [...cursors, page.next_cursor] })}>Halaman berikutnya</Button></nav>
      <p className="text-sm text-muted-foreground">10 transaksi per halaman, terbaru dahulu.</p>
    </section>}
  </>
}
