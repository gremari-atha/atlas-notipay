# 16: Webhook bertanda tangan dengan retry otomatis

**What to build:** Aplikasi Pengguna menerima event pembayaran bertanda tangan, dengan retry otomatis maksimal satu jam. Pengguna dapat melihat event serta hasil upaya pengiriman pada detail transaksi.

**Blocked by:** 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 93–98, 101; Implementation Decisions 9, 11, 13. Memperluas detail dasar transaksi yang sudah ada; tidak memerlukan daftar/filter tiket 15.

- [ ] Event pending/verifying/success/expired mempunyai body immutable, event ID, waktu kejadian, contract version, dan status version monoton. Record berasal dari commit domain yang sama, bukan hasil polling terpisah yang dapat kehilangan event.
- [ ] URL tersedia saat event dibuat menghasilkan run otomatis dengan deadline satu jam sejak event. Tanpa URL, event tetap tersimpan tanpa run; menambahkan URL tidak mengirim seluruh event lama otomatis.
- [ ] Setiap request menandatangani timestamp Unix detik, titik, dan byte body asli memakai HMAC-SHA256 dengan secret UTF-8. Header event ID/timestamp/signature dan format `v1=` hex lowercase mengikuti spesifikasi.
- [ ] Setiap percobaan menggunakan timestamp/signature baru dengan event ID/body sama. Event ID header konsisten dengan body yang ditandatangani.
- [ ] Upaya awal segera, berikutnya dengan jeda eksponensial 10, 20, 40, 80 detik dan seterusnya; tidak memulai upaya setelah deadline. Timeout default 10 detik tidak memperpanjang jendela.
- [ ] HTTP 2xx mengakhiri run sebagai diterima. Non-2xx, timeout, dan respons hilang dicatat/retry; redirect tidak diikuti diam-diam. Tidak menjanjikan exactly-once pengiriman atau urutan kedatangan.
- [ ] Worker delivery persisten di PostgreSQL, terpisah dari transaksi database yang memposting status/biaya. Crash sebelum/sesudah pengiriman dapat mengulang request, tetapi tidak memotong Kredit atau mengganti event.
- [ ] Percobaan mengambil URL/secret terkini dan merekam versi konfigurasi tanpa secret. URL kosong tidak mengirim ke URL lama dan tidak memperpanjang deadline.
- [ ] Detail transaksi menampilkan event/run/attempt, waktu, tujuan, status HTTP/error tersanitasi, dan hasil. Event tetap dapat dilihat jika URL tidak pernah dipasang.
- [ ] Panduan verifikasi menjelaskan body mentah, constant-time compare, toleransi timestamp 5 menit, deduplikasi event ID, dan status version. Secret yang baru dibuat dapat diperoleh Pengguna untuk integrasi.
- [ ] Test endpoint penerima terkontrol membuktikan HMAC valid/invalid, duplikasi, event terbalik, deadline/restart, dan event tanpa URL; browser membuktikan riwayat pengiriman. Notifikasi ringkasan kegagalan ditambahkan tiket 26.
