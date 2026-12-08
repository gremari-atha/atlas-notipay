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
import { formatDateTime, inputWIB } from "@/lib/date-format"
import type { Merchant } from "@/lib/merchant"
import { calendarBounds, periodBounds } from "@/lib/payment-period"
import { ChevronLeft, ChevronRight, Info, RotateCcw, Search } from "lucide-react"
import { LoadingState } from "@/components/loading-state"

type PaymentPage = { items: Payment[]; next_cursor: string }
const labels: Record<string, string> = { kind: "Jenis transaksi", merchant_code: "Merchant", status: "Status", id: "ID transaksi", reference_id: "Reference ID", created_from: "Dibuat sejak", created_before: "Dibuat sebelum" }
const historyStatus = { active: "Aktif (menunggu dan pengecekan)", ...statusLabel }
const statusNames = new Map(Object.entries(historyStatus))
const kindNames = new Map([["payment", "Pembayaran pelanggan"], ["credit_purchase", "Pembelian Kredit"]])
const localWIB = inputWIB

export function PaymentHistory({ initialFilters = {}, onSearch }: { initialFilters?: PaymentSearch; onSearch: (search: PaymentSearch) => void }) {
  const { cursors = [""], ...filters } = initialFilters
  const href = useLocation({ select: location => location.href })
  const [page, setPage] = useState<PaymentPage | null>(null)
  const [pending, setPending] = useState(true)
  const [error, setError] = useState("")
  const [revision, setRevision] = useState(0)
  const [merchants, setMerchants] = useState<Merchant[]>([])
  const [merchantError, setMerchantError] = useState("")
  const [merchantLoading, setMerchantLoading] = useState(true)
  const [merchantRevision, setMerchantRevision] = useState(0)
  const [period, setPeriod] = useState("keep")
  const request = useRef<AbortController | null>(null)
  const form = useRef<HTMLFormElement>(null)
  const key = JSON.stringify(initialFilters)
  useEffect(() => { setPeriod("keep") }, [key])
  useEffect(() => {
    const controller = new AbortController()
    setMerchantLoading(true); setMerchantError("")
    void (async () => {
      try {
        const items: Merchant[] = []
        let after = ""
        do {
          const response = await fetch(`/api/v1/dashboard/merchants${after ? `?after=${encodeURIComponent(after)}` : ""}`, { cache: "no-store", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]) })
          if (!response.ok) throw new Error()
          const page: Merchant[] = (await response.json()).data
          items.push(...page)
          if (page.length < 100) break
          const next = page.at(-1)!.id
          if (next === after) throw new Error()
          after = next
        } while (after)
        if (!controller.signal.aborted) setMerchants(items)
      } catch { if (!controller.signal.aborted) setMerchantError("Pilihan Merchant belum dapat dimuat. Filter tersimpan tetap berlaku.") }
      finally { if (!controller.signal.aborted) setMerchantLoading(false) }
    })()
    return () => controller.abort()
  }, [merchantRevision])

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
    if (merchantLoading) return
    const values: PaymentFilters = {}
    const data = new FormData(event.currentTarget)
    for (const name of paymentFilterNames) {
      const raw = data.get(name)
      if (typeof raw !== "string" || raw === "") continue
      // datetime-local deliberately means WIB, regardless of browser timezone.
      values[name] = name === "created_from" || name === "created_before" ? raw === localWIB(filters[name]) ? filters[name] : `${raw.length === 16 ? `${raw}:00` : raw}+07:00` : raw
    }
    if (period !== "keep") {
      delete values.created_from; delete values.created_before
      if (["today", "week", "month"].includes(period)) Object.assign(values, periodBounds(period))
      if (period === "custom") Object.assign(values, calendarBounds(String(data.get("date_from") ?? ""), String(data.get("date_through") ?? "")))
    }
    if (JSON.stringify(values) === key) setRevision(value => value + 1)
    else onSearch(values)
  }
  return <>
    <Card>
      <CardHeader><CardTitle><span className="flex items-center gap-2"><Search className="size-4 text-muted-foreground" aria-hidden="true" />Cari transaksi</span></CardTitle><CardDescription>Temukan pembayaran berdasarkan Merchant, status, dan waktu dibuat (WIB).</CardDescription></CardHeader>
      <CardContent><form ref={form} key={key} onSubmit={search}><FieldGroup>
        <FieldGroup className="sm:grid sm:grid-cols-3">
          <Field data-disabled={pending || merchantLoading}><FieldLabel htmlFor="history-merchant_code">Merchant</FieldLabel><NativeSelect className="max-w-full" id="history-merchant_code" name="merchant_code" defaultValue={filters.merchant_code ?? ""} disabled={pending || merchantLoading}><NativeSelectOption value="">Semua Merchant</NativeSelectOption>{filters.merchant_code && !merchants.some(item => item.code === filters.merchant_code) && <NativeSelectOption value={filters.merchant_code}>{filters.merchant_code} (filter tersimpan)</NativeSelectOption>}{merchants.map(item => <NativeSelectOption key={item.id} value={item.code}>{item.name} ({item.code}){item.archived ? " · Diarsipkan" : ""}</NativeSelectOption>)}</NativeSelect>{merchantLoading && <FieldDescription>Memuat pilihan Merchant…</FieldDescription>}</Field>
          <Field data-disabled={pending}><FieldLabel htmlFor="history-status">Status</FieldLabel><NativeSelect id="history-status" name="status" defaultValue={filters.status ?? ""} disabled={pending}><NativeSelectOption value="">Semua status</NativeSelectOption>{Object.entries(historyStatus).map(([value, label]) => <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>)}</NativeSelect></Field>
          <Field data-disabled={pending}><FieldLabel htmlFor="history-period">Periode dibuat</FieldLabel><NativeSelect id="history-period" value={period} onChange={event => setPeriod(event.target.value)} disabled={pending}><NativeSelectOption value="keep">{filters.created_from || filters.created_before ? "Rentang tersimpan" : "Semua waktu"}</NativeSelectOption><NativeSelectOption value="all">Semua waktu</NativeSelectOption><NativeSelectOption value="today">Hari ini</NativeSelectOption><NativeSelectOption value="week">7 hari terakhir</NativeSelectOption><NativeSelectOption value="month">Bulan ini</NativeSelectOption><NativeSelectOption value="custom">Pilih tanggal</NativeSelectOption></NativeSelect></Field>
        </FieldGroup>
        {merchantError && <Alert><AlertTitle>Pilihan Merchant belum tersedia</AlertTitle><AlertDescription>{merchantError}<Button type="button" variant="outline" onClick={() => setMerchantRevision(value => value + 1)}>Coba muat Merchant</Button></AlertDescription></Alert>}
        {period === "custom" && <FieldGroup className="sm:grid sm:grid-cols-2"><Field><FieldLabel htmlFor="history-date-from">Dari tanggal (WIB)</FieldLabel><Input id="history-date-from" name="date_from" type="date" required disabled={pending} /></Field><Field><FieldLabel htmlFor="history-date-through">Sampai tanggal (WIB)</FieldLabel><Input id="history-date-through" name="date_through" type="date" required disabled={pending} /><FieldDescription>Termasuk seluruh hari yang dipilih.</FieldDescription></Field></FieldGroup>}
        <DetailSection title="Filter lanjutan" defaultOpen={!!(filters.id || filters.reference_id || filters.created_from || filters.created_before)}>
          <FieldGroup className="sm:grid sm:grid-cols-2">
            <Field data-disabled={pending}><FieldLabel htmlFor="history-kind">Jenis transaksi</FieldLabel><NativeSelect id="history-kind" name="kind" defaultValue={filters.kind ?? ""} disabled={pending}><NativeSelectOption value="">Semua jenis</NativeSelectOption>{Array.from(kindNames, ([value, label]) => <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>)}</NativeSelect></Field>
            {[{ name: "id", label: "ID transaksi" }, { name: "reference_id", label: "Reference ID" }].map(field => <Field key={field.name} data-disabled={pending}><FieldLabel htmlFor={`history-${field.name}`}>{field.label}</FieldLabel><Input id={`history-${field.name}`} name={field.name} defaultValue={filters[field.name as keyof PaymentFilters] ?? ""} maxLength={128} disabled={pending} /></Field>)}
            <Field data-disabled={pending}><FieldLabel htmlFor="history-from">Dibuat sejak (WIB, inklusif)</FieldLabel><Input id="history-from" name="created_from" defaultValue={localWIB(filters.created_from)} type="datetime-local" disabled={pending} /></Field>
            <Field data-disabled={pending}><FieldLabel htmlFor="history-before">Dibuat sebelum (WIB, eksklusif)</FieldLabel><Input id="history-before" name="created_before" defaultValue={localWIB(filters.created_before)} type="datetime-local" disabled={pending} /></Field>
          </FieldGroup>
          <FieldDescription>Reference ID dapat dipakai beberapa percobaan pembayaran; bukan pencarian sebagian teks.</FieldDescription>
        </DetailSection>
        <div className="flex flex-wrap gap-2"><Button type="submit" disabled={pending || merchantLoading}><Search data-icon="inline-start" aria-hidden="true" />Cari transaksi</Button><Button type="button" variant="outline" disabled={pending} onClick={() => { form.current?.reset(); setPeriod("keep"); if (key === "{}") setRevision(value => value + 1); else onSearch({}) }}><RotateCcw data-icon="inline-start" aria-hidden="true" />Reset filter</Button></div>
      </FieldGroup></form></CardContent>
    </Card>
    <div aria-label="Filter aktif" className="flex flex-wrap gap-2">{Object.keys(filters).length === 0 ? <p className="flex items-center gap-2 text-xs text-muted-foreground"><Info className="size-3.5" aria-hidden="true" />Tanpa filter aktif.</p> : Object.entries(filters).map(([key, value]) => <Badge key={key} variant="outline" className="max-w-full whitespace-normal break-all">{labels[key]}: {key === "status" ? statusNames.get(value) : key === "kind" ? kindNames.get(value) : key.startsWith("created_") ? formatDateTime(value) : key === "merchant_code" ? merchants.find(item => item.code === value)?.name ?? value : value}<Button size="sm" variant="ghost" disabled={pending} aria-label={`Hapus filter ${labels[key]}`} onClick={() => { const next = { ...filters }; delete next[key as keyof PaymentFilters]; onSearch(next) }}>×</Button></Badge>)}</div>
    {pending && <LoadingState label="Memuat riwayat transaksi…" />}
    {error && <Alert variant="destructive"><AlertTitle>Riwayat belum dapat dimuat</AlertTitle><AlertDescription>{error}<Button variant="outline" onClick={() => setRevision(value => value + 1)}>Coba lagi</Button></AlertDescription></Alert>}
    {page && <section aria-label="Hasil pencarian" className="flex min-w-0 flex-col gap-4">
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{Object.keys(filters).length ? "Tidak ada transaksi sesuai filter" : "Belum ada transaksi"}</EmptyTitle><EmptyDescription>Riwayat Merchant arsip tetap dapat dicari.</EmptyDescription></EmptyHeader><EmptyContent>{Object.keys(filters).length ? <Button variant="outline" onClick={() => onSearch({})}>Hapus filter</Button> : <a href="/transaksi/baru" className="underline">Buat pembayaran pertama</a>}</EmptyContent></Empty> : <PaymentList table payments={page.items} returnTo={href} />}
      <div className="flex flex-wrap items-center justify-between gap-3"><p className="text-xs text-muted-foreground">{page.items.length} transaksi ditampilkan · maksimal 10 per halaman, terbaru dahulu.</p><nav aria-label="Halaman riwayat" className="flex flex-wrap items-center gap-2"><Button variant="outline" disabled={cursors.length === 1} onClick={() => onSearch({ ...filters, cursors: cursors.slice(0, -1) })}><ChevronLeft data-icon="inline-start" aria-hidden="true" />Halaman sebelumnya</Button><p className="rounded-md border bg-muted px-3 py-1.5 text-xs">Halaman {cursors.length}</p><Button variant="outline" disabled={!page.next_cursor} onClick={() => onSearch({ ...filters, cursors: [...cursors, page.next_cursor] })}>Halaman berikutnya<ChevronRight data-icon="inline-end" aria-hidden="true" /></Button></nav></div>
    </section>}
  </>
}
