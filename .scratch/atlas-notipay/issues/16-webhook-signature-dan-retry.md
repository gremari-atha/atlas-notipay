# 16: Webhook bertanda tangan dengan retry otomatis

**What to build:** Aplikasi Pengguna menerima event pembayaran bertanda tangan, dengan retry otomatis maksimal satu jam. Pengguna dapat melihat event serta hasil upaya pengiriman pada detail transaksi.

**Blocked by:** 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 93–98, 101; Implementation Decisions 9, 11, 13. Memperluas detail dasar transaksi yang sudah ada; tidak memerlukan daftar/filter tiket 15.

- [x] Event pending/verifying/success/expired mempunyai body immutable, event ID, waktu kejadian, contract version, dan status version monoton. Record berasal dari commit domain yang sama, bukan hasil polling terpisah yang dapat kehilangan event.
- [x] URL tersedia saat event dibuat menghasilkan run otomatis dengan deadline satu jam sejak event. Tanpa URL, event tetap tersimpan tanpa run; menambahkan URL tidak mengirim seluruh event lama otomatis.
- [x] Setiap request menandatangani timestamp Unix detik, titik, dan byte body asli memakai HMAC-SHA256 dengan secret UTF-8. Header event ID/timestamp/signature dan format `v1=` hex lowercase mengikuti spesifikasi.
- [x] Setiap percobaan menggunakan timestamp/signature baru dengan event ID/body sama. Event ID header konsisten dengan body yang ditandatangani.
- [x] Upaya awal segera, berikutnya dengan jeda eksponensial 10, 20, 40, 80 detik dan seterusnya; tidak memulai upaya setelah deadline. Timeout default 10 detik tidak memperpanjang jendela.
- [x] HTTP 2xx mengakhiri run sebagai diterima. Non-2xx, timeout, dan respons hilang dicatat/retry; redirect tidak diikuti diam-diam. Tidak menjanjikan exactly-once pengiriman atau urutan kedatangan.
- [x] Worker delivery persisten di PostgreSQL, terpisah dari transaksi database yang memposting status/biaya. Crash sebelum/sesudah pengiriman dapat mengulang request, tetapi tidak memotong Kredit atau mengganti event.
- [x] Percobaan mengambil URL/secret terkini dan merekam versi konfigurasi tanpa secret. URL kosong tidak mengirim ke URL lama dan tidak memperpanjang deadline.
- [x] Detail transaksi menampilkan event/run/attempt, waktu, tujuan, status HTTP/error tersanitasi, dan hasil. Event tetap dapat dilihat jika URL tidak pernah dipasang.
- [x] Panduan verifikasi menjelaskan body mentah, constant-time compare, toleransi timestamp 5 menit, deduplikasi event ID, dan status version. Secret yang baru dibuat dapat diperoleh Pengguna untuk integrasi.
- [x] Test endpoint penerima terkontrol membuktikan HMAC valid/invalid, duplikasi, event terbalik, deadline/restart, dan event tanpa URL; browser membuktikan riwayat pengiriman. Notifikasi ringkasan kegagalan ditambahkan tiket 26.

## Comments

### Implementasi — 2026-11-14

