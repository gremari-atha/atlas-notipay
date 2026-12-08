import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { useLocation, useNavigate } from "@tanstack/react-router"
import { RecordTable } from "@/components/record-table"
import { DetailSection } from "@/components/detail-section"
import { LoadingState } from "@/components/loading-state"
import { RefreshCw, Search } from "lucide-react"

type Filter = { name: string; label: string; options?: Record<string, string> }
type Page<T> = { items: T[]; next_cursor: string }

// Reads are cancelable and hide stale results on errors. Lists stay bounded even
// after paging; no ever-growing client-side copy of the platform's history.
export function OperationalList<T>({ endpoint, initial = "", label, fields = [], emptyTitle = "Tidak ada data sesuai filter", columns, urlPrefix, children }: {
  endpoint: string; initial?: string; label: string; fields?: Filter[]; emptyTitle?: string; columns?: string[]; urlPrefix?: string; children: (item: T, index: number, query: string) => ReactNode
}) {
  const location = useLocation()
  const navigate = useNavigate()
  const syncURL = urlPrefix !== undefined && ["/admin/transaksi", "/admin/operasional", "/admin/audit"].includes(location.pathname)
  if (syncURL) {
    const params = new URLSearchParams(initial)
    for (const name of [...fields.map(field => field.name), "cursor"]) {
      const value = (location.search as Record<string, unknown>)[`${urlPrefix}${name}`]
      if (typeof value === "string") params.set(name, value)
    }
    initial = params.toString()
  }
  const [query, setQuery] = useState(initial)
  const [cursors, setCursors] = useState([new URLSearchParams(initial).get("cursor") ?? ""])
  const [reload, setReload] = useState(0)
  const [page, setPage] = useState<Page<T> | null>(null)
  const [pending, setPending] = useState(true)
  const [error, setError] = useState("")
  const form = useRef<HTMLFormElement>(null)
  useEffect(() => {
    setQuery(initial)
    const cursor = new URLSearchParams(initial).get("cursor") ?? ""
    setCursors(current => current.at(-1) === cursor ? current : [cursor])
  }, [initial])
  function publish(params: URLSearchParams) {
    if (!syncURL) return
    void navigate({ to: location.pathname as "/admin/transaksi" | "/admin/operasional" | "/admin/audit", search: previous => {
      const next: Record<string, string> = Object.fromEntries(Object.entries(previous).filter((entry): entry is [string, string] => typeof entry[1] === "string"))
      for (const name of [...fields.map(field => field.name), "cursor"]) {
        delete next[`${urlPrefix}${name}`]
        const value = params.get(name)
        if (value !== null || name !== "cursor") next[`${urlPrefix}${name}`] = value ?? ""
      }
      return next
    }, resetScroll: false })
  }
  function move(stack: string[]) {
    const params = new URLSearchParams(query)
    if (stack.at(-1)) params.set("cursor", stack.at(-1)!); else params.delete("cursor")
    setCursors(stack); publish(params)
  }
  useEffect(() => {
    const controller = new AbortController()
    setPending(true); setError(""); setPage(null)
    const params = new URLSearchParams(query); params.set("cursor", cursors.at(-1)!)
    void (async () => {
      try {
        const response = await fetch(`${endpoint}?${params}`, { cache: "no-store", credentials: "same-origin", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]) })
        const body = await response.json()
        if (!response.ok) throw new Error(body.error?.message ?? "Data belum tersedia.")
        if (!controller.signal.aborted) setPage(body.data)
      } catch (caught) { if (!controller.signal.aborted) setError(caught instanceof Error ? caught.message : "Koneksi bermasalah.") }
      finally { if (!controller.signal.aborted) setPending(false) }
    })()
    return () => controller.abort()
  }, [endpoint, query, cursors, reload])
  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const params = new URLSearchParams(initial)
    const values = new FormData(event.currentTarget)
    for (const field of fields) { const value = String(values.get(field.name) ?? ""); if (value) params.set(field.name, value); else params.delete(field.name) }
    if (endpoint === "/api/v1/admin/audit" && values.get("action_code")) params.set("action", String(values.get("action_code")))
    params.delete("cursor")
    setQuery(params.toString()); setCursors([""]); setReload(value => value + 1)
    publish(params)
  }
  return <section aria-label={label} className="flex min-w-0 flex-col gap-4">
    {fields.length > 0 && <form ref={form} key={initial} onSubmit={search} className="rounded-xl border bg-card p-4"><FieldGroup className="sm:grid sm:grid-cols-2">
      {fields.map(field => <Field key={field.name} data-disabled={pending}>
        <FieldLabel htmlFor={`${label}-${field.name}`}>{field.label}</FieldLabel>
        {field.options ? <NativeSelect id={`${label}-${field.name}`} name={field.name} defaultValue={new URLSearchParams(initial).get(field.name) ?? ""} disabled={pending}><NativeSelectOption value="">Semua</NativeSelectOption>{new URLSearchParams(initial).get(field.name) && !field.options[new URLSearchParams(initial).get(field.name)!] && <NativeSelectOption value={new URLSearchParams(initial).get(field.name)!}>{new URLSearchParams(initial).get(field.name)} (kode tersimpan)</NativeSelectOption>}{Object.entries(field.options).map(([value, text]) => <NativeSelectOption key={value} value={value}>{text}</NativeSelectOption>)}</NativeSelect> : <Input id={`${label}-${field.name}`} name={field.name} maxLength={254} defaultValue={new URLSearchParams(initial).get(field.name) ?? ""} disabled={pending} />}
      </Field>)}
      {endpoint === "/api/v1/admin/audit" && <DetailSection title="Filter audit lanjutan"><Field><FieldLabel htmlFor="audit-exact-code">Tindakan (kode tepat)</FieldLabel><Input id="audit-exact-code" name="action_code" maxLength={128} disabled={pending} /><p className="text-sm text-muted-foreground">Opsional; jika diisi menggantikan pilihan tindakan di atas.</p></Field></DetailSection>}
      <div className="flex flex-wrap gap-2 sm:col-span-2"><Button type="submit" disabled={pending}><Search data-icon="inline-start" aria-hidden="true" />Terapkan filter {label.toLowerCase()}</Button><Button type="button" variant="outline" disabled={pending} onClick={() => setReload(value => value + 1)}><RefreshCw data-icon="inline-start" aria-hidden="true" />Muat ulang {label.toLowerCase()}</Button></div>
    </FieldGroup></form>}
    {fields.length === 0 && <Button variant="outline" className="self-start" disabled={pending} onClick={() => setReload(value => value + 1)}><RefreshCw data-icon="inline-start" aria-hidden="true" />Muat ulang {label.toLowerCase()}</Button>}
    {pending && <LoadingState label={`Memuat ${label.toLowerCase()}…`} />}
    {error && <Alert variant="destructive"><AlertTitle>Data belum dapat dimuat</AlertTitle><AlertDescription>{error} Ini bukan hasil kosong.</AlertDescription></Alert>}
    {page && <>
       {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{emptyTitle}</EmptyTitle><EmptyDescription>Ubah filter atau muat ulang untuk memeriksa data terbaru.</EmptyDescription></EmptyHeader></Empty> : (() => {
         const params = new URLSearchParams(query); if (cursors.at(-1)) params.set("cursor", cursors.at(-1)!); else params.delete("cursor")
         return columns ? <RecordTable label={label} columns={columns} rows={page.items.map((item, index) => { const identity = item as { id?: string | number; payment?: { id: string } }; return { id: String(identity.id ?? identity.payment?.id ?? index), cells: children(item, index, params.toString()) as ReactNode[] } })} /> : page.items.map((item, index) => children(item, index, params.toString()))
       })()}
       <nav aria-label={`Halaman ${label.toLowerCase()}`} className="flex flex-wrap items-center gap-3"><Button variant="outline" disabled={(cursors.length === 1 && !cursors[0]) || pending} onClick={() => move(cursors.length > 1 ? cursors.slice(0, -1) : [""])}>Sebelumnya</Button><p>{cursors.length > 1 || !cursors[0] ? `Halaman ${cursors.length}` : "Halaman lanjutan"} · {page.items.length} item ditampilkan</p><Button variant="outline" disabled={!page.next_cursor || pending} onClick={() => move([...cursors, page.next_cursor])}>Berikutnya</Button></nav>
    </>}
  </section>
}
