# Atlas Notipay

Fondasi tiket [01](.scratch/atlas-notipay/issues/01-landing-dan-deployment.md) dan identitas email tiket [03](.scratch/atlas-notipay/issues/03-identitas-email-dan-bonus.md).

Landing, registrasi/login email, verifikasi, dan onboarding terkunci berjalan dengan TanStack Start SSR dan HTTP Go. Tarif **bukan konstanta frontend**: PostgreSQL 18 → HTTP Go → SSR/browser. Bonus verifikasi 1.000 Kredit diposting tepat sekali. Form Merchant (tiket 04), Google/reset password, dan pembayaran belum tersedia; tidak ada bypass onboarding.

## Demo lokal

Prasyarat: Docker Engine + Compose. Buat konfigurasi lokal (jangan commit `.env`):

```sh
cp .env.example .env
openssl rand -hex 32
```

Isi `POSTGRES_PASSWORD` dengan hasil generator. Gunakan karakter URL-safe (hasil hex di atas aman), karena password dipakai pada `DATABASE_URL`. `SUPPORT_EMAIL` opsional; kosong berarti halaman menyatakan kontak belum dikonfigurasi, bukan memakai alamat fiktif.

```sh
docker compose up --build --detach --wait
```

Buka **http://localhost:8080**. Hanya Caddy yang mempublikasikan port. Lima service:

| Service | Peran | Pemeriksaan |
| --- | --- | --- |
| `caddy` | Satu origin, routing dan TLS | Health Compose melalui admin lokal Caddy |
| `web` | TanStack Start SSR, halaman/aset | `/health` (liveness web) |
| `api` | HTTP Go dan migrasi saat startup | `/api/health/live`, `/api/health/ready` |
| `worker` | Image Go yang sama, mode `worker`, idle tanpa provider | Internal `:8080/health/live`, `:8080/health/ready` |
| `postgres` | PostgreSQL 18.6 | `pg_isready` |

`/api` dan seluruh turunannya menuju Go **tanpa menghapus prefix**. Endpoint API tidak dikenal menghasilkan JSON 404, bukan halaman frontend. Browser memakai URL relatif; SSR meneruskan cookie pemanggil ke `API_INTERNAL_URL=http://api:8080`. Web tidak diberi kredensial database. Halaman akun dan API tidak di-cache.

## Akun email dan pengiriman verifikasi

Set `APP_ORIGIN` persis sesuai origin browser, termasuk skema dan port (`http://localhost:8080` pada demo). Pada produksi gunakan `https://domain-anda`: cookie otomatis `Secure`. Cookie selalu host-only, `HttpOnly`, `Path=/`, `SameSite=Lax`, maksimal 7 hari tanpa sliding expiry. Semua POST akun memerlukan header `Origin` yang cocok; header proxy/Host tidak menentukan origin tepercaya.

Isi `RESEND_API_KEY` dan `RESEND_FROM` dengan pengirim/domain yang sudah diverifikasi di Resend. API memiliki akses keluar untuk HTTPS Resend; database tetap di network internal. `RESEND_API_URL` biasanya kosong, memakai `https://api.resend.com/emails`; override hanya untuk transport yang dikendalikan operator/harness. Jangan menyalin fixture key ke deployment.

