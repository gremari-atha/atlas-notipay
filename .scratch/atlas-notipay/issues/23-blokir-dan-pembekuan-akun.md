# 23: Blokir transaksi dan pembekuan akun

**What to build:** Admin dapat membatasi pembuatan pembayaran atau membekukan akses akun secara terpisah, lalu membukanya kembali. Pengguna mendapat notifikasi dan transaksi yang sudah aktif tetap diselesaikan.

**Blocked by:** 13 — API key dan akses baca Merchant/Kredit; 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 115–118, 125; Implementation Decisions 3, 8, 12–14.

- [x] Detail Pengguna Admin menyediakan blokir/buka blokir transaksi serta freeze/unfreeze sebagai state dan tindakan terpisah, dengan alasan/audit dan hasil yang dapat dilihat.
- [x] Blokir menolak pembayaran biasa baru dari dashboard/API namun mengizinkan login, riwayat, dan top-up. Transaksi aktif, polling, halaman publik, serta webhook yang sudah tersedia tetap diproses.
- [x] Freeze mencabut sesi Pengguna dan menolak penggunaan semua API key selama berlaku; pembuatan pembayaran maupun pembelian Kredit baru dihentikan.
- [x] Freeze tidak menghapus saldo/riwayat, membatalkan pembayaran aktif, menutup halaman publik yang sudah dibagikan, atau menghentikan event/pengiriman transaksi aktif.
- [x] Unfreeze mengizinkan login baru dan key yang belum dicabut; sesi lama yang dicabut tidak hidup kembali. Unblock/unfreeze tidak mengubah snapshot transaksi.
- [x] Guard diterapkan backend pada setiap pemakaian sesi/key, termasuk retry idempoten, bukan hanya pada login atau visibilitas tombol UI.
- [x] Perubahan menghasilkan notifikasi persisten dan audit tanpa duplikasi pada retry. Notifikasi freeze dapat dibaca setelah akses dibuka kembali.
- [x] Race pembuatan dengan perubahan pembatasan menghasilkan keputusan atomik yang konsisten; request yang sudah commit diperlakukan sebagai transaksi aktif.
- [x] Tes HTTP/PostgreSQL membuktikan matriks dashboard/key/top-up/aktif/retry, pencabutan sesi, unfreeze, serta penyelesaian pembayaran saat dibatasi. Hook komunikasi tidak dinonaktifkan oleh guard login; interaksi delivery menyeluruh diuji kembali pada tiket 28.
- [x] Browser membuktikan tindakan Admin, pesan penolakan Pengguna, pemulihan akses, dan notifikasi terkait.

## Comments

### Implementasi — 2026-11-15

- Baseline bersih `3d7e1195c3dc794047a76fff3239bd42f47c19cc`, branch `main`. Seam sesuai tiket/spec: HTTP Go/PostgreSQL nyata dengan worker produksi terkontrol; browser melalui Caddy untuk Admin/Pengguna.
- `/admin/pengguna` menyediakan pencarian/detail Pengguna, saldo/riwayat, tindakan blokir/buka blokir dan freeze/unfreeze terpisah, alasan internal, hasil immutable serta 100 tindakan terbaru. Intent/key dipertahankan pada respons hilang/reload hingga retry dipastikan. State terkini dibaca ulang terpisah dari hasil operasi.
- Endpoint `POST /api/v1/admin/users/{id}/restrictions`, migrasi `021_account_restrictions.sql`, penguncian akun yang sama dengan pembuatan pembayaran, revokasi seluruh sesi saat freeze, dan idempotensi lintas akun/sesi Admin. State/revokasi/hasil/audit/notifikasi commit atomik. Alasan internal tidak dikirim ke inbox. Tindakan tanpa perubahan tercatat `unchanged`, tanpa notifikasi palsu.
- Red test in-flight mengungkap sesi yang lolos autentikasi sebelum freeze dapat membuat pembayaran sesudah unfreeze. Pembuatan pembayaran/top-up kini memeriksa ulang hash kredensial sesi/key di bawah account lock, sebelum retry idempoten; sesi dicabut tidak dapat hidup kembali. Blokir tetap mengizinkan retry transaksi yang sudah commit sesuai spec §10; freeze menolaknya. Worker/public checkout tidak memakai guard login ini.
- Sembilan tes `TestAccountRestriction` mencakup matriks dashboard/key/top-up/riwayat/retry, key dicabut, revokasi dua sesi/unfreeze/restart, snapshot, race pembuatan/pembatasan dan sesi in-flight, rollback pada hasil/audit/notifikasi, no-op/konkurensi/replay operasi lama, origin/metode/jenis sesi/expiry Admin, dan settlement/top-up/expiry/webhook selama freeze. Race pembuatan diuji lima pengulangan. Provider dan receiver sintetis bukan verifikasi pembayaran Shopee live.
- Browser menjadi tiga skenario independen: pemulihan lost response/reload tanpa duplikasi, presentasi aksesibel/mobile, serta dampak/pemulihan akses dan inbox. Regresi browser pembatasan+pemberian Kredit sebelum pemisahan akhir lulus sebelum/sesudah restart dan outage. `make check`, whitespace, serta parsing OpenAPI 0.23.0 lulus.
- Review Spec: **0 temuan actionable**. Review Standards memperbaiki Empty composition, memisahkan skenario tes, dan mengekstrak transport Admin bersama. Saran berbagi state pencarian/persistensi UI tidak diterapkan karena recovery state dimiliki fitur dan abstraksi hook memperluas lingkup. Tes journey tetap mempertahankan urutan perilaku yang bergantung pada lifecycle yang sama.
- Full suite final `make test GO_TEST_TIMEOUT=90m` **lulus**: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **1126,905 detik**), **52 browser sebelum restart + 52 sesudah restart + 1 outage = 105 eksekusi**. Log `/tmp/opencode/atlas-23-full-test.log`. Timeout Makefile default tidak diubah; override 90 menit dipakai sesuai permintaan. Harness membersihkan resource tes. Setelah suite final hanya catatan bukti tiket diubah, tidak ada perubahan implementasi.
