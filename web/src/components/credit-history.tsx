import { ContextPanel } from "@/components/context-panel"
import { RecordTable } from "@/components/record-table"
import { formatDateTime } from "@/lib/date-format"
import { Empty, EmptyContent, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import type { CreditHistory as History } from "@/lib/credit"

const entryKind: Record<string, string> = { registration_bonus: "Bonus registrasi", credit_purchase: "Pembelian Kredit", admin_grant: "Pemberian Admin", service_fee: "Biaya layanan", credit_adjustment: "Penyesuaian Kredit" }

export function CreditHistory({ history }: { history: History }) {
  return <section id="riwayat" aria-labelledby="credit-history-heading" className="flex min-w-0 flex-col gap-4">
    <h2 id="credit-history-heading" className="font-heading text-xl font-semibold">Mutasi Kredit</h2>
    <p className="text-sm text-muted-foreground">Riwayat perubahan saldo: pembelian, pemberian, biaya layanan, dan penyesuaian dicatat terpisah.</p>
    {history.entries.length === 0 ? <Empty><EmptyHeader><EmptyTitle>Belum ada riwayat Kredit</EmptyTitle></EmptyHeader><EmptyContent><a href="#isi" className="underline">Isi Kredit pertama</a></EmptyContent></Empty> : <div data-testid="credit-history"><RecordTable label="Mutasi Kredit" columns={["Jenis", "Waktu", "Perubahan", "Saldo sesudah", "Referensi"]} rows={history.entries.map(entry => {
      const paymentID = entry.payment_id || (["service_fee", "credit_purchase"].includes(entry.kind) ? entry.source_id?.split("/")[1] : undefined)
       return { id: entry.id, cells: [entryKind[entry.kind] ?? entry.kind, <time dateTime={entry.created_at}>{formatDateTime(entry.created_at)}</time>, <strong className="tabular-nums">{entry.delta > 0 ? "+" : ""}{entry.delta.toLocaleString("id-ID")} Kredit</strong>, BigInt(entry.balance_after_exact).toLocaleString("id-ID"), (entry.source_reference || paymentID) ? <ContextPanel title="Referensi posting">{entry.source_reference && <p className="break-all">Referensi: {entry.source_reference}</p>}{paymentID && <a className="underline" href={`/transaksi/${encodeURIComponent(paymentID)}?returnTo=${encodeURIComponent("/kredit#riwayat")}`}>{entry.kind === "service_fee" ? "Pembayaran terkait" : "Pembelian asal"}</a>}</ContextPanel> : "—"] }
     })} /></div>}
    <p className="text-sm text-muted-foreground">Hingga 100 posting terbaru. Kredit tidak dapat ditransfer, dicairkan, atau direfund.</p>
  </section>
}
