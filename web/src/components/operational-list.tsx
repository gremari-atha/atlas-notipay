import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"

type Filter = { name: string; label: string; options?: Record<string, string> }
type Page<T> = { items: T[]; next_cursor: string }

// Reads are cancelable and hide stale results on errors. Lists stay bounded even
// after paging; no ever-growing client-side copy of the platform's history.
export function OperationalList<T>({ endpoint, initial = "", label, fields = [], emptyTitle = "Tidak ada data sesuai filter", children }: {
  endpoint: string; initial?: string; label: string; fields?: Filter[]; emptyTitle?: string; children: (item: T, index: number, query: string) => ReactNode
}) {
  const [query, setQuery] = useState(initial)
  const [cursors, setCursors] = useState([new URLSearchParams(initial).get("cursor") ?? ""])
  const [reload, setReload] = useState(0)
  const [page, setPage] = useState<Page<T> | null>(null)
  const [pending, setPending] = useState(true)
  const [error, setError] = useState("")
  const form = useRef<HTMLFormElement>(null)
  useEffect(() => { setQuery(initial); setCursors([new URLSearchParams(initial).get("cursor") ?? ""]) }, [initial])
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
    setQuery(params.toString()); setCursors([""]); setReload(value => value + 1)
  }
  return <section aria-label={label} className="flex min-w-0 flex-col gap-4">
    {fields.length > 0 && <form ref={form} key={initial} onSubmit={search}><FieldGroup className="sm:grid sm:grid-cols-2">
      {fields.map(field => <Field key={field.name} data-disabled={pending}>
        <FieldLabel htmlFor={`${label}-${field.name}`}>{field.label}</FieldLabel>
        {field.options ? <NativeSelect id={`${label}-${field.name}`} name={field.name} defaultValue={new URLSearchParams(initial).get(field.name) ?? ""} disabled={pending}><NativeSelectOption value="">Semua</NativeSelectOption>{Object.entries(field.options).map(([value, text]) => <NativeSelectOption key={value} value={value}>{text}</NativeSelectOption>)}</NativeSelect> : <Input id={`${label}-${field.name}`} name={field.name} maxLength={254} defaultValue={new URLSearchParams(initial).get(field.name) ?? ""} disabled={pending} />}
      </Field>)}
      <Button type="submit" disabled={pending}>Terapkan filter {label.toLowerCase()}</Button>
    </FieldGroup></form>}
    <Button variant="outline" className="self-start" disabled={pending} onClick={() => setReload(value => value + 1)}>Muat ulang {label.toLowerCase()}</Button>
    {pending && <p role="status">Memuat {label.toLowerCase()}…</p>}
    {error && <Alert variant="destructive"><AlertTitle>Data belum dapat dimuat</AlertTitle><AlertDescription>{error} Ini bukan hasil kosong.</AlertDescription></Alert>}
    {page && <>
      {page.items.length === 0 ? <Empty><EmptyHeader><EmptyTitle>{emptyTitle}</EmptyTitle><EmptyDescription>Ubah filter atau muat ulang untuk memeriksa data terbaru.</EmptyDescription></EmptyHeader></Empty> : page.items.map((item, index) => { const params = new URLSearchParams(query); if (cursors.at(-1)) params.set("cursor", cursors.at(-1)!); else params.delete("cursor"); return children(item, index, params.toString()) })}
      <nav aria-label={`Halaman ${label.toLowerCase()}`} className="flex flex-wrap items-center gap-3"><Button variant="outline" disabled={cursors.length === 1 || pending} onClick={() => setCursors(stack => stack.slice(0, -1))}>Sebelumnya</Button><p>Halaman {cursors.length}</p><Button variant="outline" disabled={!page.next_cursor || pending} onClick={() => setCursors(stack => [...stack, page.next_cursor])}>Berikutnya</Button></nav>
    </>}
  </section>
}
