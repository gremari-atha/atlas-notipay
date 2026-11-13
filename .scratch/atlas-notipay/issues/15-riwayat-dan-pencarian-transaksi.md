# 15: Pencarian dan riwayat transaksi

**What to build:** Pengguna dan integrator mencari pembayaran dengan filter serta pagination yang konsisten, kemudian melihat snapshot, status, dan bukti pencocokan yang tersedia tanpa mengakses data akun lain.

**Blocked by:** 14 — API pembuatan pembayaran dua mode.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 60, 76, 89; Implementation Decisions 9–10 dan 13. Bukti sukses ditampilkan bila ada; daftar dapat dibuktikan dengan transaksi pending/expired sehingga tiket 09 bukan blocker tambahan.

- [ ] Dashboard dan API menyediakan filter Merchant, status, rentang waktu, ID transaksi, dan reference ID; pencarian tidak mensyaratkan referensi unik.
- [ ] Pagination berbatas dengan urutan/cursor stabil bekerja ketika transaksi baru masuk di antara request; halaman tidak memuat seluruh riwayat ke memori.
- [ ] Detail menampilkan Nominal pokok, Kode unik, Total pembayaran, tarif/biaya snapshot, deadline, mode, referensi, dan informasi Merchant historis.
- [ ] Bukti Transaksi provider yang dikaitkan ditampilkan sebagai referensi terotorisasi bila tersedia, tanpa kredensial atau respons mentah berlebihan. Kondisi belum ada bukti dibedakan dari error baca.
- [ ] Tindakan salin link/payload menggunakan snapshot hasil asli dan menjelaskan status/expiry; tidak membuat transaksi atau kode baru.
- [ ] Loading, kosong, tidak ditemukan, error, serta filter aktif dapat dipahami di layar mobile/desktop. Data privat tidak masuk proyeksi halaman pembayaran publik.
- [ ] Filter/otorisasi dijalankan backend dan didukung query/index yang sesuai. Tidak ada pencarian lintas akun melalui ID atau cursor akun lain.
- [ ] Kontrak list diperbarui pada OpenAPI. Tes HTTP/PostgreSQL mencakup kombinasi filter, pagination saat ada insert, referensi duplikat, dan isolasi; browser membuktikan pencarian/detail/copy.
