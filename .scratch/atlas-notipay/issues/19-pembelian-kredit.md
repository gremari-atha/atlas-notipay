# 19: Pembelian Kredit melalui Merchant Atlas

**What to build:** Admin mengonfigurasi Merchant Atlas dan Pengguna membeli Kredit melalui QRIS, lalu melihat saldo serta notifikasi bertambah tepat sekali setelah pembayaran sukses, termasuk ketika saldo awal negatif.

**Blocked by:** 07 — Login Admin dan pemulihan TOTP; 09 — Kenali pembayaran dan potong biaya tepat sekali; 18 — Inbox notifikasi dan insiden koneksi.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 85–90, 109, 120; Implementation Decisions 4–9, 12–14. Pembuktian fitur memakai provider terkontrol; adapter live dari tiket 10 dipakai tanpa mengubah domain saat tersedia.

- [ ] Admin menyimpan satu Merchant Atlas beserta koneksi milik platform, konfigurasi nominal, dan kontak bantuan. Identitas ini tidak dapat dipilih Pengguna sebagai Merchant penerimaan pembayaran biasa.
- [ ] Perubahan Merchant Atlas diaudit, menggunakan validasi lokal/enkripsi yang sama, dan tidak memindahkan sumber QRIS/koneksi transaksi yang masih aktif.
- [ ] Form Pembelian kredit memvalidasi Nominal pokok Rp10.000–Rp5.000.000 inklusif dalam kelipatan Rp1.000. Total termasuk kode tetap memenuhi batas kanal.
- [ ] Pembuatan pembelian tidak memerlukan saldo cukup dan tidak mengenakan biaya Atlas. Memakai alokasi, snapshot, idempotensi, QRIS, expiry, dan pencocokan yang sama dengan pembayaran biasa.
- [ ] Pembelian tidak tersedia jika Merchant Atlas belum siap; tidak membuat transaksi tanpa sumber yang benar atau mengalihkannya ke Merchant pengguna.
- [ ] Sukses menambah Kredit sebesar pokok saja, memposting ledger jenis pembelian, menulis notifikasi, dan mengonsumsi bukti provider dalam satu commit. Kredit tidak bergantung pada webhook eksternal/browser.
- [ ] Saldo negatif tertutup secara aritmetika oleh penambahan; tidak dibuat dompet utang terpisah. Retry/refresh/callback tidak menggandakan Kredit.
- [ ] Halaman pembayaran top-up memakai kontak bantuan Atlas, status dan poll 10 detik. Pengguna dapat melihat riwayat pembelian, transaksi, posting, dan notifikasi sukses melalui dashboard.
- [ ] Readiness akun mencakup freeze; blokir pembayaran biasa tidak mencegah pembelian. Tindakan Admin pembatasan menyusul tiket 23, tetapi predicate tersebut sudah diuji dengan state akun terkontrol.
- [ ] Tes HTTP/PostgreSQL membuktikan batas/kelipatan, nol biaya, kode tidak dikreditkan, saldo negatif, concurrency/rollback/restart, kepemilikan platform, dan notifikasi tepat sekali. Browser membuktikan konfigurasi Admin serta perjalanan top-up Pengguna.
