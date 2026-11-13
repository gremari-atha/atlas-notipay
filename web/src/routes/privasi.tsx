import { createFileRoute, Link } from "@tanstack/react-router"

export const Route = createFileRoute("/privasi")({
  head: () => ({ meta: [{ title: "Kebijakan privasi — Atlas Notipay" }] }),
  component: Privacy,
})

function Privacy() {
  return <main id="main" className="page-section legal-content">
    <p className="eyebrow">DATA & RETENSI</p><h1>Kebijakan privasi</h1>
    <p>Demo awal ini menyajikan informasi produk dan konfigurasi tarif, tanpa registrasi atau pemrosesan pembayaran. Uraian berikut menjadi kebijakan untuk fitur akun dan pembayaran ketika tersedia; bukan klaim bahwa fitur tersebut sudah beroperasi. Identitas legal dan kontak operator perlu dilengkapi sebelum peluncuran.</p>
    <h2>Data yang dipakai dan tujuannya</h2><p>Layanan akun akan memakai email, metode login, data verifikasi/sesi, konfigurasi Merchant dan QRIS, Koneksi provider, transaksi, referensi/metadata, saldo dan ledger Kredit, event, notifikasi, serta audit. Data ini dipakai untuk akses akun, pencocokan pembayaran, penagihan layanan, integrasi, bantuan, dan keamanan. Atlas tidak meminta KYC tambahan pada versi awal.</p>
    <h2>Kredensial dan akses</h2><p>Password, API key, dan token pemulihan tidak disimpan sebagai kredensial mentah yang dapat dibaca ulang. Token provider dan webhook secret yang perlu digunakan worker disimpan terenkripsi dengan kunci deployment. Halaman Pembayar hanya memuat informasi pembayaran yang diperlukan, bukan saldo, metadata privat, atau kredensial. Data aplikasi persisten berada di PostgreSQL; frontend tidak mengakses database.</p>
    <h2>Pihak yang menerima data</h2><p>Penyedia QRIS menerima permintaan untuk membaca catatan provider. Resend akan mengirim email verifikasi/reset; Google digunakan bila Pengguna memilih login Google. Webhook mengirim data event ke URL yang dikonfigurasi Pengguna. QRIS yang dibagikan mengandung informasi Merchant sesuai payload. Tidak ada klaim bahwa integrasi pihak ketiga tersebut sudah aktif pada demo ini.</p>
    <h2>Retensi yang disepakati</h2>
    <ul><li>Transaksi, ledger Kredit, penyesuaian, dan bukti minimum pencocokan: tidak dihapus otomatis.</li><li>Ikatan idempotensi dan identitas provider yang sudah dipakai: mengikuti riwayat transaksi.</li><li>Body event webhook: dipertahankan bersama transaksi agar dapat dikirim ulang.</li><li>Log upaya webhook: 30 hari.</li><li>Notifikasi pengguna: 90 hari.</li><li>Respons mentah provider untuk diagnostik: 7 hari, disanitasi dan dibatasi; bukti minimum pendukung pembayaran tetap disimpan.</li></ul>
    <p>Pembersihan log tidak menghapus bukti pembukuan atau deduplikasi. Penghapusan akun/data menyeluruh maupun masa retensi tambahan belum disepakati; dokumen ini tidak menjanjikan penghapusan otomatis atas riwayat yang tetap diperlukan.</p>
    <h2>Browser, cookie, dan preferensi</h2><p>Demo menyimpan pilihan tema light/dark/system di localStorage browser dengan nama atlas-theme. Font dan logo disajikan dari origin yang sama; tidak ada analytics atau pelacak pemasaran yang ditambahkan. Saat akun tersedia, cookie sesi Pengguna dan Admin akan terpisah, dengan masa sesi maksimal 7 hari dan 1 jam. Preferensi tema bukan sesi login.</p>
    <h2>Pertanyaan dan bantuan</h2><p>Gunakan <Link to="/mulai">halaman kontak</Link> untuk kanal yang dikonfigurasi operator. Jangan mengirim password, token provider, API key, atau webhook secret melalui bantuan. Tidak ada identitas perusahaan atau kanal bantuan fiktif di dokumen ini.</p>
  </main>
}
