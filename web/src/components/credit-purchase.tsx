import { useEffect, useRef, useState, type FormEvent } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { createPurchase, type PurchasePage } from "@/lib/credit-purchase"
import { AuthError } from "@/lib/session"
import { rupiah, statusLabel } from "@/components/payment"
import { DetailSection } from "@/components/detail-section"

const draftKey = "atlas-credit-purchase-intent"

export function CreditPurchases({ owner, initial }: { owner: string; initial: PurchasePage }) {
  const [amount, setAmount] = useState("")
  const [pending, setPending] = useState(false)
  const [uncertain, setUncertain] = useState(false)
  const [restored, setRestored] = useState(false)
  const [error, setError] = useState<AuthError | null>(null)
  const key = useRef("")
  const submitting = useRef(false)
  useEffect(() => {
    key.current = crypto.randomUUID()
    try {
      const draft = JSON.parse(sessionStorage.getItem(draftKey) ?? "null") as { owner: string; key: string; amount: number } | null
      if (draft?.owner === owner && typeof draft.key === "string" && Number.isSafeInteger(draft.amount)) {
        key.current = draft.key; setAmount(String(draft.amount)); setUncertain(true)
      }
    } catch { /* An in-memory key still makes a retry safe if storage is denied. */ }
    setRestored(true)
  }, [owner])
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current || !restored) return
    if (!/^[0-9]+$/.test(amount) || Number(amount) < 10000 || Number(amount) > 5000000 || Number(amount) % 1000 !== 0) {
      setError(new AuthError("validation_error", "Nominal pokok Rp10.000–Rp5.000.000, kelipatan Rp1.000.", { amount: "Isi Rp10.000–Rp5.000.000 dalam kelipatan Rp1.000." })); return
    }
    submitting.current = true; setPending(true); setError(null)
    if (!key.current) key.current = crypto.randomUUID()
    try { sessionStorage.setItem(draftKey, JSON.stringify({ owner, key: key.current, amount: Number(amount) })) } catch { /* Keep in-memory intent. */ }
    try {
      const payment = await createPurchase(key.current, Number(amount))
      try { sessionStorage.removeItem(draftKey) } catch { /* Persisted server intent remains idempotent. */ }
      window.location.assign(`/transaksi/${payment.id}`)
    } catch (caught) {
      const error = caught instanceof AuthError ? caught : new AuthError("network_error", "Respons belum dipastikan. Coba lagi dengan key yang sama.")
      setError(error)
      const ambiguous = ["network_error", "database_unavailable", "idempotency_conflict"].includes(error.code)
      setUncertain(ambiguous)
      if (!ambiguous) { try { sessionStorage.removeItem(draftKey) } catch { /* No committed intent. */ } }
      submitting.current = false; setPending(false)
    }
  }
  return <>
    <Card id="isi">
      <CardHeader><CardTitle>Beli Kredit</CardTitle><CardDescription>Bayar melalui QRIS Merchant Atlas.</CardDescription></CardHeader>
      <CardContent><form onSubmit={submit} noValidate><FieldGroup>
        {!initial.available && <Alert><AlertTitle>Pembelian Kredit belum tersedia</AlertTitle><AlertDescription><p>Hubungi Atlas atau coba lagi nanti.</p><Button type="button" variant="outline" onClick={() => window.location.reload()}>Muat ulang pembelian</Button></AlertDescription></Alert>}
        {error && <Alert variant="destructive"><AlertTitle>Pembelian belum dipastikan</AlertTitle><AlertDescription>{error.message}</AlertDescription></Alert>}
        {uncertain && <p role="status">Hasil belum pasti. Coba lagi untuk membuka pembelian yang sama; nominal tidak diubah.</p>}
        <Field data-disabled={pending || uncertain} data-invalid={!!error?.fields.amount}>
          <FieldLabel htmlFor="purchase-amount">Nominal pokok (Rp)</FieldLabel>
          <Input id="purchase-amount" inputMode="numeric" value={amount} onChange={e => setAmount(e.target.value)} disabled={pending || uncertain} aria-invalid={!!error?.fields.amount} aria-describedby="purchase-amount-help" />
          <FieldDescription id="purchase-amount-help">Rp10.000–Rp5.000.000, kelipatan Rp1.000. Kredit sesuai nominal pokok; total bayar ditambah Kode unik. Tanpa biaya Atlas.</FieldDescription>
          {error?.fields.amount && <FieldError>{error.fields.amount}</FieldError>}
        </Field>
        <Button type="submit" disabled={!restored || pending || (!initial.available && !uncertain)}>{pending ? "Memproses…" : "Buat pembelian Kredit"}</Button>
        {initial.whatsapp && <a className="underline" href={`https://wa.me/${initial.whatsapp.replace(/\D/g, "")}`} rel="noreferrer">Hubungi Atlas via WhatsApp</a>}
      </FieldGroup></form></CardContent>
    </Card>
    <PurchaseHistory initial={initial} />
  </>
}

function PurchaseHistory({ initial }: { initial: PurchasePage }) {
  const [history, setHistory] = useState(initial.history)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  return <section aria-labelledby="purchase-history-heading" className="flex flex-col gap-4">
    <h2 id="purchase-history-heading" className="font-heading text-xl font-semibold">Riwayat pembelian Kredit</h2>
    {history.items.length === 0 ? <p>Belum ada pembelian Kredit.</p> : <ul data-testid="purchase-history" className="flex flex-col gap-3">
      {history.items.map(payment => <li key={payment.id}><Card>
        <CardHeader><CardTitle>{payment.amount.toLocaleString("id-ID")} Kredit</CardTitle><CardDescription>{statusLabel[payment.status]} · {new Date(payment.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-3"><p>Total pembayaran: {rupiah(payment.total)}</p>{payment.credit_adjustment && <p>Diselesaikan melalui Penyesuaian Kredit</p>}<a href={`/transaksi/${payment.id}?returnTo=${encodeURIComponent("/kredit")}`} aria-label={`Detail pembelian ${payment.id}`} className="underline">Lihat pembelian</a></CardContent>
      </Card></li>)}
    </ul>}
    {error && <Alert variant="destructive"><AlertTitle>Riwayat belum diperbarui</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
    {history.next_cursor && <Button variant="outline" disabled={pending} onClick={async () => {
      setPending(true); setError("")
      try {
        const response = await fetch(`/api/v1/dashboard/credit-purchases?cursor=${encodeURIComponent(history.next_cursor)}`, { cache: "no-store", credentials: "same-origin", signal: AbortSignal.timeout(8000) })
        if (!response.ok) throw new Error()
        const next: PurchasePage = (await response.json()).data
        setHistory(current => ({ items: [...current.items, ...next.history.items], next_cursor: next.history.next_cursor }))
      } catch { setError("Riwayat belum dapat dimuat. Coba lagi; hasil terakhir dipertahankan.") }
      finally { setPending(false) }
    }}>{pending ? "Memuat…" : "Muat pembelian berikutnya"}</Button>}
    <DetailSection title="Bantuan pembelian Kredit"><p>Jika sudah membayar tetapi pembelian tidak terkonfirmasi, simpan bukti dan hubungi Atlas sebelum membayar ulang. Koreksi dicatat sebagai Penyesuaian Kredit terpisah.</p></DetailSection>
  </section>
}