- `/mulai` → registrasi → `/verifikasi-email`. Password minimal 12 karakter, maksimal 1.024 byte, di-hash Argon2id (64 MiB, 3 pass, 4 lane, salt acak 16 byte; maksimal dua hashing bersamaan per proses). Email di-trim dan di-lowercase, **tanpa menghapus titik atau plus-tag**. Database membatasi satu metode login per email.
- Email berisi tautan `/verifikasi?token=…` berlaku 24 jam. Membuka GET tidak mengubah akun; tombol konfirmasi melakukan POST untuk menghindari konsumsi oleh scanner email. Hash SHA-256 token verifikasi/sesi saja yang disimpan. Jangan mencatat URL tautan lengkap di log/analytics; halaman verifikasi memakai `no-referrer`.
- Verifikasi, posting `registration_bonus` dengan sumber unik, dan saldo 1.000 berjalan dalam satu transaksi PostgreSQL. Retry token terpakai mengakui hasil lama, bukan memberi bonus lagi atau membuat sesi baru. Membuka tautan di browser berbeda memerlukan login sebelum onboarding.
- Kirim ulang memerlukan sesi akun terkait dan dibatasi satu penerbitan per menit secara persisten. Tautan lama mempertahankan expiry aslinya; dua tautan valid tidak menggandakan bonus. Invalid/expired link menyediakan jalur masuk dan kirim ulang.
- **Tanpa konfigurasi email, pengiriman tidak dipalsukan berhasil.** Registrasi tetap menyimpan akun dan sesi, lalu melaporkan `email_send_failed` (503). Setelah konfigurasi diperbaiki, masuk dan kirim ulang. Error/timeout setelah commit dapat dipulihkan lewat login atau retry verifikasi. Pengiriman sinkron; tidak ada outbox yang menyimpan kredensial token mentah.
- Sesudah verifikasi, `/onboarding` menampilkan saldo dan pengantar terkunci sampai tiket 04. Penanda onboarding persisten hanya akan ditetapkan atomik bersama Merchant pertama. Go menolak dashboard/pembuatan pembayaran langsung bila verifikasi/onboarding belum selesai. Endpoint pembuatan yang dicadangkan tidak membuat pembayaran bahkan untuk akun eligible (501).
- Logout mencabut sesi yang disajikan saja; sesi browser lain tidak ikut dicabut. Pembekuan akses diperiksa pada **setiap** autentikasi sesi dan terpisah dari blokir transaksi. Aksi Admin dan pencabutan seluruh sesi saat freeze tetap tiket 23; belum ada endpoint mutasi pembatasan publik.

Lihat [OpenAPI](docs/openapi.yaml) untuk kontrak akun dan saldo/100 posting ledger terbaru. Pengujian memakai HTTP fixture kontrak Resend; ini **bukan bukti pengiriman live**. Belum ada pengiriman live yang dijalankan oleh agen. Deployment tetap memerlukan verifikasi domain/pengirim, uji inbox nyata, TLS, kebijakan anti-abuse/rate limit operasional, dan kredensial operator.

```sh
docker compose ps
curl http://localhost:8080/api/v1/public/settings
docker compose exec worker /notipay healthcheck
docker compose restart api worker web
docker compose down
```

`down` mempertahankan volume `postgres_data`, `caddy_data`, dan `caddy_config`. Jangan memakai `down --volumes` pada deployment yang datanya perlu disimpan. Untuk backup gunakan prosedur PostgreSQL yang sesuai; restart bukan backup.

## Konfigurasi, migrasi, dan proses Go

- Go 1.26.5; dependensi dikunci di `go.mod`/`go.sum`.
- Frontend Node 24.19.0; `web/package-lock.json` untuk `npm ci`.
- Source shadcn `base-nova`/Base UI di `web/src/components/ui`, diambil melalui CLI `shadcn@4.23.0`; tanpa Radix. Warna semantik mengikuti referensi Atlas, Inter/Montserrat dan logo disajikan lokal.
- Migrasi SQL embedded di `internal/operations/migrations/`, dengan pencatatan versi dan advisory lock dalam transaksi. API menjalankan migrasi; worker hanya membaca. CLI `migrate` juga tersedia:

```sh
docker compose run --rm api migrate
```

Migrasi pertama menyimpan tarif `0.500000` persen dan expiry `900` detik **sekali saja**. Startup berikutnya tidak menimpa konfigurasi. Tarif disimpan `numeric(9,6)` dan dikirim sebagai string tepat; expiry integer detik. Editor Admin ada di tiket 24. Tidak ada endpoint mutasi publik untuk konfigurasi.

Proses `api`, `worker`, dan `migrate` menerima `DATABASE_URL`; `HTTP_ADDR` default `:8080`. `SUPPORT_EMAIL` harus alamat email biasa. Mode `healthcheck` menerima `HEALTHCHECK_URL`. SIGTERM/SIGINT menghentikan HTTP secara graceful sebelum menutup pool. API memakai maksimal 10 koneksi, worker 4. Liveness tidak tergantung database; readiness memerlukan konfigurasi persisten yang dapat dibaca dan mengembalikan 503 bila gagal. Readiness worker tidak diwakili oleh readiness API: lihat status masing-masing service.

Worker belum memiliki pekerjaan pada tahap ini. Tidak ada polling, client provider, broker, Redis, atau kebutuhan frontend tetap aktif untuk menjalankan proses worker.

## Pengembangan dan pengujian

