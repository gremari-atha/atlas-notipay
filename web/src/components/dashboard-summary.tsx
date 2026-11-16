import { Link } from "@tanstack/react-router"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { DetailSection } from "@/components/detail-section"
import type { DashboardSummary as Summary } from "@/lib/merchant"

const number = (value: string | number) => BigInt(value).toLocaleString("id-ID")

export function DashboardSummary({ summary }: { summary: Summary }) {
  return <section aria-labelledby="summary-heading" className="flex min-w-0 flex-col gap-4">
    <h2 id="summary-heading" className="font-heading text-xl font-semibold">Ringkasan seluruh waktu</h2>
    <Card>
      <CardHeader><CardTitle>Saldo Kredit</CardTitle><CardDescription>Saldo layanan Atlas</CardDescription></CardHeader>
      <CardContent><strong data-testid="credit-balance" className="break-words text-3xl tabular-nums">{number(summary.balance_exact)} Kredit</strong></CardContent>
      <CardFooter className="flex flex-wrap gap-3"><Link to="/kredit" className={buttonVariants()}>Beli Kredit</Link><Link to="/kredit" hash="riwayat" className={buttonVariants({ variant: "ghost" })}>Lihat riwayat Kredit</Link></CardFooter>
    </Card>
    <div className="grid min-w-0 gap-4 sm:grid-cols-3">
      <Card><CardHeader><CardTitle>Transaksi aktif</CardTitle></CardHeader><CardContent><strong className="text-2xl tabular-nums" data-testid="summary-active">{number(summary.active_count)}</strong></CardContent><CardFooter><Link to="/transaksi" search={{ kind: "payment", status: "active" }} className="underline">Lihat transaksi aktif</Link></CardFooter></Card>
      <Card><CardHeader><CardTitle>Transaksi sukses</CardTitle></CardHeader><CardContent><strong className="text-2xl tabular-nums" data-testid="summary-success">{number(summary.success_count)}</strong></CardContent><CardFooter><Link to="/transaksi" search={{ kind: "payment", status: "success" }} className="underline">Lihat transaksi sukses</Link></CardFooter></Card>
      <Card><CardHeader><CardTitle>Nominal pokok berhasil</CardTitle></CardHeader><CardContent><strong className="break-words text-2xl tabular-nums" data-testid="summary-success-amount">Rp{number(summary.success_amount_exact)}</strong></CardContent><CardFooter><Link to="/transaksi" search={{ kind: "payment", status: "success" }} className="underline">Telusuri Nominal pokok berhasil</Link></CardFooter></Card>
    </div>
    <DetailSection title="Tentang angka ringkasan">
      <p className="text-sm text-muted-foreground">Pembayaran pelanggan dari semua Merchant, termasuk arsip. Pembelian Kredit tidak dihitung. Transaksi aktif mencakup menunggu pembayaran dan pengecekan tambahan. Nominal pokok tidak termasuk Kode unik.</p>
      <p className="text-sm text-muted-foreground">Total pembayaran berhasil termasuk Kode unik: Rp{number(summary.success_total_exact)}.</p>
      <p className="text-sm text-muted-foreground">Kredit bukan dana yang dapat dicairkan. Koneksi bersama dihitung sekali; belum diuji bukan bukti akses berhasil.</p>
    </DetailSection>
    {BigInt(summary.balance_exact) <= 0n && <Alert><AlertTitle>Kredit perlu diisi</AlertTitle><AlertDescription><p>{BigInt(summary.balance_exact) < 0n ? "Isi Kredit sebelum membuat pembayaran baru. Transaksi aktif dan riwayat tetap tersedia." : "Isi Kredit untuk biaya layanan. Saldo nol masih bisa dipakai jika biaya layanan nol."}</p><Link to="/kredit" className="underline">Isi Kredit sekarang</Link></AlertDescription></Alert>}
    {summary.problem_connection_count > 0 && <Alert><AlertTitle>Koneksi perlu perhatian</AlertTitle><AlertDescription><p><span data-testid="summary-problems">{number(summary.problem_connection_count)}</span> koneksi mengalami gangguan atau insiden kredensial belum pulih.</p><Link to="/koneksi" className="underline">Periksa masalah koneksi</Link></AlertDescription></Alert>}
    {summary.active_merchant_count === 0 && <Alert><AlertTitle>Tidak ada Merchant aktif</AlertTitle><AlertDescription><Link to="/merchant" className="underline">Tambah atau periksa Merchant</Link></AlertDescription></Alert>}
  </section>
}
