import { createFileRoute, Link } from "@tanstack/react-router"

export const Route = createFileRoute("/privasi")({
  head: () => ({ meta: [{ title: "Kebijakan privasi — Atlas Notipay" }] }),
  component: Privacy,
})

function Privacy() {
  return <main id="main" className="page-section legal-content">
    <p className="eyebrow">DATA & RETENSI</p><h1>Kebijakan privasi</h1>
    <p>Registrasi email/password, verifikasi email, sesi, dan bonus Kredit sudah tersedia pada aplikasi ini. Konfigurasi Merchant dan pemrosesan pembayaran belum tersedia. Identitas legal, kontak operator, serta konfigurasi pengiriman email nyata perlu dilengkapi sebelum peluncuran.</p>
    <h2>Data yang dipakai dan tujuannya</h2><p>Layanan akun memakai email, metode login, hash password, data verifikasi/sesi, saldo dan ledger bonus Kredit untuk akses akun dan keamanan. Fitur pembayaran berikutnya akan memakai konfigurasi Merchant dan QRIS, Koneksi provider, transaksi, referensi/metadata, event, notifikasi, serta audit untuk pencocokan pembayaran, penagihan layanan, integrasi, dan bantuan. Atlas tidak meminta KYC tambahan pada versi awal.</p>
    <h2>Kredensial dan akses</h2><p>Password, API key, dan token pemulihan tidak disimpan sebagai kredensial mentah yang dapat dibaca ulang. Token provider dan webhook secret yang perlu digunakan worker disimpan terenkripsi dengan kunci deployment. Halaman Pembayar hanya memuat informasi pembayaran yang diperlukan, bukan saldo, metadata privat, atau kredensial. Data aplikasi persisten berada di PostgreSQL; frontend tidak mengakses database.</p>
    <h2>Pihak yang menerima data</h2><p>Jika dikonfigurasi operator, Resend menerima alamat email dan tautan verifikasi untuk mengirim email akun. Fixture pengujian bukan pengiriman live. Reset password, login Google, akses penyedia QRIS, dan webhook merupakan fitur tahap berikutnya; belum diaktifkan oleh implementasi akun ini.</p>
    <h2>Retensi yang disepakati</h2>
    <ul><li>Transaksi, ledger Kredit, penyesuaian, dan bukti minimum pencocokan: tidak dihapus otomatis.</li><li>Ikatan idempotensi dan identitas provider yang sudah dipakai: mengikuti riwayat transaksi.</li><li>Body event webhook: dipertahankan bersama transaksi agar dapat dikirim ulang.</li><li>Log upaya webhook: 30 hari.</li><li>Notifikasi pengguna: 90 hari.</li><li>Respons mentah provider untuk diagnostik: 7 hari, disanitasi dan dibatasi; bukti minimum pendukung pembayaran tetap disimpan.</li></ul>
    <p>Pembersihan log tidak menghapus bukti pembukuan atau deduplikasi. Penghapusan akun/data menyeluruh maupun masa retensi tambahan belum disepakati; dokumen ini tidak menjanjikan penghapusan otomatis atas riwayat yang tetap diperlukan.</p>
    <h2>Browser, cookie, dan preferensi</h2><p>Aplikasi menyimpan pilihan tema light/dark/system di localStorage browser dengan nama atlas-theme. Font dan logo disajikan dari origin yang sama; tidak ada analytics atau pelacak pemasaran yang ditambahkan. Cookie sesi Pengguna bersifat HttpOnly, SameSite=Lax, dan Secure pada deployment HTTPS, dengan masa sesi maksimal 7 hari; logout mencabut sesi terkait. Cookie Admin akan terpisah pada tahap implementasinya. Preferensi tema bukan sesi login.</p>
    <h2>Pertanyaan dan bantuan</h2><p>Gunakan <Link to="/mulai">halaman kontak</Link> untuk kanal yang dikonfigurasi operator. Jangan mengirim password, token provider, API key, atau webhook secret melalui bantuan. Tidak ada identitas perusahaan atau kanal bantuan fiktif di dokumen ini.</p>
  </main>
}
