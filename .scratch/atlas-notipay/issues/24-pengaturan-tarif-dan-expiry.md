# 24: Pengaturan tarif dan expiry global

**What to build:** Admin mengubah tarif biaya layanan dan tenggat pembayaran untuk transaksi berikutnya, sementara harga marketing mengikuti tarif terbaru dan pembayaran yang sudah dibuat mempertahankan aturan aslinya.

**Blocked by:** 07 — Login Admin dan pemulihan TOTP; 08 — Buat payment link hingga kedaluwarsa.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 2, 47, 80–81, 119, 125; Implementation Decisions 5, 8–9, 13–14.

- [x] Halaman Pengaturan Admin membaca/mengubah konfigurasi persisten dengan nilai awal tarif 0,5% dan expiry 15 menit. Pengguna/Merchant tidak memperoleh override.
- [x] Tarif direpresentasikan decimal tepat dan expiry sebagai durasi valid; input negatif/tidak dapat direpresentasikan ditolak dengan error field. Tarif nol diperbolehkan tanpa biaya minimum tersembunyi.
- [x] Perubahan dicatat dengan versi/waktu/actor/audit. Pembuatan transaksi menangkap satu versi konsisten meskipun Admin mengubah konfigurasi bersamaan.
- [x] Transaksi baru memakai tarif/expiry baru; transaksi lama mempertahankan biaya, QRIS, dan deadline snapshot. Tambahan pengecekan tetap 2 menit.
- [x] Landing membaca tarif terkini dari sumber konfigurasi yang sama. Copy produk menjelaskan tarif disimpan ketika pembayaran dibuat.
- [x] Tidak ada pembaruan massal biaya/deadline transaksi lama sebagai efek perubahan pengaturan. Retry idempoten tetap mengembalikan snapshot asli.
- [x] Tes HTTP/PostgreSQL membuktikan perubahan, otorisasi, audit, pembuatan bersamaan, half-up/tarif nol, dan snapshot lama; browser membuktikan formulir Admin serta tarif publik yang diperbarui.

## Comments

### Implementasi — 2026-11-15

- Baseline bersih `e629ed7711f8916114bcf8f66ded16e5dd72a3ad`, branch `main`. Pengguna menyetujui dua seam TDD: HTTP/PostgreSQL dan browser.
- `/admin/pengaturan` dan `GET/PUT /api/v1/admin/settings` menyediakan tarif decimal tepat, durasi detik, versi/waktu/actor, alasan wajib, error field, serta pemulihan setelah respons hilang. Compare-and-set versi mencegah formulir lama menimpa konfigurasi terbaru. Guard sesi Admin dan Origin mengikuti pola backend yang ada.
- Migrasi `022_settings_versions.sql` mempertahankan nilai konfigurasi yang sudah ada, menambahkan versi/actor dan riwayat versi. Konfigurasi, riwayat, dan audit `global_settings_updated` commit atomik; fault injection membuktikan rollback bila riwayat/audit gagal.
- `numeric(9,6)` divalidasi sebelum cast, tanpa float atau pembulatan diam-diam. Tarif 0–999.999999; durasi integer 1–2147483647 detik, aman bersama jendela pengecekan tetap 120 detik. Snapshot privat baru menyimpan `settings_version` dan `payment_expiry_seconds`; tidak ada backfill snapshot/deadline/biaya/QRIS lama atau perubahan fingerprint idempotensi.
- Enam tes HTTP utama dengan race detector (**27 eksekusi termasuk subtes**) lulus: persistensi/version/audit, invalid decimal/durasi dan error field, half-up/tarif nol/snapshot/restart/retry, pembuatan in-flight saat konfigurasi diubah, konflik dua formulir/rollback, serta otorisasi/Origin/tanpa override. Pembelian kredit menangkap versi/durasi baru tetapi tetap bebas biaya Atlas. Regresi pembayaran/integrasi/pembelian Kredit lulus (**210,286 detik**).
- Browser formulir Admin lulus sebelum/sesudah restart dan outage: invalid field, decimal enam digit, tarif nol, SSR tanpa JavaScript, refresh publik, formulir stale, respons simpan hilang, reload, audit, aksesibilitas/mobile. Harness restart kini mengubah konfigurasi melalui endpoint Admin produksi, bukan SQL. Bukti ini memakai provider/akun disposable, bukan pembayaran Shopee live.
- Review Standards: **0 temuan actionable**. Review Spec: **0 temuan actionable**. `make check`, whitespace, serta parsing YAML dan seluruh referensi lokal OpenAPI lulus.
- Suite penuh final `make test GO_TEST_TIMEOUT=90m` **lulus**: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **1124,116 detik**), **53 browser sebelum restart + 53 sesudah restart + 1 outage = 107 eksekusi**. Log `/tmp/opencode/atlas-24-full-test.log`. Timeout Makefile default tidak diubah; override 90 menit dipakai sesuai permintaan. Harness membersihkan resource tes. Setelah suite dimulai hanya catatan bukti tiket dan nomor versi OpenAPI diubah, tidak ada perubahan implementasi.
