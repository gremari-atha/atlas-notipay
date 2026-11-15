import { OperationalList } from "@/components/operational-list"
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { exactNumber, operationTime, transactionLink } from "@/lib/admin-operations"
import type { CreditEntry } from "@/lib/credit"

export function AdminCreditHistory({ userID }: { userID: string }) {
  return <OperationalList<CreditEntry> key={userID} endpoint={`/api/v1/admin/users/${encodeURIComponent(userID)}/credits`} label="Riwayat Kredit pengguna" fields={[
    { name: "kind", label: "Jenis posting Kredit", options: { registration_bonus: "Bonus pendaftaran", credit_purchase: "Pembelian Kredit", admin_grant: "Pemberian Admin", service_fee: "Biaya layanan", credit_adjustment: "Penyesuaian Kredit" } },
  ]}>{entry => <Card key={entry.id}>
    <CardHeader><CardTitle>{entry.kind} · {operationTime(entry.created_at)}</CardTitle></CardHeader>
    <CardContent className="flex flex-col gap-2"><p>{entry.delta.toLocaleString("id-ID")} Kredit · saldo sesudah {exactNumber(entry.balance_after_exact)}</p><p className="break-all">ID: {entry.id}</p>{entry.source_reference && <p className="break-all">Referensi: {entry.source_reference}</p>}</CardContent>
    {(entry.payment_id || entry.adjustment_id) && <CardFooter className="flex flex-wrap gap-4">
      {entry.payment_id && <a href={transactionLink(entry.payment_id)} className="underline">Sumber transaksi</a>}
      {entry.adjustment_id && <a href={`/admin/penyesuaian-kredit?adjustment_id=${encodeURIComponent(entry.adjustment_id)}`} className="underline">Sumber penyesuaian</a>}
    </CardFooter>}
  </Card>}</OperationalList>
}
