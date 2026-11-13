# 11: Kelola beberapa Merchant dan koneksi bersama

**What to build:** Pengguna mengelola beberapa Merchant, berbagi Koneksi provider, memperbarui token, dan mengarsipkan konfigurasi tanpa merusak transaksi aktif atau riwayat lama.

**Blocked by:** 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 21–23, 28–31, 34–39; Implementation Decisions 4–7 dan 13. Perilaku dapat dibuktikan dengan provider uji; adapter live tiket 10 bukan prasyarat.

- [ ] Dashboard Merchant mendukung daftar, tambah, edit yang diperbolehkan, dan arsip; dashboard Koneksi provider menampilkan koneksi yang dipakai bersama, readiness, serta waktu/hasil pengecekan terakhir.
- [ ] Merchant baru dapat memilih koneksi milik akun yang sama atau membuat koneksi baru. Koneksi akun lain dan Merchant Atlas tidak dapat dipilih.
- [ ] Beberapa Merchant dengan koneksi sama berbagi pekerjaan polling dan constraint Total pembayaran aktif; filter outlet kosong/terisi mengikuti aturan tepat yang disepakati.
- [ ] Kode tetap dan unik; kode Merchant historis tidak didaur ulang. Nama/WhatsApp baru hanya memengaruhi snapshot transaksi yang dibuat kemudian.
- [ ] QRIS, pemilihan koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif. Penguncian backend menutup race dengan pembuatan transaksi bersamaan.
- [ ] Token untuk akun provider yang sama dapat diganti saat transaksi aktif tanpa membuat namespace atau menghapus konsumsi ID provider. Readback tetap menyamarkan token; perubahan membuka percobaan akses kembali.
- [ ] Perubahan token bukan bukti pemulihan koneksi; hasil akses nyata/adapter menentukan kondisi pulih. Salah akun tidak dianggap rotasi identitas yang sah.
- [ ] Arsip menolak pembayaran baru, mempertahankan proses transaksi aktif, dan tidak menutup dashboard meskipun Merchant terakhir diarsipkan.
- [ ] Tes membuktikan dua Merchant satu koneksi, isolasi akun, filter outlet, collision total lintas Merchant, penguncian perubahan, snapshot historis, rotasi token, dan arsip ketika pembayaran masih aktif.
