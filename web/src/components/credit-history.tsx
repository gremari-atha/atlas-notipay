import { DetailSection } from "@/components/detail-section"
import { Empty, EmptyContent, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import type { CreditHistory as History } from "@/lib/credit"

const entryKind: Record<string, string> = { registration_bonus: "Bonus registrasi", credit_purchase: "Pembelian Kredit", admin_grant: "Pemberian Admin", service_fee: "Biaya layanan", credit_adjustment: "Penyesuaian Kredit" }

export function CreditHistory({ history }: { history: History }) {
  return <section id="riwayat" aria-labelledby="credit-history-heading" className="flex min-w-0 flex-col gap-4">
    <h2 id="credit-history-heading" className="font-heading text-xl font-semibold">Riwayat Kredit</h2>
    {history.entries.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Belum ada riwayat Kredit</EmptyTitle></EmptyHeader><EmptyContent><a href="#isi" className="underline">Isi Kredit pertama</a></EmptyContent></Empty> : <ul data-testid="credit-history" className="flex min-w-0 flex-col divide-y rounded-xl border bg-card">{history.entries.map(entry => {
      const paymentID = entry.payment_id || (["service_fee", "credit_purchase"].includes(entry.kind) ? entry.source_id?.split("/")[1] : undefined)
      return <li key={entry.id} className="flex min-w-0 flex-col gap-2 p-4">
      <div className="flex flex-wrap items-start justify-between gap-3"><div><p className="font-medium">{entryKind[entry.kind] ?? entry.kind}</p><time className="text-sm text-muted-foreground" dateTime={entry.created_at}>{new Date(entry.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</time></div><strong className="tabular-nums">{entry.delta > 0 ? "+" : ""}{entry.delta.toLocaleString("id-ID")} Kredit</strong></div>
      <p className="text-sm text-muted-foreground">Saldo sesudah: {BigInt(entry.balance_after_exact).toLocaleString("id-ID")}</p>
      {(entry.source_reference || paymentID) && <DetailSection title="Referensi posting">{entry.source_reference && <p className="break-all">Referensi: {entry.source_reference}</p>}{paymentID && <a className="underline" href={`/transaksi/${encodeURIComponent(paymentID)}?returnTo=${encodeURIComponent("/kredit#riwayat")}`}>{entry.kind === "service_fee" ? "Pembayaran terkait" : "Pembelian asal"}</a>}</DetailSection>}
    </li>})}</ul>}
    <p className="text-sm text-muted-foreground">Hingga 100 posting terbaru. Kredit tidak dapat ditransfer, dicairkan, atau direfund.</p>
  </section>
}
