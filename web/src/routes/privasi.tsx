import { createFileRoute, Link } from "@tanstack/react-router"

export const Route = createFileRoute("/privasi")({
  head: () => ({ meta: [{ title: "Kebijakan privasi — Atlas Notipay" }] }),
  component: Privacy,
})

function Privacy() {
  return <main id="main" className="page-section legal-content">
    <p className="eyebrow">DATA & RETENSI</p><h1>Kebijakan privasi</h1>
    <p>Registrasi email/password atau Google, verifikasi email, sesi, bonus Kredit, dan konfigurasi Merchant pertama sudah tersedia pada aplikasi ini. Pemrosesan pembayaran belum tersedia. Identitas legal, kontak operator, serta konfigurasi pengiriman email dan Google nyata perlu dilengkapi sebelum peluncuran.</p>
    <h2>Data yang dipakai dan tujuannya</h2><p>Layanan akun memakai email, metode login, hash password untuk akun password atau identitas Google (subject) untuk akun Google, data verifikasi/sesi, saldo dan ledger bonus Kredit untuk akses akun dan keamanan. Konfigurasi Merchant memakai QRIS dan kredensial Koneksi provider yang disimpan terenkripsi. Fitur pembayaran berikutnya akan memakai transaksi, referensi/metadata, event, notifikasi, serta audit untuk pencocokan pembayaran, penagihan layanan, integrasi, dan bantuan. Atlas tidak meminta KYC tambahan pada versi awal.</p>
    <h2>Kredensial dan akses</h2><p>Password, API key, dan token pemulihan tidak disimpan sebagai kredensial mentah yang dapat dibaca ulang. Token provider dan webhook secret yang perlu digunakan worker disimpan terenkripsi dengan kunci deployment. Halaman Pembayar hanya memuat informasi pembayaran yang diperlukan, bukan saldo, metadata privat, atau kredensial. Data aplikasi persisten berada di PostgreSQL; frontend tidak mengakses database.</p>
    <h2>Pihak yang menerima data</h2><p>Jika dikonfigurasi operator, Resend menerima alamat email dan tautan verifikasi untuk mengirim email akun. Saat Anda memilih Google, browser diarahkan ke Google untuk autentikasi; Atlas menerima identitas Google dan klaim email terverifikasi melalui pertukaran kode di server. Atlas tidak menerima password Google dan tidak menyimpan access token, refresh token, atau ID token Google. Fixture pengujian bukan bukti pengiriman email atau login Google live. Reset password, akses penyedia QRIS, dan webhook merupakan fitur tahap berikutnya.</p>
    <h2>Retensi yang disepakati</h2>
    <ul><li>Transaksi, ledger Kredit, penyesuaian, dan bukti minimum pencocokan: tidak dihapus otomatis.</li><li>Ikatan idempotensi dan identitas provider yang sudah dipakai: mengikuti riwayat transaksi.</li><li>Body event webhook: dipertahankan bersama transaksi agar dapat dikirim ulang.</li><li>Log upaya webhook: 30 hari.</li><li>Notifikasi pengguna: 90 hari.</li><li>Respons mentah provider untuk diagnostik: 7 hari, disanitasi dan dibatasi; bukti minimum pendukung pembayaran tetap disimpan.</li></ul>
    <p>Pembersihan log tidak menghapus bukti pembukuan atau deduplikasi. Penghapusan akun/data menyeluruh maupun masa retensi tambahan belum disepakati; dokumen ini tidak menjanjikan penghapusan otomatis atas riwayat yang tetap diperlukan.</p>
    <h2>Browser, cookie, dan preferensi</h2><p>Aplikasi menyimpan pilihan tema light/dark/system di localStorage browser dengan nama atlas-theme. Font dan logo disajikan dari origin yang sama; tidak ada analytics atau pelacak pemasaran yang ditambahkan. Cookie sesi Pengguna bersifat HttpOnly, SameSite=Lax, dan Secure pada deployment HTTPS, dengan masa sesi maksimal 7 hari; logout mencabut sesi terkait. Login Google memakai cookie sementara dengan perlindungan yang sama, khusus path callback, maksimal 10 menit dan dihapus saat callback; hanya hash pengikat flow disimpan di PostgreSQL dan flow kedaluwarsa dibersihkan saat login Google berikutnya dimulai. Cookie Admin akan terpisah pada tahap implementasinya. Preferensi tema bukan sesi login.</p>
    <h2>Pertanyaan dan bantuan</h2><p>Gunakan <Link to="/mulai">halaman kontak</Link> untuk kanal yang dikonfigurasi operator. Jangan mengirim password, token provider, API key, atau webhook secret melalui bantuan. Tidak ada identitas perusahaan atau kanal bantuan fiktif di dokumen ini.</p>
  </main>
}