Prasyarat tambahan: Go, Node/npm, serta library OS yang dibutuhkan Chromium Playwright.

```sh
cd web
npm ci
npx playwright install chromium
cd ..
make test
```

Jika OS belum menyediakan dependency Chromium, gunakan panduan resmi Playwright (`npx playwright install --with-deps chromium` pada OS yang didukung).

- `make check`: Go vet dan TypeScript.
- `make test-http`: seluruh tes Go dengan race detector. PostgreSQL 18 nyata, HTTP handler/binary produksi, clock dan HTTP Resend terkontrol: registrasi, normalisasi, metode login tunggal, verifikasi bersamaan melalui dua token, rollback bonus, respons hilang setelah commit, expiry/resend, sesi/logout, isolasi akun, pembatasan, serta persistensi dan outage. SQL hanya menyiapkan fixture, bukan jalur assertion persistensi.
- `make test-browser`: stack Compose terisolasi, Chromium melalui Caddy, email fixture HTTP di proses harness terpisah (bukan service produksi), registrasi → verifikasi → onboarding, browser kedua, invalid/expired link dan kirim ulang, error form, logout, serta pengujian landing/aksesibilitas sebelumnya. Dilakukan ulang setelah restart kelima service dengan volume sama. Tahap terakhir mematikan database untuk membuktikan UI tidak mengarang tarif fallback. Volume tes dihapus hanya untuk project tes tersebut.
- Artefak browser dan trace kegagalan ada di `web/test-results/`. Pemeriksaan axe bukan jaminan bahwa seluruh persyaratan aksesibilitas telah diuji otomatis.

Untuk menjalankan satu file HTTP:

```sh
go test ./tests -run TestPublicSettingsPersistAcrossRestart -count=1
```

Untuk menjalankan browser pada demo yang sudah hidup:

```sh
cd web
TEST_ORIGIN=http://localhost:8080 npm run test:browser -- tests/landing.spec.ts
```

Pengembangan frontend dapat memakai `API_INTERNAL_URL=http://localhost:8080 npm run dev` dari `web` untuk SSR. Untuk interaksi API browser tetap gunakan satu origin melalui Caddy; dev server sendiri bukan pengganti routing deployment.

## Deployment produksi (belum diprovisikan)

Set `SITE_ADDRESS` ke domain nyata, `HTTP_BIND`/`HTTPS_BIND` ke interface publik yang dipilih, serta `HTTP_PORT=80` dan `HTTPS_PORT=443`. DNS harus menunjuk server dan port tersebut dapat dicapai agar Caddy menerbitkan TLS. Volume TLS wajib dipertahankan. Service lain hanya berada pada jaringan internal Compose. Akses internet provider/email untuk fitur berikutnya perlu dikonfigurasi tersendiri; worker fondasi ini tidak memerlukannya.

Lengkapi domain, `APP_ORIGIN`, kontak, identitas legal, kredensial produksi, backup, firewall, dan kebijakan operasional sebelum peluncuran. Kredensial Resend diperlukan untuk email akun nyata, bukan demo landing. Kredensial Google/provider, token Admin, dan kunci enkripsi tetap fitur berikutnya dan tidak disertakan. Tidak ada klaim bahwa domain, infrastruktur eksternal, atau verifikasi live Shopee telah disiapkan.

## Kontrak dan acuan

- [Kontrak executable ShopeePay tiket 02](docs/shopeepay-contract.md): `make test-provider` menjalankan fixture offline termasuk capture berurutan 10+10+4+terminal dengan cursor identik. Kontrak offline selesai; HTTP langsung dilanjutkan dengan asumsi/risiko eksplisit di [ADR 0001](docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md), bukan menunggu bukti menyeluruh. Identitas permanen belum terbukti; adapter live dan pembayaran QRIS Atlas tetap tiket 10. Parser percobaan tidak dipakai API/worker.
- [OpenAPI](docs/openapi.yaml): konfigurasi publik, akun email/sesi, saldo/ledger, guard, dan error stabil dengan `request_id`/header `X-Request-ID`.
- [Spesifikasi kanonis](.scratch/atlas-notipay/spec.md), [glosarium](GLOSSARY.md).
- Privasi mencantumkan retensi yang disepakati; penerapan cleanup data produk berada pada tiket 27, bukan pekerjaan idle worker di tiket ini.
