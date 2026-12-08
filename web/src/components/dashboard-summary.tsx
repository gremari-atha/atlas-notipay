import { Link } from "@tanstack/react-router"
import { CircleCheck, Clock3, Coins } from "lucide-react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { buttonVariants } from "@/components/ui/button"
import { MetricCard } from "@/components/metric-card"
import { ContextPanel } from "@/components/context-panel"
import type { DashboardSummary as Summary } from "@/lib/merchant"

const number = (value: string | number) => BigInt(value).toLocaleString("id-ID")

export function DashboardSummary({ summary, paymentsBlocked = false }: { summary: Summary; paymentsBlocked?: boolean }) {
  return <section aria-labelledby="summary-heading" className="flex min-w-0 flex-col gap-4">
    <h2 id="summary-heading" className="sr-only">Ringkasan seluruh waktu</h2>
    {paymentsBlocked && <Alert><AlertTitle>Pembayaran baru dibatasi</AlertTitle><AlertDescription>Transaksi aktif dan riwayat tetap tersedia. <Link to="/akun" className="underline">Periksa kondisi akun</Link></AlertDescription></Alert>}
    {BigInt(summary.balance_exact) <= 0n && <Alert><AlertTitle>Kredit perlu diisi</AlertTitle><AlertDescription><p>{BigInt(summary.balance_exact) < 0n ? "Isi Kredit sebelum membuat pembayaran baru. Transaksi aktif dan riwayat tetap tersedia." : "Isi Kredit untuk biaya layanan. Saldo nol masih bisa dipakai jika biaya layanan nol."}</p><Link to="/kredit" className="underline">Isi Kredit sekarang</Link></AlertDescription></Alert>}
    {summary.problem_connection_count > 0 && <Alert><AlertTitle>Koneksi perlu perhatian</AlertTitle><AlertDescription><p><span data-testid="summary-problems">{number(summary.problem_connection_count)}</span> koneksi mengalami gangguan atau insiden kredensial belum pulih.</p><Link to="/koneksi" className="underline">Periksa masalah koneksi</Link></AlertDescription></Alert>}
    {summary.active_merchant_count === 0 && <Alert><AlertTitle>Tidak ada Merchant aktif</AlertTitle><AlertDescription><Link to="/merchant" className="underline">Tambah atau periksa Merchant</Link></AlertDescription></Alert>}
    <div className="grid min-w-0 gap-4 sm:grid-cols-3">
      <MetricCard title="Pembayaran aktif" description="Menunggu dan pengecekan tambahan" value={number(summary.active_count)} icon={Clock3} testID="summary-active"><Link to="/transaksi" search={{ kind: "payment", status: "active" }} className={buttonVariants({ variant: "link" })}>Lihat transaksi aktif</Link></MetricCard>
      <MetricCard title="Pembayaran berhasil" description="Seluruh waktu" value={number(summary.success_count)} icon={CircleCheck} testID="summary-success"><Link to="/transaksi" search={{ kind: "payment", status: "success" }} className={buttonVariants({ variant: "link" })}>Lihat transaksi sukses</Link></MetricCard>
      <MetricCard title="Saldo Kredit" description="Saldo layanan, bukan dana pencairan" value={`${number(summary.balance_exact)} Kredit`} icon={Coins} testID="credit-balance"><Link to="/kredit" className={buttonVariants({ variant: "outline" })}>Beli Kredit</Link><Link to="/kredit" hash="riwayat" className={buttonVariants({ variant: "link" })}>Lihat riwayat Kredit</Link></MetricCard>
    </div>
    <ContextPanel title="Tentang angka ringkasan">
      <dl><dt>Nominal pokok berhasil</dt><dd data-testid="summary-success-amount">Rp{number(summary.success_amount_exact)}</dd></dl>
      <p className="text-sm text-muted-foreground">Pembayaran pelanggan dari semua Merchant, termasuk arsip. Pembelian Kredit tidak dihitung. Transaksi aktif mencakup menunggu pembayaran dan pengecekan tambahan. Nominal pokok tidak termasuk Kode unik.</p>
      <p className="text-sm text-muted-foreground">Total pembayaran berhasil termasuk Kode unik: Rp{number(summary.success_total_exact)}.</p>
      <p className="text-sm text-muted-foreground">Kredit bukan dana yang dapat dicairkan. Koneksi bersama dihitung sekali; belum diuji bukan bukti akses berhasil.</p>
    </ContextPanel>
  </section>
}
