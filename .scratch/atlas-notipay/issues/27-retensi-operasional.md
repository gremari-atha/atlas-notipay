# 27: Retensi riwayat operasional

**What to build:** Data operasional berumur pendek dibersihkan sesuai retensi tanpa menghilangkan riwayat pembayaran/Kredit, bukti minimum, deduplikasi, atau kemampuan replay. Pengguna/Admin dapat membedakan data yang dibersihkan dari tidak adanya kejadian.

**Blocked by:** 10 — Pembayaran end-to-end melalui ShopeePay nyata; 17 — Pemulihan pengiriman webhook; 18 — Inbox notifikasi dan insiden koneksi.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Story 132; Implementation Decisions 9, 11–13, 16.

- [x] Pekerjaan persisten membersihkan log upaya webhook lebih dari 30 hari, notifikasi lebih dari 90 hari, dan respons mentah diagnostik lebih dari 7 hari menggunakan waktu terkontrol/otoritatif.
- [x] Transaksi, ledger, penyesuaian, bukti minimum pembayaran, ikatan idempotensi, identitas provider yang sudah dikonsumsi, serta body event tidak ikut dihapus otomatis.
- [x] Pemisahan raw response dari bukti minimum menjamin pembayaran tetap dapat dijelaskan setelah payload diagnostik dihapus. Credentials request tidak pernah menjadi bagian diagnostik tersimpan.
- [x] Cleanup berjalan bertahap, dapat diulang/di-restart, dan tidak menghambat pekerjaan pembayaran dengan transaksi database panjang. Tidak menghapus attempt yang masih diperlukan oleh run aktif.
- [x] Replay event lama masih bekerja setelah attempt logs dibersihkan. ID provider lama tetap tidak dapat digunakan lagi; retry idempotensi tetap mengembalikan transaksi asli.
- [x] Inbox/unread count konsisten setelah retensi. Tautan ke log yang dibersihkan menampilkan penjelasan yang sesuai, bukan error internal atau klaim tidak pernah ada percobaan.
- [x] Hasil/jadwal cleanup dapat diverifikasi melalui keadaan pekerjaan atau ringkasan operasional yang sudah tersedia; tidak memerlukan dependensi pada UI Admin terpadu tiket 26.
- [x] Tes PostgreSQL/worker dengan waktu maju memeriksa tepat sebelum/pada/sesudah batas retensi, interruption/retry, referential integrity, deduplikasi, replay, dan ledger yang tetap utuh. Browser memeriksa riwayat yang sudah dibersihkan.

## Comments

### Implementasi — 2026-11-15

- Baseline bersih `fe95130ea160769391f9fb94a6da7a83f465ce0f`, branch `main`. Seam TDD disetujui pengguna: worker produksi/PostgreSQL nyata melalui API publik dengan waktu/transport terkontrol; browser Pengguna/Admin melalui Caddy.
- Migrasi `025_retention.sql` menambah tiga job persisten, counter `pruned_attempts` pada run dan jumlah notifikasi dibersihkan pada Pengguna. Cleanup maksimal 100 row/kategori/transaksi, budget dua detik; job dan hasil commit bersama. Tick satu detik saat backlog penuh; batch tidak penuh dijadwalkan satu menit berikutnya. Row terkunci dilewati dan diperiksa lagi. Worker cleanup independen dari polling pembayaran/provider, juga untuk koneksi idle/ditolak.
- Batas inklusif pada tepat 30/90/7 × 24 jam UTC dari waktu sumber. Run pending (termasuk lease lama/sending setelah crash) dan run dengan lease aktif tidak dibersihkan. Event/body, identitas run/replay, ledger/penyesuaian, transaksi/idempotensi, dan konsumsi provider tetap tersimpan; tidak mereset nomor upaya. Diagnostik tetap proyeksi respons allowlist terpisah dari bukti minimum, tanpa credentials request.
- Inbox menyajikan `pruned_count`, daftar dan unread count dari satu snapshot; UI menjelaskan pesan lama dibersihkan. Detail/daftar run Pengguna/Admin menampilkan `pruned_attempts`, tidak mengklaim belum pernah mengirim. Tautan kegagalan lama tetap terotorisasi dan dapat dibuka. API pekerjaan Admin menyertakan jadwal dan counter cleanup; operator juga dapat membaca `retention_jobs` tanpa UI tiket 26. Kontrak/kebijakan: `docs/retention.md`, OpenAPI dan panduan webhook/notifikasi diperbarui.
- TDD red→green: batas retensi, batching/rollback/cancel/retry/restart/konkurensi, run terkunci/aktif dan recovery, ledger/penyesuaian tetap utuh, provider ID lama tidak dapat dipakai ulang, retry pembayaran/replay idempoten, body lama dan signature baru. Tes regresi tambahan memeriksa pembacaan HTTP riwayat bersamaan dengan cleanup.
- `make check` dan validasi OpenAPI 3.1 (67 path beserta seluruh referensi lokal) lulus. Retensi/Shopee terarah dengan race detector: 16 lulus; notifikasi/webhook/operasional: 25 lulus. Browser retensi: 1 sebelum restart + 1 sesudah restart + 1 outage lulus.

#### Review Standards

- Tidak ditemukan pelanggaran standar terdokumentasi, konflik ADR, atau smell signifikan yang actionable. Tes memakai seam publik; SQL hanya untuk pengaturan fixture/fault/lock.

#### Review Spec

- Satu temuan P2 diperbaiki: pembacaan counter pruning dan attempt melalui query pool terpisah dapat mencampur snapshot saat cleanup commit. Riwayat sekarang memakai transaksi read-only repeatable-read. Tes konkurensi gagal sebelum perbaikan dan lulus tiga kali dengan race detector sesudahnya. Review ulang menyatakan temuan terselesaikan dan tidak ada isu actionable tersisa.
- **Suite penuh akhir lulus** dengan `timeout 90m make test GO_TEST_TIMEOUT=90m`, sesuai permintaan: Go vet/TypeScript dan seluruh paket Go/race lulus; HTTP/PostgreSQL **1308,938 detik**. Browser **57 sebelum restart + 57 sesudah restart + 1 outage = 115 eksekusi** lulus. Log: `/tmp/opencode/atlas-27-full-test.log`. Timeout default Makefile tidak diubah. Harness membersihkan resource tes; sesudah suite hanya bukti hasil pada tiket ini yang diperbarui, tanpa perubahan implementasi/tes.
