import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import type { ProviderConnection } from "@/lib/merchant"
import { Link } from "@tanstack/react-router"
import { ContextPanel } from "@/components/context-panel"
import { formatDateTime } from "@/lib/date-format"

export const connectionStatus = { untested: "Belum diuji", healthy: "Berhasil digunakan", temporary_failure: "Gangguan sementara", credentials_rejected: "Kredensial ditolak" }
const connectionFailure = { temporary: "Gangguan sementara; pengecekan akan dicoba kembali.", credential_rejected: "Kredensial ditolak provider; hubungkan ulang akun yang sama sebelum membuat pembayaran baru.", incomplete: "Pencarian belum lengkap; hasil parsial tidak dipakai.", unclassified: "Respons provider belum dikenali; bukan penolakan kredensial terkonfirmasi." }
const diagnosticCode: Record<string, string> = { amount_invalid: "Format nominal belum dikenali", status_unknown: "Status provider belum dikenali", id_invalid: "ID provider tidak valid", time_invalid: "Format waktu belum dikenali", channel_invalid: "Kanal atau jenis transaksi tidak sesuai kontrak", transport_failure: "Koneksi HTTP gagal" }
const feedDiagnosticCode: Record<string, string> = {
  request_invalid: "Parameter pengecekan tidak valid",
  cursor_invalid: "Cursor pagination tidak valid",
  transport_timeout: "Akses provider melewati batas waktu",
  transport_canceled: "Akses provider dibatalkan",
  transport_dns: "Resolusi DNS provider gagal",
  transport_tls: "Verifikasi sertifikat TLS provider gagal",
  http_unauthorized: "Provider menolak sesi (HTTP 401)",
  http_throttled: "Provider membatasi permintaan (HTTP 429)",
  http_unavailable: "Provider tidak tersedia atau request timeout",
  http_unexpected: "Status HTTP provider tidak sesuai kontrak",
  response_read_failed: "Pembacaan respons provider terputus",
  response_too_large: "Respons provider melebihi batas ukuran",
  json_invalid: "Respons provider bukan JSON valid",
  root_not_object: "Struktur utama respons bukan object",
  schema_invalid: "Struktur respons tidak sesuai kontrak",
  from_mismatch: "Offset respons berbeda dari halaman yang diminta",
  size_mismatch: "Ukuran halaman respons berbeda dari yang diminta",
  total_out_of_bounds: "Total transaksi di luar batas pencarian",
  total_changed: "Total transaksi berubah antarhalaman",
  page_too_large: "Jumlah record melebihi batas halaman",
  page_exceeds_total: "Jumlah record melewati total yang dilaporkan",
  page_empty_nonterminal: "Halaman kosong sebelum pencarian dinyatakan selesai",
  record_invalid: "Struktur record transaksi tidak sesuai kontrak",
  search_context_done: "Batas waktu pencarian habis atau pekerjaan dibatalkan",
  search_record_limit: "Pencarian mencapai batas jumlah record",
  search_cursor_invalid: "Cursor lanjutan tidak konsisten dengan status halaman",
  search_no_progress: "Pagination berulang tanpa record baru",
  search_page_limit: "Pencarian mencapai batas jumlah halaman",
  search_total_changed: "Total transaksi terfilter berubah antarhalaman; pencarian akan diulang",
  search_total_missing: "Halaman lanjutan tidak memiliki total transaksi terfilter",
  search_total_out_of_bounds: "Total transaksi terfilter di luar batas pencarian",
  search_empty_before_total: "Halaman kosong sebelum seluruh transaksi terfilter ditemukan",
  search_coverage_exceeds_total: "Jumlah transaksi unik dalam rentang melebihi total provider",
  search_record_invalid: "Identitas, merchant, atau waktu transaksi tidak dapat divalidasi",
  search_record_conflict: "Data untuk identitas transaksi yang sama berubah selama pagination",
  search_window_invalid: "Rentang waktu pencarian tidak valid",
  session_decrypt_failed: "Worker tidak dapat membuka sesi terenkripsi; periksa kesamaan kunci API dan worker",
  session_decode_failed: "Format sesi tersimpan tidak dapat digunakan worker",
  session_refresh_failed: "Refresh sesi belum berhasil",
  session_reauth_required: "Sesi memerlukan autentikasi ulang",
}
function diagnosticLabel(code: string) {
  const field = /^(from|size|total|transactions)_(missing|null|string|number|integer|array|object|boolean)$/.exec(code)
  return field ? `Struktur respons: ${field[1]} = ${field[2] === "missing" ? "field tidak tersedia" : field[2]}` : feedDiagnosticCode[code] ?? diagnosticCode[code] ?? code
}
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
        {connection.diagnostic.codes.length > 0 && <ul>{connection.diagnostic.codes.map(code => <li key={code}>{diagnosticLabel(code)} <code>({code})</code></li>)}</ul>}
        {connection.diagnostic.body ? <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all">{JSON.stringify(connection.diagnostic.body, null, 2)}</pre> : <p>Hanya ringkasan kesehatan tersedia untuk melindungi transaksi pihak lain pada koneksi bersama.</p>}
        <p>Hanya proyeksi terbatas tanpa token, pesan mentah, atau identitas pribadi; bukan salinan respons lengkap.</p>
        {connection.diagnostic_recorded_at && <p>Dicatat: {wib(connection.diagnostic_recorded_at)}</p>}
        {connection.diagnostic_expires_at && <p>Dihapus setelah: {wib(connection.diagnostic_expires_at)}</p>}
      </>}
      </ContextPanel>
    </CardContent>
  </Card>
}
