# 13: API key dan akses baca Merchant/Kredit

**What to build:** Pengguna membuat beberapa API key bernama, melihat nilai utuh sekali, dan mencabut akses. Integrator sudah dapat membaca Merchant serta saldo Kredit akun pemilik dengan key tersebut.

**Blocked by:** 04 — Onboarding Merchant pertama dari payload QRIS.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 48–50, 61; Implementation Decisions 3, 9–10, 13.

- [x] Dashboard membuat key bernama dan hanya menampilkan rahasia pada respons pembuatan. Daftar/detail menampilkan identifier/prefix yang disamarkan dan waktu dibuat/dicabut, bukan tombol membaca ulang.
- [x] Backend menyimpan hash/verifier key, bukan secret mentah yang dapat diambil kembali. Pencabutan berlaku pada request berikutnya dan tidak menghapus riwayat identitas key.
- [x] Bearer key mengautentikasi API integrasi versi pertama untuk daftar Merchant dengan kode/readiness serta saldo Kredit termasuk negatif.
- [x] Semua key satu Pengguna memiliki cakupan yang sama untuk Merchant miliknya. Tidak ada permission granular dan key Pengguna tidak dapat mengakses API Admin.
- [x] Verifikasi email, onboarding, kepemilikan, dan state pembekuan diperiksa melalui autentikasi bersama. Key tidak dapat menjadi bypass guard dashboard.
- [x] Kesalahan credential, resource, dan validasi mengikuti error JSON konsisten. Tidak membocorkan rahasia koneksi/provider atau data akun lain.
- [x] Kontrak operasi baca dan cara memakai bearer key didokumentasikan bersama OpenAPI sejauh tiket ini.
- [x] Tes membuktikan dua key satu akun, key akun lain, pencabutan, tidak ada readback secret, serta perbedaan kredensial sesi dan API. Browser membuktikan pembuatan, salin sekali, reload, dan cabut.

## Comments

### Implementasi — 2026-11-14

- Pengguna menyetujui seam HTTP Go + PostgreSQL nyata dan browser sebelum TDD. Baseline: `907a7ff10bb96c43646958c3bf7c84f408683060`; perubahan direview melalui diff staging terhadap baseline ini sebelum commit.
- Dashboard `/api-key` mendukung beberapa key bernama, nilai rahasia pada respons pembuatan/tampilan sementara saja, salin, tutup/reload tanpa readback, dan konfirmasi pencabutan. Rahasia tidak masuk loader SSR/router atau browser storage. Kegagalan respons tidak diretry otomatis: baca daftar dan cabut key yang belum pasti, lalu buat baru.
- Migrasi `012_api_keys.sql` menyimpan identitas/pemilik, nama, prefix tersamar, SHA-256 verifier dari secret acak 256-bit, serta waktu dibuat/dicabut. Pencabutan idempoten mempertahankan waktu pertama dan seluruh identitas; tidak ada secret mentah/ciphertext, penghapusan identitas, cache credential, atau granular scopes.
- `GET /api/v1/merchants` dan `/api/v1/credit-balance` hanya menerima bearer API key, tidak fallback sesi atau query credential. Endpoint Merchant dashboard dipindah ke `/api/v1/dashboard/merchants` beserta seluruh pemanggil, dokumentasi, dan tes; mutasinya tetap sesi-only. Key tidak dapat mengakses sesi dashboard, provider-token management, atau Admin. Semua key akun punya cakupan sama terhadap akun itu saja.
- Sesi dan key memakai proyeksi autentikasi akun bersama: status freeze dan saldo dibaca pada setiap request, lalu guard verifikasi/onboarding bersama. Blokir transaksi dan saldo negatif tidak memblokir baca. Proyeksi integrasi Merchant hanya ID/kode/nama/configuration_ready/unready_reason, bukan konfigurasi privat, QRIS, diagnostics atau secret. Kesiapan konfigurasi bukan jaminan kelayakan pembayaran/QRIS terverifikasi; pemeriksaan nominal/biaya tetap saat pembuatan.
- Daftar Merchant/key dibatasi 100 dengan cursor `(created_at,id)` milik akun; riwayat arsip/pencabutan tidak menyembunyikan kelanjutan. Frontend pengelolaan mengikuti seluruh halaman. Error JSON bersama, Origin mutasi sesi, field validation nama, dan respons no-store terdokumentasi bersama kontrak OpenAPI serta contoh bearer di README.
- TDD membuktikan red endpoint pembuatan belum ada, bearer read belum tersedia, body pencabutan invalid/null belum ditolak, dan tautan/UI key belum tersedia, lalu green tiap slice. `make check`, build frontend, serta enam tes `go test -race ./tests -run '^TestAPIKey' -count=1` lulus. Regresi pagination Merchant akibat perubahan namespace diperbaiki dan tes terarah kembali lulus.
- Browser terarah melalui Caddy lulus sebelum/sesudah restart: buat, salin clipboard nyata, akses integrasi, reload tanpa secret/penyimpanan browser, cabut dan akses berikutnya ditolak, identitas tetap tersimpan; layar 360px dan axe WCAG juga lulus. Harness outage lulus. OpenAPI valid; warning lint berasal dari bagian kontrak sebelumnya.
- Review independen **Standards: 0 temuan** dan **Spec: 0 temuan**.
- Verifikasi akhir `make test` lulus: Go vet, TypeScript, seluruh Go `-race ./... -count=1` (paket integrasi PostgreSQL 610,552 detik), serta 37 tes browser sebelum restart + 37 sesudah restart + 1 outage (**75 eksekusi**). Semua container/network/volume project tes dibersihkan tanpa mengubah data deployment lokal. `git diff --cached --check` lulus.
