import { OperationalList } from "@/components/operational-list"
import { AdminDisclosure } from "@/components/admin-disclosure"
import { exactNumber, operationTime, transactionLink } from "@/lib/admin-operations"
import type { CreditEntry } from "@/lib/credit"

export function AdminCreditHistory({ userID }: { userID: string }) {
  return <OperationalList<CreditEntry> key={userID} endpoint={`/api/v1/admin/users/${encodeURIComponent(userID)}/credits`} label="Riwayat Kredit pengguna" fields={[
    { name: "kind", label: "Jenis posting Kredit", options: { registration_bonus: "Bonus pendaftaran", credit_purchase: "Pembelian Kredit", admin_grant: "Pemberian Admin", service_fee: "Biaya layanan", credit_adjustment: "Penyesuaian Kredit" } },
  ]} columns={["Jenis posting", "Waktu", "Perubahan", "Saldo sesudah", "Referensi"]}>{entry => [entry.kind, operationTime(entry.created_at), `${entry.delta.toLocaleString("id-ID")} Kredit`, exactNumber(entry.balance_after_exact), <div className="flex flex-col items-start gap-3"><AdminDisclosure title="Referensi posting"><p className="break-all">ID: {entry.id}</p>{entry.source_reference && <p className="break-all">Referensi: {entry.source_reference}</p>}</AdminDisclosure>
      {entry.payment_id && <a href={transactionLink(entry.payment_id)} className="underline">Sumber transaksi</a>}
      {entry.adjustment_id && <a href={`/admin/penyesuaian-kredit?adjustment_id=${encodeURIComponent(entry.adjustment_id)}`} className="underline">Sumber penyesuaian</a>}
    </div>]}</OperationalList>
}
