# Deploy server menggunakan image GHCR

Alurnya mengikuti pola `atlas-dashboard`: **push GitHub → GitHub Actions build
image → publish GHCR → server pull image → Docker Compose menjalankan aplikasi**.
Server tidak memerlukan Go, Node.js, source aplikasi, atau proses build.

Panduan ini memakai satu server dengan Caddy sebagai pengelola HTTPS. Untuk
pengembangan di komputer sendiri, gunakan [panduan lokal](menjalankan-lokal.md).

## 1. File dan image yang digunakan

| File | Peran |
| --- | --- |
| [`.github/workflows/build-push.yml`](../.github/workflows/build-push.yml) | Validasi kontrak deployment, build dan publish dua image ke GHCR. |
| [`compose.production.yaml`](../compose.production.yaml) | Stack server **standalone**, tanpa `build:`. Jangan digabung dengan Compose lokal. |
| [`.env.production.example`](../.env.production.example) | Template konfigurasi server; salin menjadi `.env.production` yang tidak di-commit. |
| [`Caddyfile`](../Caddyfile) | Routing satu origin: `/api` ke Go, halaman/aset ke web. |

Image yang diterbitkan:

```text
ghcr.io/gremari-atha/atlas-notipay-api:TAG
ghcr.io/gremari-atha/atlas-notipay-web:TAG
```

API dan worker memakai **image `-api` yang sama** dengan command berbeda (`api`
dan `worker`). Web memakai image `-web`. PostgreSQL dan Caddy memakai image
upstream yang versinya dikunci di Compose. Image aplikasi mendukung
**Linux amd64 dan arm64**; build multi-arsitektur dapat memerlukan waktu lebih lama.

### Trigger dan tag

- Push ke `main`: publish `sha-<commit SHA lengkap 40 karakter>` dan `latest`.
- Push tag SemVer, misalnya `v1.0.0`: publish `1.0.0` dan tag SHA; bukan
  memperbarui `latest`.
- **Run workflow** manual: build ref yang dipilih, publish tag SHA; `latest`
  hanya diperbarui jika ref tersebut `main`.

Untuk server, **gunakan tag SHA dari satu workflow yang seluruh job-nya sukses**
agar API, worker, dan web mengambil versi yang sama. Contoh bentuk konfigurasi:

```dotenv
IMAGE_TAG=sha-<GANTI_DENGAN_COMMIT_SHA_40_KARAKTER>
```

Jangan menyalin placeholder tersebut tanpa menggantinya. Ambil SHA lengkap dari
commit workflow atau `git rev-parse HEAD` pada checkout commit terkait.
Tag `latest` tersedia untuk kemudahan, bukan pilihan yang disarankan untuk
deployment terkontrol. Tag GHCR bisa ditimpa jika workflow dijalankan ulang;
tag SHA bukan jaminan kriptografis image immutable. Catat digest hasil publish
jika membutuhkan audit artefak yang lebih ketat.

Publikasi dua image tidak atomik: salah satu job bisa sukses ketika yang lain
gagal. **Jangan deploy hanya karena salah satu package/tag sudah terlihat.**

## 2. Penyiapan GitHub (sekali di awal)

Repository tujuan: **https://github.com/gremari-atha/atlas-notipay**.

Remote dari komputer pengembangan, jika belum ada:

```sh
git remote add origin https://github.com/gremari-atha/atlas-notipay.git
```

Jika `origin` sudah ada, periksa `git remote -v` terlebih dahulu; jangan menimpa
remote atau melakukan force-push tanpa memeriksa riwayat repository.

### Aktifkan workflow dan izin package

1. Buka repository → **Settings → Actions → General**. Pastikan GitHub Actions
   diizinkan, termasuk action `actions/checkout` dan action Docker yang dipakai
   workflow. Pembatasan organisasi dapat memerlukan bantuan pemilik organisasi.
2. Workflow meminta izin `contents: read` dan `packages: write` untuk job publish.
   Token **`GITHUB_TOKEN` sudah disediakan otomatis oleh GitHub Actions**;
   tidak perlu membuat secret bernama itu atau PAT khusus CI.
3. Push `main`, lalu buka tab **Actions → Build and Push Docker Images**.
   Tunggu job validasi dan **kedua** job build/push berhasil.