- Pengguna mengonfirmasi tiga seam: HTTP Go + PostgreSQL nyata + worker produksi/waktu terkontrol; endpoint penerima webhook terkontrol; browser detail transaksi. Baseline clean `4afca6fcb748750b858f5329dc1e8f02838b86fa`. Permintaan full suite akhir memakai `make test GO_TEST_TIMEOUT=60m`, tanpa mengubah timeout bawaan repo.
- `internal/webhook` mengeksekusi run persisten yang sudah dibuat oleh commit domain pembayaran. Claim `FOR UPDATE SKIP LOCKED`, lease/generation, dan attempt sebelum HTTP; tidak menahan koneksi/row lock/transaksi DB selama request. Crash/hasil yang tidak tersimpan menghasilkan attempt `interrupted` dan event yang sama dapat dikirim lagi; delivery tidak menulis status/biaya/Kredit.
- Header `X-Atlas-Event-Id`, `X-Atlas-Timestamp`, `X-Atlas-Signature` mengikuti HMAC-SHA256 UTF-8 secret atas `timestamp.body` mentah. Retry memakai body/ID asli, URL/secret terbaru dan versi konfigurasi. Deadline asli satu jam, backoff 10/20/40/80/... detik, timeout default 10 detik dibatasi sisa jendela; redirect tidak diikuti. Tidak backfill event tanpa URL; URL kosong menunggu dalam deadline yang sama.
- Migrasi 014 menambah versi konfigurasi Merchant, tabel attempt dan index event/run. Read history terotorisasi memakai event/run/attempt dengan tujuan tanpa query/userinfo/fragment, waktu, HTTP status dan outcome tetap; tidak menyimpan response body, raw transport error, signature atau secret. Worker produksi menolak tujuan jaringan privat/link-local/loopback/shared-address dan memeriksa DNS saat dial; hanya harness transport terkontrol dapat menghubungi receiver lokal.
- `POST /api/v1/dashboard/merchants/{id}/webhook-secret` membuat secret baru terenkripsi dan mengembalikannya sekali. UI Merchant menyediakan rotasi serta tampilan sementara tanpa storage/loader/URL; readback rutin tetap tersamar. Detail transaksi menampilkan riwayat termasuk event tanpa run, body asli, loading dan error terpisah; polling history independen dari finalitas pembayaran agar hasil delivery tetap terbarui.
- TDD red dibuktikan untuk endpoint rotasi yang belum ada, package delivery yang belum ada, worker proses yang belum memproses webhook, dan heading riwayat browser yang belum ada. Sepuluh tes webhook terakhir lulus `-race`: signature valid/invalid/tamper/stale, body immutable/retry/restart, konfigurasi/tanpa URL/backoff/deadline, worker produksi/tujuan privat, crash sesudah acceptance/deduplikasi, timeout/respons hilang/redirect/lease, rollback creation outbox, rollback settlement outbox/biaya/bukti, receiver event terbalik, serta timeout 10 detik dipotong ke sisa 200ms. Sebanyak 41 tes regresi Payment/Settlement juga lulus `-race`.
- Browser terarah lulus sebelum/sesudah restart PostgreSQL/API/web/worker fixture dan saat outage: secret hanya sekali, event tanpa URL, request receiver nyata 503 → 204 dengan signature valid, detail attempt/body/versi konfigurasi, error baca, Axe, dan viewport 360/1440. Ini bukan uji pembayaran Shopee live atau infrastruktur pihak ketiga.
- Review Spec awal: 0 temuan actionable. Review Standards memperbaiki Empty/Card composition, nama configurationVersion, serta memisahkan tes atomicity/order dan mengganti manipulasi jadwal SQL dengan request pending tertunda pada receiver sementara worker lain mengantar success. Review ulang: **Standards 0 temuan actionable; Spec 0 temuan actionable**.
- OpenAPI 0.16.0 dan `docs/webhooks.md` mendokumentasikan kontrak, contoh verifikasi raw-body constant-time, toleransi 5 menit, deduplikasi/status version serta batas klaim delivery. Lint OpenAPI valid dengan dua pengecualian lama (`no-empty-servers`, `security-defined`); 33 warning lama tetap. `make check` dan diff whitespace check lulus. Kirim ulang manual tetap tiket 17, notifikasi kegagalan tiket 26, retensi log tiket 27.
- Full suite akhir `make test GO_TEST_TIMEOUT=60m` **lulus**: Go vet, TypeScript, seluruh paket Go dengan race detector (paket HTTP/PostgreSQL 814,182 detik), 42 tes browser sebelum restart + 42 sesudah restart + 1 outage (**85 eksekusi**). Hasil termasuk seluruh perbaikan review dan sepuluh tes webhook; harness membersihkan container/network/volume milik project tes. Log lokal: `/tmp/opencode/atlas-notipay-16-full-test.log`.
