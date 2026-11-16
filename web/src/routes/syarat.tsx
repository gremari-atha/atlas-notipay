import { createFileRoute, Link } from "@tanstack/react-router"

export const Route = createFileRoute("/syarat")({
  head: () => ({ meta: [{ title: "Syarat & ketentuan — Atlas Notipay" }] }),
  component: Terms,
})

function Terms() {
  return <main id="main" className="page-section legal-content">
    <p className="eyebrow">INFORMASI LAYANAN</p><h1>Syarat & ketentuan</h1>
    <p>Dokumen ini menjelaskan perilaku produk yang disepakati. Atlas menyediakan akun dan pemrosesan pembayaran sesuai konfigurasi deployment. Identitas legal, domain produksi, dan kontak operator tidak ditetapkan di source; operator perlu melengkapinya sebelum peluncuran. Dokumen ini bukan opini hukum.</p>
    <h2>QRIS dan dana pembayaran</h2><p>Pengguna memakai QRIS miliknya sendiri dan bertanggung jawab atas hak penggunaan QRIS serta Koneksi provider. Dana Pembayar masuk langsung ke provider Pengguna. Atlas tidak menampung atau mencairkan dana tersebut, bukan integrasi resmi provider, PJP, atau Bank Indonesia, dan tidak menerbitkan invoice resmi provider.</p>
    <h2>Pencocokan dan penggunaan khusus</h2><p>Gunakan QRIS khusus Atlas dan jaga token provider. Atlas mencocokkan nominal tepat, status sukses, sumber/outlet, waktu, serta identitas provider yang belum digunakan. Catatan provider tidak memiliki keterikatan resmi dengan transaksi Atlas; pembayaran luar Atlas atau salinan QRIS lama dapat memenuhi aturan dan salah dikaitkan. Tidak ada jaminan bebas salah kait. Pembayaran kurang, lebih, atau gabungan pembayaran tidak diterima sebagai kecocokan.</p>
    <h2>Batas waktu dan finalitas</h2><p>Batas pembayaran mengikuti pengaturan yang disimpan saat transaksi dibuat. Sesudah tenggat, QRIS disembunyikan dan tersedia 2 menit penyelesaian pengecekan atas pembayaran tepat waktu, bukan tambahan waktu membayar. Expiry bersifat logis di Atlas; QRIS tetap dapat menerima dana di provider. Status sukses dan kedaluwarsa final. Pembayaran terlambat tidak otomatis mengubah transaksi kedaluwarsa menjadi sukses.</p>
    <h2>Biaya dan Kredit</h2><p>Tarif terbaru tersedia di <Link to="/" hash="kredit">halaman tarif</Link>. Biaya memakai Nominal pokok tanpa Kode unik dan tarif saat transaksi dibuat, dibulatkan ke Kredit terdekat dengan pecahan 0,5 naik. Biaya dipotong sekali setelah sukses, tanpa hold saat dibuat. Transaksi yang sudah diterima tetap diselesaikan jika keberhasilan bersamaan membuat saldo negatif; transaksi biasa baru memerlukan Kredit yang cukup.</p><p>Satu Kredit membayar Rp1 biaya layanan. Kredit tidak dapat ditransfer, dicairkan, atau direfund. Pembelian melalui Merchant Atlas sebesar Rp10.000–Rp5.000.000, kelipatan Rp1.000, menambah Kredit sebesar Nominal pokok tanpa Kode unik dan tanpa biaya Atlas tambahan. Pemberian Admin bukan pembelian. Koreksi dicatat sebagai Penyesuaian kredit terpisah, tidak mengubah riwayat asal.</p>
    <h2>Gangguan, bantuan, dan refund</h2><p>Integrasi provider tidak resmi dapat berubah, terganggu, atau menolak kredensial. Pengujian live terbatas tidak menjamin dukungan semua aplikasi QRIS atau kesiapan setiap deployment. Atlas tidak menjanjikan SLA deteksi atau kapasitas yang belum diuji. Pembayar menghubungi Pengguna penerima dana untuk pembayaran bermasalah dan refund uang; refund tersebut tidak otomatis mengembalikan biaya Atlas. Pembelian Kredit yang dibayar tetapi kedaluwarsa perlu diteliti Atlas dan dapat diselesaikan melalui penyesuaian tertaut, tanpa membuka kembali status asal.</p>
    <h2>Data dan kontak</h2><p>Riwayat transaksi, ledger, dan bukti minimum pencocokan tidak dihapus otomatis. Rincian kategori, akses, dan retensi dijelaskan dalam <Link to="/privasi">kebijakan privasi</Link>. Lihat <Link to="/mulai">kontak dan arah registrasi</Link> untuk ketersediaan layanan.</p>
  </main>
}