4. Periksa package `atlas-notipay-api` dan `atlas-notipay-web` di
   [halaman Packages pemilik](https://github.com/gremari-atha?tab=packages).
   Label source image menghubungkannya dengan repository.

Tidak ada secret database, `ADMIN_TOKEN`, key Resend/Google, atau kunci enkripsi
yang perlu diberikan kepada workflow. Seluruh konfigurasi aplikasi masuk saat
runtime di server, bukan build argument atau isi image.

Jika publish mendapat `permission_denied: write_package`, periksa izin Actions
dan, jika package sudah pernah dibuat dari tempat lain, **Package settings →
Manage Actions access** untuk repository ini. Nama menu dapat berbeda mengikuti
kebijakan akun/organisasi; jangan memperluas akses melebihi kebutuhan.

### Pilih akses pull server: private atau public

**Private (default awal package baru):** server login GHCR menggunakan akun yang
punya akses package dan personal access token **classic** dengan `read:packages`.
Jika organisasi memakai SSO, otorisasi token untuk organisasi tersebut juga.
Token pull ini terpisah dari `GITHUB_TOKEN` CI dan tidak perlu izin write.

**Public (opsional):** pemilik mengubah visibility **kedua package** melalui
Package settings → Change visibility → Public. Image public dapat di-pull tanpa
login. **Ini mempublikasikan artefak aplikasi**, jadi lakukan hanya jika memang
diinginkan; visibility repository tidak otomatis membuat package public.

Jangan mengirim token melalui chat atau memasukkannya ke `.env.production`.

## 3. Persiapan server

Siapkan:

- Server Linux amd64/arm64 dengan Docker Engine dan plugin Docker Compose yang
  mendukung `up --wait`. Untuk instalasi, ikuti
  [dokumentasi Docker Engine](https://docs.docker.com/engine/install/).
- Domain asli, misalnya `pay.domain-anda.id`, dengan record A/AAAA yang mengarah
  ke server. Jangan memasang AAAA jika jalur IPv6 server belum berfungsi.
- Akses masuk TCP **80 dan 443**, serta SSH sesuai kebutuhan. Pastikan keduanya
  belum digunakan reverse proxy lain. Periksa aturan firewall/provider dan
  publikasi port Docker, bukan hanya firewall host.
- Akses keluar HTTPS/DNS untuk GHCR, registry upstream, penerbit sertifikat,
  Resend/Google (jika digunakan), ShopeePay, dan receiver webhook.
- Jam server tersinkronisasi untuk TOTP, autentikasi, dan verifikasi webhook.
- Penyimpanan persisten serta backup off-server untuk database dan key enkripsi.

Panduan ini mengasumsikan Caddy mengakhiri TLS langsung pada server. Jika server
sudah memakai Traefik/Nginx atau layanan proxy lain, jangan jalankan dua proxy
pada port yang sama; rencanakan routing/TLS dan jaringan terlebih dahulu.

### Salin file deployment

Pada komputer pengembangan, pilih **commit yang workflow-nya sudah sukses**:

```sh
git rev-parse HEAD
```

Pada server, sebagai pengguna deployment:

```sh
mkdir -p ~/atlas-notipay
chmod 700 ~/atlas-notipay
```

Dari root repository pada komputer pengembangan, salin tiga file ke server
(ganti `deploy@SERVER` dengan tujuan SSH Anda):

```sh
scp compose.production.yaml Caddyfile .env.production.example deploy@SERVER:~/atlas-notipay/
```

Setelah itu jalankan perintah server berikut dari `~/atlas-notipay`:

```sh
cd ~/atlas-notipay
```

Tidak wajib clone repository di server. Pada pembaruan berikutnya, ambil file
deployment dari commit yang sama dengan versi image; jangan selalu mengambil
file `main` terbaru untuk menjalankan image lama.

## 4. Konfigurasi server

**Hanya pada setup baru**, salin template:

```sh
cp .env.production.example .env.production
chmod 600 .env.production
```

Jangan menimpa file environment deployment yang sudah ada. Buat secret
**masing-masing dengan pemanggilan generator tersendiri**:

```sh
openssl rand -hex 32
```

Jalankan terpisah untuk password database, kunci enkripsi, dan token Admin jika
dipakai. Isi `.env.production` menggunakan editor tepercaya:

| Variabel | Nilai |
| --- | --- |
| `IMAGE_PREFIX` | `ghcr.io/gremari-atha/atlas-notipay`. |
| `IMAGE_TAG` | `sha-` diikuti SHA lengkap workflow yang sukses, atau tag rilis seperti `1.0.0`. |
| `COMPOSE_PROJECT_NAME` | Default `atlas-notipay`; pertahankan untuk seluruh umur deployment agar volume tetap sama. |
| `POSTGRES_PASSWORD` | Secret URL-safe tersendiri; hasil hex generator aman. |
| `SECRETS_ENCRYPTION_KEY` | Secret persisten tersendiri, tepat 64 karakter hex. |
| `SITE_ADDRESS` | Hostname sebenarnya tanpa skema/path, misalnya `pay.domain-anda.id`. |
| `APP_ORIGIN` | Origin HTTPS persis, misalnya `https://pay.domain-anda.id`, tanpa trailing slash/path. |
| `HTTP_BIND`, `HTTPS_BIND` | `0.0.0.0` untuk akses publik. |
| `HTTP_PORT`, `HTTPS_PORT` | `80` dan `443`. |
| `RESEND_API_KEY`, `RESEND_FROM` | Kredensial dan pengirim/domain terverifikasi untuk registrasi serta reset password. |
| `RESEND_API_URL` | Biarkan kosong untuk layanan Resend normal. |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Opsional; kosongkan keduanya jika Google tidak digunakan. |
| `ADMIN_TOKEN` | Opsional untuk startup, diperlukan untuk login Admin; buat secret tersendiri dan enroll TOTP. |
| `SUPPORT_EMAIL` | Kontak dukungan asli; boleh kosong. |

Google OAuth menggunakan client **Web application** dengan redirect URI persis:

```text
https://pay.domain-anda.id/api/v1/auth/google/callback
```

Gunakan domain sebenarnya. Jika Google dikonfigurasi, startup API memerlukan
akses discovery Google. Tanpa Resend, pengiriman email gagal secara eksplisit;
aplikasi tidak menyediakan email palsu atau bypass verifikasi.

**Jangan mengganti `SECRETS_ENCRYPTION_KEY` untuk database yang sudah berisi
data terenkripsi.** Backup database saja tanpa key tidak cukup untuk pemulihan.
Mengganti `POSTGRES_PASSWORD` pada environment tidak mengubah password role
PostgreSQL di volume yang telah diinisialisasi.

`.env.production` bukan shell script; tidak perlu di-`source`. Hindari
`docker compose config` tanpa `--quiet` saat merekam layar/log karena hasilnya
dapat menampilkan secret yang telah di-resolve.

## 5. Login GHCR dan deploy pertama

Lewati login jika **kedua image** public. Untuk package private, gunakan Bash
interaktif di server (input token disembunyikan):

```bash
read -r -p 'GitHub username untuk pull: ' GHCR_USERNAME
read -r -s -p 'PAT classic (read:packages): ' GHCR_TOKEN
printf '\n'
printf '%s' "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USERNAME" --password-stdin
unset GHCR_TOKEN
```

Gunakan pengguna OS yang sama untuk `docker login` dan `docker compose pull`.
Docker menyimpan kredensial melalui credential helper atau config milik
pengguna itu; lindungi akses akun server. Jangan menaruh PAT di argumen command,
source repository, atau history shell. Jika memakai `sudo docker`, konteks
kredensialnya berbeda; konsistenkan cara mengakses Docker.

Validasi konfigurasi, pull semua image, lalu jalankan **tanpa build**:

```sh
docker compose --env-file .env.production -f compose.production.yaml config --quiet
docker compose --env-file .env.production -f compose.production.yaml pull
docker compose --env-file .env.production -f compose.production.yaml up --detach --no-build --wait
docker compose --env-file .env.production -f compose.production.yaml ps
```

Selalu gunakan kedua opsi file tersebut untuk perintah operasional berikutnya.
Compose ini tidak bergantung pada `compose.yaml` lokal. Jangan mengganti nama
project atau direktori volume ketika hanya bermaksud melakukan update image.

API menerapkan migrasi saat startup. Worker menunggu API sehat; web dan Caddy
juga mengikuti dependency healthcheck. PostgreSQL hanya ada di jaringan
internal; hanya Caddy yang membuka port publik. Tidak perlu membuka 5432, 3000,
atau port API ke internet.

Dengan DNS dan port yang benar, Caddy memperoleh sertifikat HTTPS otomatis.
Volume `caddy_data` mempertahankan sertifikat antar-restart. Healthcheck Compose
yang sukses **belum membuktikan DNS/TLS publik berfungsi**.

## 6. Verifikasi dan penyiapan aplikasi

Ganti domain pada pemeriksaan berikut:

```sh
curl --fail https://pay.domain-anda.id/health
curl --fail https://pay.domain-anda.id/api/health/live
curl --fail https://pay.domain-anda.id/api/health/ready
docker compose --env-file .env.production -f compose.production.yaml exec -T worker /notipay healthcheck
```

Jangan memakai `curl -k` untuk menyembunyikan sertifikat bermasalah.
Periksa log jika diperlukan:

```sh
docker compose --env-file .env.production -f compose.production.yaml logs --tail=100 api worker web caddy
```

Samarkan informasi sensitif sebelum membagikannya. Setelah layanan sehat:

1. Daftar, terima email verifikasi nyata, dan selesaikan verifikasi; atau masuk
   dengan Google yang telah dikonfigurasi. Uji juga pemulihan password jika
   metode email/password digunakan.
2. Selesaikan onboarding Merchant dengan QRIS statis serta token provider milik
   Anda. Status sehat proses bukan bukti konfigurasi ShopeePay valid.
3. Jika memakai Admin, pastikan `ADMIN_TOKEN` sudah terisi lalu enroll TOTP:

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml exec -T api /notipay admin-totp-init
   ```

   URI `otpauth://…` yang ditampilkan adalah rahasia perangkat. Impor langsung
   ke authenticator tepercaya, jangan simpan di log atau situs QR publik.
   Buka `/admin/masuk`. `init` hanya untuk database yang belum diinisialisasi;
   pemulihan perangkat menggunakan prosedur reset di README.
4. Bila layanan menyediakan pembelian Kredit, konfigurasi Merchant Atlas lewat
   Admin; ini berbeda dari Merchant Pengguna.
5. Buat API key untuk integrasi backend. Untuk webhook, pasang URL HTTPS publik
   dan secret Merchant **sebelum** membuat transaksi uji; verifikasi HMAC raw
   body, timestamp, event ID, serta hubungan pesanan dan nominal pada receiver.
6. Ikuti [uji ShopeePay](shopeepay-testing.md) untuk pembayaran nyata dan
   [panduan webhook](webhooks.md) untuk retry/replay. Tidak ada sandbox pembayaran
   atau endpoint paksa sukses pada image produksi.

Workflow ini memvalidasi struktur deployment dan membangun image (build web
termasuk typecheck), **bukan** menjalankan seluruh suite integrasi/browser atau
sertifikasi kesiapan produksi. Jalankan suite repo di lingkungan pengujian dan
uji layanan nyata, backup/restore, monitoring, serta perlindungan akses/rate
limit sebelum membuka layanan untuk publik.

## 7. Update versi

Ini deployment satu server, **bukan zero-downtime**. Jadwalkan maintenance dan
pertimbangkan transaksi aktif karena penghentian worker tidak memperpanjang
tenggat pembayaran atau retry webhook.

1. Push perubahan ke `main`, tunggu **seluruh workflow sukses**, dan catat SHA
   serta versi sebelumnya. Rilis SemVer opsional dari commit yang telah diuji:

   ```sh
   git tag v1.0.0
   git push origin v1.0.0
   ```

2. Backup database dan environment/key secara aman. Simpan juga file deployment
   versi sebelumnya. Gunakan prosedur backup pada bagian berikut.
3. Salin file deployment baru dari commit tersebut bila ada perubahan; **jangan
   menimpa `.env.production` dengan template**. Ubah hanya `IMAGE_TAG` dan
   konfigurasi lain yang memang dibutuhkan rilis.
4. Validasi dan pull **sebelum** menghentikan layanan yang lama:

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml config --quiet
   docker compose --env-file .env.production -f compose.production.yaml pull
   ```

5. Untuk menghindari worker lama menulis ketika API baru memigrasikan schema,
   hentikan proses aplikasi sebelum menerapkan versi baru. PostgreSQL dan volume
   tetap berjalan. Selama jeda, Caddy mungkin mengembalikan error upstream:

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml stop worker web api
   docker compose --env-file .env.production -f compose.production.yaml up --detach --no-build --wait
   ```

6. Periksa status, health endpoint publik, login, konfigurasi, dan pekerjaan
   worker. Jangan menganggap `pull` sukses berarti aplikasi baru sehat.

Mengubah `.env.production` membutuhkan `up` untuk recreate container;
`restart` saja tidak memuat environment baru. Jangan menjalankan `down -v`,
menghapus volume, atau mengganti kunci enkripsi untuk memperbaiki update gagal.

### Rollback

Tag versi lama memungkinkan mengambil image lama, tetapi **rollback image tidak
mengembalikan schema/data**. Migrasi diterapkan otomatis dan tidak menyediakan
rollback otomatis. Pastikan schema kompatibel sebelum memakai versi lama.

Jika kompatibel, kembalikan `IMAGE_TAG` dan file deployment pasangan versi lama,
pull, stop aplikasi, lalu `up` seperti prosedur update. Jika tidak kompatibel,
lakukan pemulihan terencana dari backup yang telah diuji, beserta key asli.
Restore database membuang perubahan setelah waktu backup; pembayaran/provider
dan efek webhook yang telah terjadi tidak ikut mundur. Rekonsiliasi lebih dulu
agar tidak menggandakan efek bisnis. Jangan melakukan restore otomatis ke
deployment aktif.

## 8. Backup dan penghentian

Contoh backup logis database (bukan pengganti strategi backup/restore teruji):

```sh
umask 077
mkdir -p backups
docker compose --env-file .env.production -f compose.production.yaml exec -T postgres pg_dump -U notipay -d notipay -Fc > "backups/notipay-$(date -u +%Y%m%dT%H%M%SZ).dump"
```

Periksa exit status dan validitas dump; file yang berhasil dibuat belum tentu
backup lengkap. Simpan salinan terenkripsi **off-server**, bersama versi image,
file deployment, dan backup `.env.production`/key yang terlindungi. Dump memuat
data pribadi, autentikasi, dan secret terenkripsi; jangan commit atau unggah
ke tempat publik. Backup volume sertifikat Caddy juga jika diperlukan. Uji
restore di lingkungan terisolasi, bukan langsung pada database aktif.

Untuk berhenti tanpa menghapus data:

```sh
docker compose --env-file .env.production -f compose.production.yaml down
```

Volume PostgreSQL dan Caddy dipertahankan. **Jangan tambahkan `--volumes`/`-v`.**
Jangan menjalankan prune volume pada server tanpa inventarisasi dan backup.

## 9. Troubleshooting

| Masalah | Pemeriksaan |
| --- | --- |
| `denied`/`unauthorized` saat pull | Login GHCR dengan akun yang punya akses package, PAT classic `read:packages`, serta SSO bila diperlukan; atau pastikan kedua package memang public. |
| `manifest unknown` | Tag belum dipublish atau salah; cek workflow sukses untuk kedua image, nama package, dan SHA lengkap. |
| `no matching manifest` | Server harus Linux amd64/arm64 dan workflow multi-arsitektur telah berhasil untuk versi tersebut. |
| HTTPS/sertifikat gagal | DNS A/AAAA, akses TCP 80/443, port bentrok, waktu server, dan log Caddy. |
| POST login/akun ditolak | `APP_ORIGIN` harus persis origin HTTPS yang dibuka browser; jangan memakai IP atau hostname lain. |
| API gagal startup | Cek konektivitas database, format/key enkripsi, migrasi, dan discovery Google jika dikonfigurasi. |
| Database tiba-tiba tampak kosong | Periksa `COMPOSE_PROJECT_NAME` dan volume yang dipasang; jangan menginisialisasi ulang atau menghapus volume lama. |
| Email/pembayaran/webhook belum berfungsi meski healthy | Healthcheck bukan uji layanan eksternal; periksa konfigurasi Resend, koneksi provider, serta Riwayat webhook. |

## Referensi

- [GitHub: publish Docker images](https://docs.github.com/en/actions/tutorials/publish-packages/publish-docker-images).
- [GitHub: Container registry dan autentikasi](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry).
- [Docker Compose up](https://docs.docker.com/reference/cli/docker/compose/up/).
- [Payment API](payment-api.md), [webhook](webhooks.md), dan [kontrak OpenAPI](openapi.yaml).
