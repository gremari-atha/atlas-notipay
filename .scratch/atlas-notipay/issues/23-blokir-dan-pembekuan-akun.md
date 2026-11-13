# 23: Blokir transaksi dan pembekuan akun

**What to build:** Admin dapat membatasi pembuatan pembayaran atau membekukan akses akun secara terpisah, lalu membukanya kembali. Pengguna mendapat notifikasi dan transaksi yang sudah aktif tetap diselesaikan.

**Blocked by:** 13 — API key dan akses baca Merchant/Kredit; 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 115–118, 125; Implementation Decisions 3, 8, 12–14.

- [ ] Detail Pengguna Admin menyediakan blokir/buka blokir transaksi serta freeze/unfreeze sebagai state dan tindakan terpisah, dengan alasan/audit dan hasil yang dapat dilihat.
- [ ] Blokir menolak pembayaran biasa baru dari dashboard/API namun mengizinkan login, riwayat, dan top-up. Transaksi aktif, polling, halaman publik, serta webhook yang sudah tersedia tetap diproses.
- [ ] Freeze mencabut sesi Pengguna dan menolak penggunaan semua API key selama berlaku; pembuatan pembayaran maupun pembelian Kredit baru dihentikan.
- [ ] Freeze tidak menghapus saldo/riwayat, membatalkan pembayaran aktif, menutup halaman publik yang sudah dibagikan, atau menghentikan event/pengiriman transaksi aktif.
- [ ] Unfreeze mengizinkan login baru dan key yang belum dicabut; sesi lama yang dicabut tidak hidup kembali. Unblock/unfreeze tidak mengubah snapshot transaksi.
- [ ] Guard diterapkan backend pada setiap pemakaian sesi/key, termasuk retry idempoten, bukan hanya pada login atau visibilitas tombol UI.
- [ ] Perubahan menghasilkan notifikasi persisten dan audit tanpa duplikasi pada retry. Notifikasi freeze dapat dibaca setelah akses dibuka kembali.
- [ ] Race pembuatan dengan perubahan pembatasan menghasilkan keputusan atomik yang konsisten; request yang sudah commit diperlakukan sebagai transaksi aktif.
- [ ] Tes HTTP/PostgreSQL membuktikan matriks dashboard/key/top-up/aktif/retry, pencabutan sesi, unfreeze, serta penyelesaian pembayaran saat dibatasi. Hook komunikasi tidak dinonaktifkan oleh guard login; interaksi delivery menyeluruh diuji kembali pada tiket 28.
- [ ] Browser membuktikan tindakan Admin, pesan penolakan Pengguna, pemulihan akses, dan notifikasi terkait.
