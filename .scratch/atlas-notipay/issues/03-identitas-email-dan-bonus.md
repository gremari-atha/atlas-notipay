# 03: Registrasi email, verifikasi, dan bonus Kredit

**What to build:** Pengguna dapat mendaftar dan masuk dengan email/password, memverifikasi email melalui Resend, serta memperoleh bonus 1.000 Kredit tepat sekali. Akun terverifikasi diarahkan ke onboarding yang belum selesai, bukan dashboard.

**Blocked by:** 01 — Landing page dan aplikasi satu domain.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 7–9, 12, 15–16, 79; Implementation Decisions 3, 8–9, 15. Tiket 04 mengisi form Merchant; tiket ini menyediakan state dan guard onboarding, bukan bypass sementara.

- [x] Form registrasi/login/logout, verifikasi dan kirim ulang email berjalan melalui HTTP Go dengan identitas email unik serta normalisasi konsisten; plus-tag dan titik khusus provider email tidak dihapus.
- [x] Password di-hash; token verifikasi dan sesi tidak disimpan sebagai kredensial mentah yang dapat dibaca ulang. Model identitas sudah membatasi satu metode login per email untuk perluasan Google.
- [x] Resend mengirim tautan verifikasi berlaku 24 jam. Link invalid/expired menghasilkan tampilan dan jalur kirim ulang yang jelas; pengulangan verifikasi tidak membuat akun atau bonus kedua.
- [x] Verifikasi memposting bonus 1.000 tepat sekali melalui ledger dan memperbarui saldo secara atomik. Jenis bonus dibedakan dari pembelian; sumber posting mempunyai identitas unik.
- [x] Sesi opaque persisten di PostgreSQL berlaku maksimal 7 hari; logout mencabut sesi terkait. Cookie dan pemeriksaan request berbasis sesi sesuai origin deployment.
- [x] Guard backend dan frontend menolak dashboard/pembuatan pembayaran bagi akun belum terverifikasi atau onboarding belum selesai. Tujuan onboarding dapat berupa layar pengantar terkunci sampai tiket 04 tersedia.
- [x] Tidak ada akses data akun lain melalui ID atau sesi; state pembatasan akun tersedia untuk diterapkan pada setiap autentikasi ketika tiket 23 menambah tindakan Admin.
- [x] Retry, verifikasi bersamaan, dan respons hilang setelah commit tetap menghasilkan satu bonus dengan saldo/ledger konsisten. Restart tidak menghilangkan akun, sesi, atau token yang masih berlaku.
- [x] Pengujian HTTP dengan PostgreSQL nyata dan transport email terkontrol membuktikan registrasi, expired link, resend, bonus sekali, guard, login/logout, serta persistensi. Browser membuktikan perjalanan pengguna dan error form.
- [x] Jalur Resend dapat dikonfigurasi nyata; keberhasilan fixture dibedakan dari pengiriman live yang memerlukan konfigurasi deployment.

## Comments

### Implementasi — 2026-11-13

- Dua seam disetujui pengguna sebelum TDD: HTTP Go dengan PostgreSQL nyata serta transport email/waktu terkontrol; browser melalui Caddy. Baseline review: `0c5fbd3`.
- Implementasi identitas/sesi di `internal/identity`, posting bonus dan baca ledger di `internal/credit`, migrasi embedded `002`/`003`, dan halaman registrasi/login/verifikasi/onboarding di `web/src/routes`. Kontrak/config: [OpenAPI](../../../docs/openapi.yaml), [README](../../../README.md), dan `.env.example`.
- Password Argon2id (64 MiB/3 pass/4 lane), hashing maksimum dua bersamaan per proses. PBKDF2 awal menyebabkan timeout pada race detector; profiling mengonfirmasi overhead hashing, bukan deadlock database. Penggantian Argon2id memperbaiki regresi tanpa melonggarkan timeout HTTP.
- Pengujian HTTP membuktikan dua token valid dengan 12 verifikasi bersamaan, rollback bersama ketika posting ledger gagal, koneksi respons diputus setelah commit, retry, sesi 7 hari tanpa sliding expiry, logout per sesi, isolasi akun, metode login tunggal, dan pengecekan freeze pada sesi yang sudah ada. Restart PostgreSQL dan handler/pool mempertahankan akun, sesi, serta token yang belum terpakai.
- Tiga perjalanan browser akun lulus sebelum/sesudah restart: registrasi/verifikasi/onboarding/browser kedua/logout, invalid/expired link → login → resend, dan error field/kredensial. Onboarding tidak dapat dilompati; tombol konfigurasi Merchant tetap nonaktif sampai tiket 04.
- `make test` terakhir lulus: Go vet, TypeScript, seluruh tes Go dengan race detector (termasuk 9 tes HTTP dan kontrak provider offline), serta 25 eksekusi browser (12 awal, 12 sesudah restart, 1 saat database mati). Validasi `docs/openapi.yaml` juga lulus.
- Resend memakai kontrak HTTP produksi dengan endpoint fixture terkontrol. Kegagalan email tetap melaporkan 503 dan memberi jalur login/resend untuk akun yang sudah commit; tidak ada pengiriman live yang dijalankan atau diklaim. Deployment memerlukan origin HTTPS dan kredensial/domain pengirim nyata.
- Review paralel dua sumbu: Standards tanpa pelanggaran terdokumentasi, dengan dua saran non-blocking (duplikasi proyeksi akun dan metadata routing terpisah); Spec tanpa temuan. Saran perapian tidak menghalangi tiket dan dapat digabung saat endpoint berikutnya ditambahkan.
- Google/reset password, form Merchant, pembayaran nyata, serta tindakan Admin/pencabutan seluruh sesi saat freeze tetap tiket berikutnya; tidak ada bypass sementara atau endpoint mutasi akun khusus tes.
