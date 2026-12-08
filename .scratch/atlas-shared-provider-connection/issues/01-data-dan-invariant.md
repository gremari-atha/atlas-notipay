# 01: Hubungan koneksi internal dan invariant data

Status: ready-for-agent
Progress: complete-offline

**What to build:** Migrasi aditif sumber dedicated/internal_user, invariant kepemilikan, proyeksi diagnostik aman permanen, serta keputusan domain sesuai spec.

**Blocked by:** Tidak ada.

- [x] Konfigurasi lama tetap dedicated; koneksi dan riwayat tidak dipindahkan.
- [x] Hanya Merchant Atlas boleh memakai koneksi lintas pemilik; pemilik koneksi immutable.
- [x] Diagnostik koneksi yang pernah dipakai Atlas tidak membocorkan record pembeli.
- [x] Tes migrasi/invariant dan proyeksi privat lulus.

## Comments

Implementasi dimulai 2026-12-09; detail penerimaan mengikuti spec yang disetujui.

Migrasi 030, ADR 0005, glossary, ownership trigger dan marker privasi permanen
selesai. Tes migrasi membandingkan pembayaran/event/ledger; canary raw feed tidak
muncul di proyeksi Pengguna/integrasi, termasuk sesudah lepas. Pengujian hanya DB
disposable. Lihat `docs/atlas-shared-verification.md`.
