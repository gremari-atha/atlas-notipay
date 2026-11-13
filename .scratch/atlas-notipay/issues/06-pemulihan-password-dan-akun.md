# 06: Pemulihan password dan pengelolaan akun

**What to build:** Pengguna melihat email/metode login dan memulihkan password akun email/password melalui tautan email sekali pakai. Reset membatalkan sesi lama tanpa menambahkan metode password ke akun Google.

**Blocked by:** 03 — Registrasi email, verifikasi, dan bonus Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 13–14, 17; Implementation Decisions 3 dan 13. Model metode login berasal dari tiket 03; integrasi Google live tidak diperlukan untuk menguji penolakan reset bagi identitas Google.

- [x] Halaman Akun menampilkan email dan metode login aktual melalui API. Pengelolaan password hanya tersedia untuk identitas email/password.
- [x] Alur lupa/reset password menggunakan Resend dan token sekali pakai dengan expiry 1 jam. Token mentah tidak disimpan sebagai rahasia yang dapat dibaca ulang.
- [x] Reset berhasil memperbarui hash password dan mencabut seluruh sesi lama secara atomik. Password baru dapat dipakai login kembali; sesi lama tidak hidup kembali.
- [x] Dua request reset menggunakan token sama hanya dapat menerapkan satu perubahan. Token expired/invalid/terpakai mendapat hasil yang konsisten dan tampilan yang jelas.
- [x] Permintaan pada identitas Google tidak membuat password atau metode login kedua, sekalipun emailnya sama.
- [x] Read API Akun dan operasi password membatasi pemilik serta autentikasi yang sesuai; token reset bukan kredensial untuk membaca dashboard.
- [x] Pengujian HTTP/PostgreSQL mencakup expiry terkontrol, satu kali pakai, request bersamaan, pencabutan sesi, serta identitas non-password. Browser mencakup meminta link, mengganti password, error, dan login ulang.

## Comments

### Implementasi — 2026-11-14

- Pengguna menyetujui seam sebelum TDD: HTTP Go + PostgreSQL nyata dengan waktu/transport Resend terkontrol, serta browser melalui stack aplikasi/Caddy. Baseline review: `31e8ddfa3312b8f75de83edfc0849a10012fb8c4`.
- `/akun` memakai `/api/v1/auth/me` pemilik sesi, tanpa bypass verifikasi/onboarding dashboard dan tanpa cache. Email/metode aktual ditampilkan termasuk sebelum onboarding; pengelolaan password hanya untuk akun password. `/lupa-password` tersedia dari login; akun Google mendapat instruksi memakai Google, bukan password kedua.
- Migrasi `006_password_resets.sql` menyimpan SHA-256 token saja, expiry tepat satu jam. Request memakai Resend sinkron sesudah commit, dibatasi satu penerbitan per menit per akun secara persisten, termasuk pengiriman gagal. Tidak ada outbox plaintext atau sukses email palsu; email tidak dikenal diakui tanpa membuat akun/mengirim email. Resend memakai konfigurasi verifikasi yang sama.
- Reset atomik memperbarui Argon2id, mencabut seluruh sesi lama, dan menandai seluruh tautan reset akun yang belum dipakai. Replay/expired/invalid konsisten `reset_invalid` (400). Tidak membuat sesi, bonus, verifikasi email, onboarding, atau membuka freeze. Akun/sesi lain tidak terpengaruh. Token tidak dapat membaca Akun/dashboard.
- TDD mereproduksi sesi yang hidup kembali dari login password lama bersamaan dengan reset. Login kini mengunci akun dan memeriksa ulang hash yang tadi diverifikasi sebelum menerbitkan sesi; reset memakai lock akun yang sama. Tes trigger penjadwalan membuktikan perbaikan melalui HTTP, bukan assertion layout tabel.
- 12 tes HTTP terarah lulus dengan race detector: expiry tepat satu jam dan satu detik sebelum expiry, password invalid tidak menghabiskan token, delapan reset serentak hanya satu password pemenang, tautan lama terinvalidasi, rollback kegagalan sesudah pencabutan sesi, persistensi sesudah restart, seluruh sesi lama ditolak, isolasi pemilik, Google termasuk token fixture non-password, unknown email, Origin, freeze, serta rate limit/pengiriman gagal dapat dipulihkan.
- Empat perjalanan browser terarah lulus sebelum/sesudah restart kelima service: Akun → lupa → reset → login ulang dan penolakan cookie lama, invalid/expired/terpakai, kirim dari Akun/rate limit, dan metode Google tanpa pengelolaan password. Pemeriksaan axe pada form reset lulus. Bukti ini memakai fixture disposable, **bukan pengiriman Resend live**; uji inbox/domain pengirim/HTTPS nyata tetap tugas operator.
- Review paralel Standards meminta mematikan trace pemulihan agar tidak menangkap token/password dan memisahkan tes HTTP multi-kontrak; keduanya diterapkan. Saran opsional helper lifecycle form tidak diambil agar tidak menambah abstraksi tanpa kebutuhan. Review Spec tidak menemukan gap atau scope creep. Kontrak, konfigurasi/batas operasional, dan privasi diperbarui di OpenAPI/README/halaman privasi.
- Review ulang Standards dan Spec setelah perbaikan tidak menemukan masalah tersisa. Validasi OpenAPI dengan preset `minimal` lulus tanpa error; peringatan metadata seperti `servers`/`operationId` dan kelengkapan security endpoint lama tetap mengikuti pola kontrak yang sudah ada, bukan klaim lolos seluruh aturan style `recommended`. Pemeriksaan sintaks skrip Node dan `git diff --check` lulus.
- Verifikasi akhir `make test` lulus: Go vet, TypeScript, seluruh tes Go dengan race detector dan PostgreSQL nyata, serta 43 eksekusi browser (21 sebelum restart, 21 sesudah restart kelima service, 1 saat database mati). Stack/volume project tes terisolasi dibersihkan oleh harness; tidak ada perubahan konfigurasi atau data deployment lokal. Pengiriman reset Resend live tetap belum diuji.
