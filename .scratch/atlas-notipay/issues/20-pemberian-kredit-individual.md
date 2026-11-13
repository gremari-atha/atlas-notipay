# 20: Pemberian Kredit individual dengan pesan opsional

**What to build:** Admin menemukan Pengguna, memberikan Kredit dengan alasan internal, dan bila diinginkan menyertakan judul/isi pesan yang diterima pada inbox Pengguna setelah saldo bertambah.

**Blocked by:** 07 — Login Admin dan pemulihan TOTP; 18 — Inbox notifikasi dan insiden koneksi.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 89, 110, 115, 121, 123, 125; Implementation Decisions 8–9, 12–14.

- [ ] Admin dapat mencari/memilih satu Pengguna dan melihat identitas serta saldo/riwayat yang diperlukan untuk pemberian.
- [ ] Pemberian memerlukan jumlah Kredit valid dan alasan internal. Judul/isi pesan opsional sebagai pasangan; salah satunya saja ditolak sebelum efek saldo.
- [ ] Jenis ledger adalah pemberian Admin, bukan pembelian. Penambahan mengikuti saldo bertanda yang sudah ada tanpa menghapus riwayat atau membedakan kegunaan Kredit promo.
- [ ] Identitas operasi Admin mencegah request ulang/bersamaan karena respons hilang menghasilkan pemberian kedua. Intent berubah pada operasi sama ditolak.
- [ ] Posting Kredit, saldo, hasil tindakan, audit, dan notifikasi opsional commit bersama. Tidak ada pesan sukses yang terkirim untuk pemberian yang rollback.
- [ ] Alasan internal tidak otomatis menjadi isi notifikasi. Pesan berupa teks biasa; judul/isi yang sama tampil pada penerima tanpa HTML aktif.
- [ ] Tanpa pesan, riwayat Kredit berubah tetapi tidak ada notifikasi pemberian. Dengan pesan, satu posting hanya menghasilkan satu notifikasi.
- [ ] Admin melihat hasil tindakan; Pengguna melihat posting dan pesan melalui API/UI yang sudah ada. Pengguna biasa tidak dapat memanggil operasi pemberian.
- [ ] Tes HTTP/PostgreSQL mencakup retry/concurrency, rollback, saldo negatif, kedua kondisi pesan, dan audit tersanitasi. Browser membuktikan pencarian pengguna, submit, serta hasil pada dashboard penerima.
