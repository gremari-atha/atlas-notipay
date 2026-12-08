# 05: Verifikasi akhir dan panduan cutover koneksi bersama

Status: ready-for-agent
Progress: complete-offline; live-cutover-not-authorized-or-performed

**What to build:** Dokumentasi kontrak/operasi, regresi terarah lintas fitur, dan laporan bukti termasuk batas uji live.

**Blocked by:** 04 — UI sumber koneksi Admin dan penanda pemilik internal.

- [x] OpenAPI dan panduan operasi menjelaskan sumber, isolasi, freeze, dan pemulihan.
- [x] Gate verifikasi akhir dijalankan tanpa pengulangan full suite tiap tahap.
- [x] Cutover tidak menghapus koneksi/riwayat lama atau menggabungkan konsumsi lintas ID.
- [x] Hasil otomatis dibedakan dari uji live; live hanya dengan izin baru/pemilik standby.
- [x] Semua kriteria spec ditelusuri ke tes/bukti; kebutuhan tindakan manusia dilaporkan.

## Comments

2026-12-09: Implementasi dan verifikasi offline selesai. Regresi race terpadu
68 lulus; kontrak/integrasi/audit/webhook 42 lulus; internal 64 lulus; source
switch/commit guard dan balapan ledger terarah lulus. Browser 5 lulus ditambah
run akhir internal 1 lulus; build/typecheck/vet/diff dan 527 referensi OpenAPI lulus.

Matriks acceptance dan batas bukti: `docs/atlas-shared-verification.md`.
Panduan cutover/rollback: `docs/atlas-shared-connection.md`. Tidak melakukan
cutover development/produksi, login/OTP atau pembayaran GoPay live, commit/push,
penghapusan koneksi lama, atau konsolidasi konsumsi historis. Penerimaan riil
memerlukan izin baru, backup, pemilik tersedia, verifikasi QRIS/tujuan dan dua
jenis pembayaran berizin. Sesi ready bukan bukti otomatis kepemilikan QRIS.
