import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import type { ProviderConnection } from "@/lib/merchant"
import { Link } from "@tanstack/react-router"
import { DetailSection } from "@/components/detail-section"

export const connectionStatus = { untested: "Belum diuji", healthy: "Berhasil digunakan", temporary_failure: "Gangguan sementara", credentials_rejected: "Kredensial ditolak" }
const connectionFailure = { temporary: "Gangguan sementara; pengecekan akan dicoba kembali.", credential_rejected: "Kredensial ditolak provider; perbarui token sebelum membuat pembayaran baru.", incomplete: "Pencarian belum lengkap; hasil parsial tidak dipakai.", unclassified: "Respons provider belum dikenali; bukan penolakan kredensial terkonfirmasi." }
const diagnosticCode: Record<string, string> = { amount_invalid: "Format nominal belum dikenali", status_unknown: "Status provider belum dikenali", id_invalid: "ID provider tidak valid", time_invalid: "Format waktu belum dikenali", channel_invalid: "Kanal atau jenis transaksi tidak sesuai kontrak", transport_failure: "Koneksi HTTP gagal" }
const wib = (instant: string) => `${new Date(instant).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB`

export function ProviderConnectionDetail({ connection }: { connection: ProviderConnection }) {
  return <Card>
    <CardHeader><CardTitle>Kondisi koneksi</CardTitle><CardDescription>{connectionStatus[connection.status]}</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-3">
      {connection.credential_incident && <div className="flex flex-col gap-2">
        <p>Insiden kredensial masih terbuka</p>
        <p>Sejak {wib(connection.credential_incident.opened_at)}. Perbarui token dari akun provider yang sama.</p>
        <Link to="/koneksi" hash={`connection-${connection.id}`} className="underline">Perbaiki koneksi</Link>
      </div>}
      {connection.last_checked_at && <p>Pengecekan terakhir: {wib(connection.last_checked_at)}</p>}
      {connection.status === "untested" && connection.last_checked_at ? <p>Token telah diperbarui; belum ada bukti akses pulih. Hasil akses sebelumnya: {connection.last_failure ? connectionFailure[connection.last_failure] : "Berhasil digunakan."}</p> : connection.last_failure && <p>{connectionFailure[connection.last_failure]}</p>}
      <DetailSection title="Diagnostik koneksi">
      <p className="break-all">ID koneksi: {connection.id}</p>
      <p className="text-sm text-muted-foreground">Kondisi akses bukan verifikasi kepemilikan QRIS. Pengecekan provider hanya berjalan saat ada transaksi aktif.</p>
      {connection.diagnostic_state === "expired" && <p>Diagnostik telah dibersihkan setelah tujuh hari. Bukti minimum pembayaran tetap disimpan.</p>}
      {connection.diagnostic_state === "unavailable" && <p>Belum ada diagnostik tersimpan.</p>}
      {connection.diagnostic && <>
        <p>Diagnostik respons tersanitasi · HTTP {connection.diagnostic.http_status || "tidak diterima"}</p>
        {connection.diagnostic.codes.length > 0 && <ul>{connection.diagnostic.codes.map(code => <li key={code}>{diagnosticCode[code] ?? code}</li>)}</ul>}
        <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all">{JSON.stringify(connection.diagnostic.body, null, 2)}</pre>
        <p>Hanya proyeksi terbatas tanpa token, pesan mentah, atau identitas pribadi; bukan salinan respons lengkap.</p>
        {connection.diagnostic_recorded_at && <p>Dicatat: {wib(connection.diagnostic_recorded_at)}</p>}
        {connection.diagnostic_expires_at && <p>Dihapus setelah: {wib(connection.diagnostic_expires_at)}</p>}
      </>}
      </DetailSection>
    </CardContent>
  </Card>
}
