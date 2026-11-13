# 21: Pemberian Kredit massal yang dapat dilanjutkan

**What to build:** Admin memberikan Kredit kepada daftar Pengguna atau seluruh akun terverifikasi pada saat mulai, memantau progres, dan melanjutkan pekerjaan sesudah gangguan tanpa pemberian atau pesan ganda.

**Blocked by:** 20 — Pemberian Kredit individual dengan pesan opsional.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 121–125; Implementation Decisions 7–9, 12–14.

- [ ] Form memilih beberapa Pengguna atau semua akun terverifikasi; daftar penerima disnapshot pada awal tindakan dan tidak berubah ketika akun baru terverifikasi.
- [ ] Daftar pilihan dideduplikasi. Penerima yang memang termasuk snapshot tidak hilang hanya karena proses dijalankan bertahap.
- [ ] Jumlah, alasan internal, serta pasangan pesan opsional mengikuti aturan individual; pesan sama untuk seluruh penerima batch.
- [ ] Tindakan dan penerima tersimpan di PostgreSQL. Worker memproses bertahap dengan hasil per penerima dan constraint unik tindakan/penerima.
- [ ] Posting, hasil penerima, dan notifikasi dibuat atomik; crash sebelum/sesudah commit tidak menyebabkan kredit ulang. Retry submit batch dengan identitas operasi sama tidak membuat batch baru.
- [ ] Dashboard menampilkan total, selesai, gagal, sisa, dan detail hasil berhalaman. Kegagalan satu penerima tidak menghilangkan hasil penerima lain.
- [ ] Pekerjaan dapat dilanjutkan setelah restart atau kegagalan terpulihkan dengan hanya mengerjakan penerima yang belum berhasil. Alasan/audit batch dan hasil tetap dapat ditelusuri.
- [ ] Tidak memuat seluruh volume penerima besar dalam satu transaksi HTTP panjang; proses persisten tidak membutuhkan Redis/broker.
- [ ] Tes PostgreSQL/worker membuktikan snapshot saat registrasi berjalan, deduplikasi daftar, parallel claim, restart di beberapa titik, pesan opsional, dan akurasi progres. Browser membuktikan mulai batch dan inspeksi hasil.
