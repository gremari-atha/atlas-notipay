# 26: Ringkasan dan diagnostik operasional Admin

**What to build:** Admin menelusuri keadaan platform, transaksi, koneksi, pekerjaan, pemberian Kredit, dan audit melalui dashboard operasional. Pengguna mendapat ringkasan notifikasi bila webhook Merchant-nya tetap gagal setelah retry selesai.

**Blocked by:** 10 — Pembayaran end-to-end melalui ShopeePay nyata; 17 — Pemulihan pengiriman webhook; 21 — Pemberian Kredit massal yang dapat dilanjutkan; 22 — Penyesuaian Kredit dan penyelesaian top-up expired; 23 — Blokir transaksi dan pembekuan akun; 24 — Pengaturan tarif dan expiry global.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 108, 115, 124–126; Implementation Decisions 7–9, 11–14.

- [ ] Ringkasan Admin menampilkan Pengguna, pembayaran, pembelian Kredit, biaya layanan, dan masalah operasional dari data persisten, dengan pembedaan nominal/jenis aktivitas yang benar.
- [ ] Admin dapat mencari pembayaran biasa/top-up dan melihat snapshot, bukti provider, posting Kredit, penyesuaian, event/run webhook, serta hubungan sumbernya tanpa mengubah status final.
- [ ] Halaman Operasional menampilkan kondisi koneksi, waktu upaya/keberhasilan terakhir, error tersanitasi, pekerjaan due/running/retry, serta hasil batch pemberian. Bukan dashboard token mentah.
- [ ] Navigasi menghubungkan pengguna, transaksi, Merchant Atlas, penyesuaian, batch, dan pengaturan melalui halaman fitur yang sudah ada; daftar besar berhalaman dan berfilter.
- [ ] Audit terpadu menampilkan actor, tindakan, sasaran, waktu, alasan, dan hasil dari operasi yang sudah diimplementasikan. Tidak menggandakan audit lama atau memuat secret dalam detail before/after.
- [ ] Run webhook yang gagal setelah deadline menghasilkan notifikasi Pengguna terkelompok per Merchant dalam jendela satu jam dengan jumlah dan tautan kegagalan. Tick/retry job ringkasan tidak menggandakan notifikasi.
- [ ] Kegagalan sementara sebelum akhir run tidak langsung dilabeli gagal final. Replay manual dan pemulihan tujuan tetap dapat ditelusuri dari event yang sama.
- [ ] Informasi diagnostik provider nyata dari tiket 10 memakai sumber data yang sama dengan keputusan worker; data sintetik tidak diberi label hasil provider live.
- [ ] API Admin memerlukan sesi Admin dan tidak mengekspos kredensial provider, secret webhook, token sesi, atau konfigurasi TOTP utuh.
- [ ] Tes HTTP/PostgreSQL membuktikan agregasi lintas jenis, audit, pagination, sanitasi, dan pengelompokan notifikasi pada run gagal bersamaan. Browser membuktikan penyelidikan dari ringkasan ke sumber masalah dan inbox penerima.
