# 01: Landing page dan aplikasi satu domain

**What to build:** Pengunjung dapat memahami Atlas Notipay melalui landing page responsif yang berjalan sebagai aplikasi SSR satu domain. Tarif ditampilkan dari konfigurasi persisten melalui Go, sehingga jalur browser, frontend, backend, dan PostgreSQL dapat dibuktikan sejak awal.

**Blocked by:** None (can start immediately).

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 1–6, 127–128; Implementation Decisions 1–2, 13, 15. Angka tarif awal 0,5% dan expiry awal 15 menit mengikuti spesifikasi; editor Admin dikerjakan pada tiket 24.

- [ ] Landing menjelaskan QRIS milik Pengguna, cara kerja, Kredit, provider pertama, keterbatasan pencocokan, expiry logis, dan kontak/arah registrasi. Syarat dan privasi mencerminkan perilaku serta retensi yang telah disepakati tanpa mengarang identitas legal.
- [ ] Tarif awal tersimpan di PostgreSQL 18 dan dibaca melalui HTTP Go oleh frontend TanStack Start SSR. Frontend tidak mengakses database langsung; nilai tarif marketing bukan konstanta terpisah yang dapat menyimpang.
- [ ] Lima service Compose tersedia: Caddy, web, API, worker, dan PostgreSQL. API/worker memakai image Go sama dengan mode berbeda; worker dapat idle tanpa meminta provider sebelum ada pekerjaan.
- [ ] Satu origin membagi request API ke Go dengan prefix tetap dan request lain ke frontend. Endpoint API tidak dikenal menghasilkan error API, bukan HTML fallback. SSR dan browser sama-sama dapat membaca tarif.
- [ ] Volume PostgreSQL dan state TLS Caddy persisten; restart tidak menghilangkan konfigurasi. Service internal menggunakan jaringan internal dan tidak membutuhkan Redis atau broker.
- [ ] Health/readiness membedakan database/API/worker yang bermasalah; proses menerima konfigurasi deployment tanpa menyimpan rahasia nyata di source.
- [ ] Logo, cyan/teal, Inter, Montserrat, tema light/dark/system, responsivitas, dan akses keyboard diterapkan pada permukaan awal. Gunakan shadcn berbasis Base UI dan token Tailwind tanpa arbitrary value kustom.
- [ ] Fondasi migrasi, dependency lock, harness HTTP dengan PostgreSQL nyata, dan smoke browser ditambahkan hanya sejauh diperlukan untuk jalur ini. API error mempunyai bentuk konsisten yang dapat dipakai tiket berikutnya.
- [ ] Pengujian membuktikan tarif persisten dibaca melalui API/SSR, routing proxy/aset, API 404, dan startup ulang. Tidak ada mock database untuk membuktikan persistensi.
- [ ] Domain dan kredensial produksi tetap parameter deployment; aplikasi dapat didemokan lokal tanpa mengklaim domain atau infrastruktur eksternal sudah disiapkan.
