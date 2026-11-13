# 01: Landing page dan aplikasi satu domain

**What to build:** Pengunjung dapat memahami Atlas Notipay melalui landing page responsif yang berjalan sebagai aplikasi SSR satu domain. Tarif ditampilkan dari konfigurasi persisten melalui Go, sehingga jalur browser, frontend, backend, dan PostgreSQL dapat dibuktikan sejak awal.

**Blocked by:** None (can start immediately).

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 1–6, 127–128; Implementation Decisions 1–2, 13, 15. Angka tarif awal 0,5% dan expiry awal 15 menit mengikuti spesifikasi; editor Admin dikerjakan pada tiket 24.

- [x] Landing menjelaskan QRIS milik Pengguna, cara kerja, Kredit, provider pertama, keterbatasan pencocokan, expiry logis, dan kontak/arah registrasi. Syarat dan privasi mencerminkan perilaku serta retensi yang telah disepakati tanpa mengarang identitas legal.
- [x] Tarif awal tersimpan di PostgreSQL 18 dan dibaca melalui HTTP Go oleh frontend TanStack Start SSR. Frontend tidak mengakses database langsung; nilai tarif marketing bukan konstanta terpisah yang dapat menyimpang.
- [x] Lima service Compose tersedia: Caddy, web, API, worker, dan PostgreSQL. API/worker memakai image Go sama dengan mode berbeda; worker dapat idle tanpa meminta provider sebelum ada pekerjaan.
- [x] Satu origin membagi request API ke Go dengan prefix tetap dan request lain ke frontend. Endpoint API tidak dikenal menghasilkan error API, bukan HTML fallback. SSR dan browser sama-sama dapat membaca tarif.
- [x] Volume PostgreSQL dan state TLS Caddy persisten; restart tidak menghilangkan konfigurasi. Service internal menggunakan jaringan internal dan tidak membutuhkan Redis atau broker.
- [x] Health/readiness membedakan database/API/worker yang bermasalah; proses menerima konfigurasi deployment tanpa menyimpan rahasia nyata di source.
- [x] Logo, cyan/teal, Inter, Montserrat, tema light/dark/system, responsivitas, dan akses keyboard diterapkan pada permukaan awal. Gunakan shadcn berbasis Base UI dan token Tailwind tanpa arbitrary value kustom.
- [x] Fondasi migrasi, dependency lock, harness HTTP dengan PostgreSQL nyata, dan smoke browser ditambahkan hanya sejauh diperlukan untuk jalur ini. API error mempunyai bentuk konsisten yang dapat dipakai tiket berikutnya.
- [x] Pengujian membuktikan tarif persisten dibaca melalui API/SSR, routing proxy/aset, API 404, dan startup ulang. Tidak ada mock database untuk membuktikan persistensi.
- [x] Domain dan kredensial produksi tetap parameter deployment; aplikasi dapat didemokan lokal tanpa mengklaim domain atau infrastruktur eksternal sudah disiapkan.

## Comments

### Implementasi — 2026-11-13

- Jalur produksi, demo lokal, dan konfigurasi dijelaskan di [README](../../../README.md); kontrak awal di [OpenAPI](../../../docs/openapi.yaml).
- Seam HTTP Go/PostgreSQL nyata dan browser melalui Caddy disetujui sebelum pengujian. Baseline review: `9a9c8bf`.
- `make test` lulus: Go vet, TypeScript, 3 tes HTTP (harness dan binary memakai race detector), serta 19 eksekusi browser (9 awal, 9 sesudah perubahan tarif/restart kelima service, 1 saat database mati).
- Browser membuktikan SSR tanpa JS, aset/font dan hydration, API 404 JSON, refresh tarif melalui Go, tema/keyboard, viewport 360/768/1440, dan axe WCAG A/AA pada empat halaman dalam light/dark. Screenshot light/dark juga diperiksa.
- Konfigurasi tarif berubah dari fixture `0.500000` menjadi `0.875000` dan tetap terbaca melalui API/SSR/browser sesudah restart. Error database tidak menampilkan tarif fallback. Tidak ada mock database atau endpoint mutasi khusus tes.
- PostgreSQL dan state Caddy memakai volume bernama. Uji lokal tidak menerbitkan sertifikat publik atau memverifikasi TLS/domain produksi.
- Registrasi, pembayaran, adapter live ShopeePay, editor Admin, serta cleanup retensi tetap berada pada tiket berikutnya. Kontak operator opsional dan identitas legal tidak dikarang.
- Review dua sumbu terhadap baseline menemukan 3 judgement call Standards (routing berulang, resolver tema duplikat, styling daftar global) serta 1 bug Spec (tema tersimpan sempat ditimpa tema sistem saat hydration). Semuanya diperbaiki; regresi hydration dibuktikan gagal sebelum perbaikan dan lulus sesudahnya. Full suite diulang setelah perbaikan.
