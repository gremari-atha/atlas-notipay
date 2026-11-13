# 08: Buat payment link hingga kedaluwarsa

**What to build:** Pengguna membuat pembayaran dari dashboard dan membagikan halaman publik dengan QRIS bernominal, rincian harga, kontak, serta tenggat. Pembayaran yang tidak dikonfirmasi melewati pending, verifying, dan expired secara persisten tanpa memotong Kredit.

**Blocked by:** 04 — Onboarding Merchant pertama dari payload QRIS.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 40–47, 62–69, 72, 77–78, 80–83, 129; Implementation Decisions 4–7, 9–11, 13. Pengakuan sukses/provider dikerjakan pada tiket 09; event awal dan transisi sudah dicatat pada tiket ini.

- [ ] Form pembuatan memilih Merchant dan Nominal pokok, memeriksa saldo terhadap biaya half-up pada tarif snapshot, lalu membuat transaksi tanpa hold/pemotongan. Tarif awal 0,5%, expiry 15 menit, tambahan pengecekan 2 menit.
- [ ] Idempotensi intent dashboard memakai key stabil untuk retry/klik ganda, scope akun/operasi, dan hasil terbaru. Input invalid sebelum commit tidak mengikat key; intent berbeda setelah terikat ditolak.
- [ ] Alokasi Total pembayaran unik per koneksi lintas Merchant untuk status aktif. Constraint PostgreSQL menutup race; rentang habis, kandidat melebihi Rp10 juta, dan collision acak ditangani tanpa record parsial.
- [ ] Konversi TLV mengubah tipe/nominal/CRC saja, mempertahankan tag lain, dan menghasilkan QRIS deterministik. Snapshot mencakup nominal, biaya/tarif, informasi Merchant, QRIS dan seluruh deadline.
- [ ] Transaksi, alokasi, idempotensi, event awal immutable/version, dan kebutuhan pekerjaan disimpan atomik. Fondasi outbox dan pekerjaan PostgreSQL dapat digunakan tiket berikutnya tanpa mengirim webhook dahulu.
- [ ] Halaman dengan public token opaque menampilkan rincian, instruksi, WhatsApp, QRIS, dan countdown tanpa login. Proyeksi publik tidak membocorkan metadata privat, saldo, atau kredensial.
- [ ] QRIS tersembunyi pada expiry walau hasil polling terakhir masih pending. Backend transisi ke verifying lalu expired menggunakan waktu server; expired final melepaskan nominal tetapi tidak menghapus riwayat.
- [ ] Worker mengejar deadline sesudah restart tanpa memperpanjangnya. Kegagalan fetch browser tidak ditafsirkan sebagai sukses/expired.
- [ ] Polling status browser 10 detik saat tab terlihat, dijeda saat tersembunyi, segera refresh saat kembali, dan berhenti setelah final. Pembacaan status tidak meminta provider.
- [ ] Dashboard menyediakan detail pembayaran dan salin link/payload dari hasil yang tersimpan. Konten halaman expired menyatakan tidak terkonfirmasi, bukan memastikan uang tidak masuk.
- [ ] Tes HTTP/PostgreSQL membuktikan konkurensi alokasi/idempotensi, half-up, saldo tidak berubah, rollback/outbox, deadline tepat pada batas, reuse nominal final, dan restart. Validator QRIS independen serta tes browser membuktikan payload dan pengalaman expiry.
