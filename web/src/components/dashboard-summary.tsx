import { Link } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import type { DashboardSummary as Summary } from "@/lib/merchant"

const number = (value: string | number) => BigInt(value).toLocaleString("id-ID")

export function DashboardSummary({ summary }: { summary: Summary }) {
  return <section aria-labelledby="summary-heading" className="flex min-w-0 flex-col gap-4">
    <h2 id="summary-heading" className="font-heading text-xl font-semibold">Ringkasan seluruh waktu</h2>
    <p className="text-sm text-muted-foreground">Pembayaran pelanggan dari semua Merchant, termasuk yang diarsipkan. Pembelian Kredit tidak dihitung sebagai penerimaan pembayaran pelanggan. Angka dibaca dari catatan Atlas, tanpa menghubungi provider.</p>
    <div className="grid min-w-0 gap-4 sm:grid-cols-2">
      <Card>
        <CardHeader><CardTitle>Saldo Kredit</CardTitle><CardDescription>Saldo layanan terkini, bukan dana yang dapat dicairkan.</CardDescription></CardHeader>
        <CardContent><strong data-testid="credit-balance" className="break-words">{number(summary.balance_exact)} Kredit</strong></CardContent>
        <CardFooter className="flex flex-wrap gap-4"><Link to="/kredit" className="underline">Beli Kredit</Link><Link to="/dashboard" hash="kredit" className="underline">Lihat riwayat Kredit</Link></CardFooter>
      </Card>
      <Card>
        <CardHeader><CardTitle>Transaksi aktif</CardTitle><CardDescription>Menunggu pembayaran (pending) dan penyelesaian pengecekan (verifying).</CardDescription></CardHeader>
        <CardContent><strong data-testid="summary-active">{number(summary.active_count)}</strong></CardContent>
        <CardFooter><Link to="/transaksi" search={{ kind: "payment", status: "active" }} className="underline">Lihat transaksi aktif</Link></CardFooter>
      </Card>
      <Card>
        <CardHeader><CardTitle>Transaksi sukses</CardTitle><CardDescription>Pembayaran pelanggan yang sudah terkonfirmasi.</CardDescription></CardHeader>
        <CardContent><strong data-testid="summary-success">{number(summary.success_count)}</strong></CardContent>
        <CardFooter><Link to="/transaksi" search={{ kind: "payment", status: "success" }} className="underline">Lihat transaksi sukses</Link></CardFooter>
      </Card>
      <Card>
        <CardHeader><CardTitle>Nominal pokok berhasil</CardTitle><CardDescription>Tidak termasuk Kode unik; bukan saldo Kredit.</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-3"><strong data-testid="summary-success-amount" className="break-words">Rp{number(summary.success_amount_exact)}</strong><p className="break-words">Total pembayaran berhasil termasuk Kode unik: Rp{number(summary.success_total_exact)}.</p></CardContent>
        <CardFooter><Link to="/transaksi" search={{ kind: "payment", status: "success" }} className="underline">Telusuri Nominal pokok berhasil</Link></CardFooter>
      </Card>
      <Card>
        <CardHeader><CardTitle>Masalah koneksi</CardTitle><CardDescription>Koneksi bersama dihitung sekali, termasuk milik Merchant arsip. Gangguan sementara, kredensial ditolak, atau insiden belum pulih.</CardDescription></CardHeader>
        <CardContent className="flex flex-col gap-3"><strong data-testid="summary-problems">{number(summary.problem_connection_count)}</strong><p>{summary.problem_connection_count ? "Periksa kondisi koneksi dan waktu pengecekan terakhir." : "Tidak ada masalah koneksi tercatat. Koneksi belum diuji bukan bukti akses provider berhasil."}</p></CardContent>
        <CardFooter><Link to="/koneksi" className="underline">Periksa masalah koneksi</Link></CardFooter>
      </Card>
    </div>
    {BigInt(summary.balance_exact) <= 0n && <Alert><AlertTitle>Kredit perlu diisi</AlertTitle><AlertDescription>Pembayaran baru membutuhkan Kredit yang cukup untuk biaya layanan yang dihitung. Saldo nol tetap dapat digunakan bila biaya layanan nol. Saldo negatif perlu diisi; penyelesaian transaksi aktif dan akses riwayat tetap tersedia.</AlertDescription></Alert>}
    {summary.active_merchant_count === 0 && <Empty><EmptyHeader><EmptyTitle>Tidak ada Merchant aktif</EmptyTitle><EmptyDescription>Transaksi aktif tetap diselesaikan. Pembayaran historis dan Kredit tetap tersedia.</EmptyDescription></EmptyHeader><EmptyContent><Link to="/merchant" className="underline">Tambah atau periksa Merchant</Link></EmptyContent></Empty>}
    {summary.payment_count === 0 && <Empty><EmptyHeader><EmptyTitle>Belum ada pembayaran pelanggan</EmptyTitle><EmptyDescription>Angka pembayaran akan bertambah dari aktivitas nyata. Bonus atau pembelian Kredit tidak menjadi transaksi pelanggan.</EmptyDescription></EmptyHeader><EmptyContent><Link to="/transaksi/baru" className="underline">Buat pembayaran pelanggan</Link></EmptyContent></Empty>}
  </section>
}
