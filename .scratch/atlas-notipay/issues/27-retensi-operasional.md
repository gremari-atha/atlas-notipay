# 27: Retensi riwayat operasional

**What to build:** Data operasional berumur pendek dibersihkan sesuai retensi tanpa menghilangkan riwayat pembayaran/Kredit, bukti minimum, deduplikasi, atau kemampuan replay. Pengguna/Admin dapat membedakan data yang dibersihkan dari tidak adanya kejadian.

**Blocked by:** 10 — Pembayaran end-to-end melalui ShopeePay nyata; 17 — Pemulihan pengiriman webhook; 18 — Inbox notifikasi dan insiden koneksi.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Story 132; Implementation Decisions 9, 11–13, 16.

- [ ] Pekerjaan persisten membersihkan log upaya webhook lebih dari 30 hari, notifikasi lebih dari 90 hari, dan respons mentah diagnostik lebih dari 7 hari menggunakan waktu terkontrol/otoritatif.
- [ ] Transaksi, ledger, penyesuaian, bukti minimum pembayaran, ikatan idempotensi, identitas provider yang sudah dikonsumsi, serta body event tidak ikut dihapus otomatis.
- [ ] Pemisahan raw response dari bukti minimum menjamin pembayaran tetap dapat dijelaskan setelah payload diagnostik dihapus. Credentials request tidak pernah menjadi bagian diagnostik tersimpan.
- [ ] Cleanup berjalan bertahap, dapat diulang/di-restart, dan tidak menghambat pekerjaan pembayaran dengan transaksi database panjang. Tidak menghapus attempt yang masih diperlukan oleh run aktif.
- [ ] Replay event lama masih bekerja setelah attempt logs dibersihkan. ID provider lama tetap tidak dapat digunakan lagi; retry idempotensi tetap mengembalikan transaksi asli.
- [ ] Inbox/unread count konsisten setelah retensi. Tautan ke log yang dibersihkan menampilkan penjelasan yang sesuai, bukan error internal atau klaim tidak pernah ada percobaan.
- [ ] Hasil/jadwal cleanup dapat diverifikasi melalui keadaan pekerjaan atau ringkasan operasional yang sudah tersedia; tidak memerlukan dependensi pada UI Admin terpadu tiket 26.
- [ ] Tes PostgreSQL/worker dengan waktu maju memeriksa tepat sebelum/pada/sesudah batas retensi, interruption/retry, referential integrity, deduplikasi, replay, dan ledger yang tetap utuh. Browser memeriksa riwayat yang sudah dibersihkan.
