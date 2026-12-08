import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import type { ProviderConnection } from "@/lib/merchant"
import { Link } from "@tanstack/react-router"
import { ContextPanel } from "@/components/context-panel"
import { formatDateTime } from "@/lib/date-format"

export const connectionStatus = { untested: "Belum diuji", healthy: "Berhasil digunakan", temporary_failure: "Gangguan sementara", credentials_rejected: "Kredensial ditolak" }
const connectionFailure = { temporary: "Gangguan sementara; pengecekan akan dicoba kembali.", credential_rejected: "Kredensial ditolak provider; hubungkan ulang akun yang sama sebelum membuat pembayaran baru.", incomplete: "Pencarian belum lengkap; hasil parsial tidak dipakai.", unclassified: "Respons provider belum dikenali; bukan penolakan kredensial terkonfirmasi." }
const diagnosticCode: Record<string, string> = { amount_invalid: "Format nominal belum dikenali", status_unknown: "Status provider belum dikenali", id_invalid: "ID provider tidak valid", time_invalid: "Format waktu belum dikenali", channel_invalid: "Kanal atau jenis transaksi tidak sesuai kontrak", transport_failure: "Koneksi HTTP gagal" }
const wib = formatDateTime

export function ProviderConnectionDetail({ connection }: { connection: ProviderConnection }) {
  return <Card>
    <CardHeader><CardTitle>Kondisi koneksi</CardTitle><CardDescription>{connectionStatus[connection.status]}</CardDescription></CardHeader>
    <CardContent className="flex min-w-0 flex-col gap-3">
      {connection.used_by_atlas && <p>Juga digunakan oleh Merchant Atlas. Hubungkan ulang hanya akun GoPay yang sama; perubahan sesi memengaruhi kedua penggunaan.</p>}
      {connection.credential_incident && <div className="flex flex-col gap-2">
        <p>Insiden kredensial masih terbuka</p>
        <p>Sejak {wib(connection.credential_incident.opened_at)}. Hubungkan ulang akun provider yang sama.</p>
        <Link to="/koneksi" hash={`connection-${connection.id}`} className="underline">Perbaiki koneksi</Link>
      </div>}
      <p>Pengecekan terakhir: {wib(connection.last_checked_at)}</p>
      <p className="text-sm text-muted-foreground">{connection.status === "healthy" ? "Akses pernah berhasil digunakan; bukan jaminan setiap pembayaran akan cocok." : connection.status === "untested" ? "Konfigurasi belum membuktikan akses berhasil. Pengecekan berjalan saat ada transaksi aktif." : connection.status === "temporary_failure" ? "Pengecekan sedang terganggu; transaksi aktif tetap ditangani sesuai batas waktunya." : "Pembayaran baru pada koneksi ini ditolak sampai kredensial diperbarui."}</p>
      {connection.status === "untested" && connection.last_checked_at ? <p>Token telah diperbarui; belum ada bukti akses pulih. Hasil akses sebelumnya: {connection.last_failure ? connectionFailure[connection.last_failure] : "Berhasil digunakan."}</p> : connection.last_failure && <p>{connectionFailure[connection.last_failure]}</p>}
      <ContextPanel title="Diagnostik koneksi">
      <p className="break-all">ID koneksi: {connection.id}</p>
      <p className="text-sm text-muted-foreground">Kondisi akses bukan verifikasi kepemilikan QRIS. Pengecekan provider hanya berjalan saat ada transaksi aktif.</p>
      {connection.diagnostic_state === "expired" && <p>Diagnostik telah dibersihkan setelah tujuh hari. Bukti minimum pembayaran tetap disimpan.</p>}
      {connection.diagnostic_state === "unavailable" && <p>Belum ada diagnostik tersimpan.</p>}
      {connection.diagnostic && <>
        <p>Diagnostik respons tersanitasi · HTTP {connection.diagnostic.http_status || "tidak diterima"}</p>
        {connection.diagnostic.codes.length > 0 && <ul>{connection.diagnostic.codes.map(code => <li key={code}>{diagnosticCode[code] ?? code}</li>)}</ul>}
        {connection.diagnostic.body ? <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all">{JSON.stringify(connection.diagnostic.body, null, 2)}</pre> : <p>Hanya ringkasan kesehatan tersedia untuk melindungi transaksi pihak lain pada koneksi bersama.</p>}
        <p>Hanya proyeksi terbatas tanpa token, pesan mentah, atau identitas pribadi; bukan salinan respons lengkap.</p>
        {connection.diagnostic_recorded_at && <p>Dicatat: {wib(connection.diagnostic_recorded_at)}</p>}
        {connection.diagnostic_expires_at && <p>Dihapus setelah: {wib(connection.diagnostic_expires_at)}</p>}
      </>}
      </ContextPanel>
    </CardContent>
  </Card>
}
