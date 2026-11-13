# 24: Pengaturan tarif dan expiry global

**What to build:** Admin mengubah tarif biaya layanan dan tenggat pembayaran untuk transaksi berikutnya, sementara harga marketing mengikuti tarif terbaru dan pembayaran yang sudah dibuat mempertahankan aturan aslinya.

**Blocked by:** 07 — Login Admin dan pemulihan TOTP; 08 — Buat payment link hingga kedaluwarsa.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 2, 47, 80–81, 119, 125; Implementation Decisions 5, 8–9, 13–14.

- [ ] Halaman Pengaturan Admin membaca/mengubah konfigurasi persisten dengan nilai awal tarif 0,5% dan expiry 15 menit. Pengguna/Merchant tidak memperoleh override.
- [ ] Tarif direpresentasikan decimal tepat dan expiry sebagai durasi valid; input negatif/tidak dapat direpresentasikan ditolak dengan error field. Tarif nol diperbolehkan tanpa biaya minimum tersembunyi.
- [ ] Perubahan dicatat dengan versi/waktu/actor/audit. Pembuatan transaksi menangkap satu versi konsisten meskipun Admin mengubah konfigurasi bersamaan.
- [ ] Transaksi baru memakai tarif/expiry baru; transaksi lama mempertahankan biaya, QRIS, dan deadline snapshot. Tambahan pengecekan tetap 2 menit.
- [ ] Landing membaca tarif terkini dari sumber konfigurasi yang sama. Copy produk menjelaskan tarif disimpan ketika pembayaran dibuat.
- [ ] Tidak ada pembaruan massal biaya/deadline transaksi lama sebagai efek perubahan pengaturan. Retry idempoten tetap mengembalikan snapshot asli.
- [ ] Tes HTTP/PostgreSQL membuktikan perubahan, otorisasi, audit, pembuatan bersamaan, half-up/tarif nol, dan snapshot lama; browser membuktikan formulir Admin serta tarif publik yang diperbarui.
