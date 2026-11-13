# 18: Inbox notifikasi dan insiden koneksi

**What to build:** Pengguna melihat notifikasi operasional melalui inbox dan lonceng, menandainya dibaca, serta memperoleh satu pesan per insiden token dan pesan saat koneksi benar-benar pulih atau saldo menjadi negatif.

**Blocked by:** 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 103–107, 109; Implementation Decisions 7–9, 12–13. Pemicu pembelian/pemberian/pembatasan dan ringkasan webhook dilengkapi oleh tiket fitur masing-masing.

- [ ] Notifikasi persisten memiliki jenis, judul, isi, waktu, read state, tautan objek, serta identitas deduplikasi yang dapat digunakan pemicu berikutnya.
- [ ] Inbox menyediakan daftar berhalaman, filter belum dibaca, tandai satu dan semua dibaca. Header menampilkan unread count yang konsisten dengan daftar.
- [ ] Jumlah notifikasi diperbarui tiap 30 detik saat dashboard aktif dan segera saat tab kembali terlihat. Polling ini tidak memicu provider.
- [ ] Penolakan kredensial terkonfirmasi memulai satu insiden/notifikasi, bukan pesan per tick. Token baru yang tetap ditolak tidak memulai spam insiden baru sebelum pemulihan.
- [ ] Notifikasi pulih hanya muncul setelah provider/adapter berhasil diakses, bukan saat token disimpan. Gangguan sementara tidak diberi judul token invalid.
- [ ] Status koneksi yang perlu diperbaiki dan tautannya dapat dilihat dari dashboard; inbox memakai sumber insiden yang sama dengan worker, bukan interpretasi ulang di browser.
- [ ] Saldo melintasi dari tidak negatif ke negatif menghasilkan satu notifikasi bersama commit posting. Saldo yang tetap negatif tidak menghasilkan notifikasi per biaya berikutnya.
- [ ] Tidak ada notifikasi individual untuk setiap sukses pembayaran pelanggan. Tidak mengirim email operasional tambahan.
- [ ] Read/unread, daftar, dan tautan objek tunduk pada kepemilikan akun. Objek arsip atau data diagnostik yang nanti dibersihkan memiliki tampilan yang jelas.
- [ ] Tes HTTP/PostgreSQL membuktikan deduplikasi/retry/concurrency, pulih nyata, crossing saldo, isolasi, serta read-all. Browser membuktikan inbox, badge, filter, dan interval terkontrol.
