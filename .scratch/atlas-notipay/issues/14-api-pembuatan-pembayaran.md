# 14: API pembuatan pembayaran dua mode

**What to build:** Integrator membuat payment page atau payload QRIS menggunakan API key, mengulang request secara aman, dan membaca status. Pembayar dapat kembali ke aplikasi melalui callback setelah hasil final terlihat.

**Blocked by:** 08 — Buat payment link hingga kedaluwarsa; 13 — API key dan akses baca Merchant/Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 43, 51–59, 70–71, 102; Implementation Decisions 5, 10, 13. Expired cukup untuk demo final/redirect; sukses memakai alur yang sama dari tiket 09 bila tersedia.

- [ ] Pembuatan API menggunakan Merchant code, Nominal pokok, mode, dan header idempotensi. Mode halaman mewajibkan callback URL; mode payload tidak memerlukannya dan mengembalikan QRIS serta expiry.
- [ ] Kedua mode memakai domain pembuatan yang sama dengan dashboard: cek saldo tanpa hold, snapshot, constraint nominal, event, dan rollback atomik. Tidak menduplikasi rumus biaya atau alokasi.
- [ ] Key string tidak kosong maksimal 128 karakter, case-sensitive, scope akun/operasi, bukan per API key. Canonical intent mengabaikan urutan properti JSON tetapi menyertakan seluruh input yang memengaruhi transaksi.
- [ ] Retry identik lintas key dan request bersamaan menghasilkan transaksi sama dengan status terbaru serta snapshot asli. Conflict intent ditolak; kegagalan validasi sebelum pembentukan tidak mengikat key.
- [ ] Retry existing tidak mengulang cek saldo/readiness pembuatan, tetapi autentikasi, pencabutan key, pemilik, dan pembekuan tetap diperiksa.
- [ ] Referensi maksimal 128 karakter, deskripsi 255, metadata object maksimal 4 KiB UTF-8 diterima sesuai spesifikasi. Referensi tidak unik; metadata dikembalikan melalui API tetapi tidak bocor ke proyeksi publik.
- [ ] API detail/status mengembalikan data terbaru milik pemanggil dan tidak menghubungi provider. Serialisasi nominal integer dan timestamp UTC mengikuti kontrak bersama.
- [ ] Halaman final menunggu 5 detik lalu redirect jika callback tersedia, mempunyai tombol kembali sekarang, dan tidak redirect saat verifying. Query terkait transaksi di-encode dengan benar serta tidak menjadi bukti pembayaran.
- [ ] Tanpa callback pada pembuatan dashboard, Pembayar tetap melihat hasil. Callback invalid ditolak sebelum transaksi terbentuk.
- [ ] OpenAPI/error bisnis dan panduan idempotensi mendeskripsikan kedua mode serta retry. Tes HTTP/PostgreSQL mencakup konkurensi, lintas key, metadata, isolasi dan response-loss; browser membuktikan callback final tanpa membangun endpoint paksa sukses.
