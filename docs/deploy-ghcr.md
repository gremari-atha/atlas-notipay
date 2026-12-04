# Deploy GHCR: runner Traefik dan PostgreSQL di server terpisah

Alurnya tetap **push GitHub → GitHub Actions build/publish GHCR → runner pull
image → Docker Compose**. Tidak ada build aplikasi di server.

Produksi mengikuti pola `atlas-infra/atlasrunner/docker-compose.yml`: Traefik
yang **sudah berjalan** menangani domain, HTTPS, dan routing. Database Notipay
ada pada server PostgreSQL terpisah yang diakses melalui jaringan private.
Compose lokal tetap menggunakan Caddy dan PostgreSQL lokal; lihat
[panduan lokal](menjalankan-lokal.md).

```text
Server runner
  Internet → Traefik yang sudah ada
               ├─ /api dan /api/* → api:8080
               └─ path lainnya   → web:3000
                                      ↓ SSR melalui network app
                                    api
  worker → provider / webhook
  api dan worker → IP private server database → PostgreSQL / database notipay
```

## 1. File, image, dan batas deployment

| File | Peran |
| --- | --- |
| [Workflow GHCR](../.github/workflows/build-push.yml) | Validasi konfigurasi deployment, build dan publish dua image. |
| [`compose.production.yaml`](../compose.production.yaml) | **Standalone**, hanya `web`, `api`, dan `worker`; tanpa `build:`, Caddy, PostgreSQL lokal, atau port host. |
| [`.env.production.example`](../.env.production.example) | Template konfigurasi; salin menjadi `.env.production` yang tidak di-commit. |

Image Linux **amd64/arm64**:

```text
ghcr.io/gremari-atha/atlas-notipay-api:TAG
ghcr.io/gremari-atha/atlas-notipay-web:TAG
```

API dan worker memakai image `-api` yang sama dengan command `api`/`worker`.
Image web mendengarkan port **3000**, bukan port 80 seperti beberapa aplikasi
Atlas lain. Tidak perlu menyalin `Caddyfile` ke runner.

### Tag dan publikasi

- Push `main`: tag `sha-<SHA lengkap 40 karakter>` dan `latest`.
- Push tag SemVer `v1.0.0`: tag `1.0.0` dan SHA, tidak mengubah `latest`.
- Run workflow manual: tag SHA; `latest` hanya ketika ref adalah `main`.

**Gunakan satu tag SHA dari workflow yang seluruh job-nya sukses** untuk API,
worker, dan web. Dua image tidak dipublish secara atomik. `latest` dapat bergeser;
tag SHA pun bisa ditimpa ketika build dijalankan ulang. Catat digest jika perlu
audit artefak yang lebih ketat. Build multi-arsitektur dapat memerlukan waktu.

Workflow memvalidasi konfigurasi dan build (termasuk typecheck web), bukan seluruh
suite integrasi/browser atau sertifikasi kesiapan produksi. HTTPS, email,
provider, webhook, monitoring, dan pemulihan tetap perlu diuji pada deployment.

## 2. Penyiapan GitHub dan akses GHCR

Repository: **https://github.com/gremari-atha/atlas-notipay**.

1. Pastikan Actions aktif pada **Settings → Actions → General**, termasuk action
   Docker yang digunakan workflow.
2. Push perubahan, lalu tunggu **Actions → Build and Push Docker Images** sukses
   untuk validasi dan kedua image.
3. Periksa `atlas-notipay-api` serta `atlas-notipay-web` di
   [Packages pemilik](https://github.com/gremari-atha?tab=packages).

Publish menggunakan `GITHUB_TOKEN` otomatis dengan `contents: read` dan
`packages: write`. **Tidak perlu secret aplikasi atau PAT khusus CI.** Jika
publish ditolak, periksa kebijakan organisasi dan **Manage Actions access** pada
package yang sebelumnya dibuat di luar workflow repository ini.

Package baru biasanya private. Untuk pull dari server pilih salah satu:

- **Private:** login GHCR menggunakan akun yang memiliki akses package, dengan
  PAT **classic** `read:packages`; otorisasi SSO bila diwajibkan organisasi.
- **Public:** pemilik mengubah visibility **kedua package** melalui Package
  settings. Setelah itu pull tidak membutuhkan login. Ini mempublikasikan image
  aplikasi; visibility repository tidak otomatis mengubah visibility package.

Jangan kirim token ke chat atau menaruhnya pada source/`.env.production`.

## 3. Persiapan infrastruktur

### Runner

- Linux amd64/arm64 dengan Docker Engine dan Compose yang mendukung `up --wait`.
- Traefik Docker provider sudah berjalan dengan network **`traefik-public`**,
  entrypoint **`web`/`websecure`**, dan resolver **`myresolver`**, sesuai contoh
  `atlasrunner`. Semuanya dapat diubah melalui environment.
- Domain aplikasi mengarah ke runner. A/AAAA harus sesuai konektivitas server.
  TCP 80/443 tetap milik Traefik yang ada; Notipay tidak mengikat port host baru.
- Akses keluar ke GHCR, DNS, database private, Resend/Google bila dipakai,
  ShopeePay, serta receiver webhook. Jam server harus tersinkronisasi.

Periksa network yang sudah dipakai Traefik, **bukan membuat network baru secara
asal dengan nama serupa**:

```sh
docker network inspect traefik-public
```

Network tersebut harus berada pada Docker daemon runner yang sama, terhubung ke
Traefik, dan bukan network `internal: true` yang memblokir koneksi keluar.
Jika Traefik memakai constraint provider, pastikan container Notipay diizinkan.
Tidak ada perubahan otomatis pada stack `atlas-infra` atau Traefik Anda.

### Server database

Gunakan **database serta role khusus Notipay**, walaupun PostgreSQL-nya satu
server dengan Atlas API. **Jangan menggunakan database/schema Atlas API yang
sudah ada.** Migrasi Notipay membuat tabelnya sendiri pada schema `public`.
Versi yang dipakai dan diuji stack lokal adalah PostgreSQL 18; validasi dahulu
jika server database menggunakan versi berbeda.

Prasyarat operator database:

1. Buat role login `notipay` yang bukan superuser dan database `notipay` milik role
   tersebut. Role harus dapat membuat/mengubah schema/tabel untuk migrasi.
   Contoh pada sesi `psql` administrator, **hanya jika belum ada**:

   ```sql
   CREATE ROLE notipay LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
   \password notipay
   CREATE DATABASE notipay OWNER notipay;
   ```

   `\password` meminta password secara interaktif; jangan menaruh password dalam
   SQL yang direkam atau history. Ikuti kebijakan akses dan autentikasi server.
2. PostgreSQL mendengarkan alamat private melalui `listen_addresses`. Jika ada
   container PostgreSQL pada server DB, publikasi port/firewall juga harus
   memungkinkan akses dari runner private, bukan hanya loopback server DB.
3. Izinkan database/role tersebut melalui `pg_hba.conf` untuk sumber koneksi
   runner yang benar. Dengan TLS, bentuk rule misalnya
   `hostssl notipay notipay <IP_PRIVATE_RUNNER>/32 scram-sha-256`; ini template,
   bukan baris yang bisa ditempel tanpa mengganti alamat. Sesuaikan urutan rule.
4. Firewall/security group hanya mengizinkan port PostgreSQL dari sumber private
   yang diperlukan; **jangan membuka 5432 ke internet**.
5. Siapkan backup/restore, kapasitas, dan pemantauan di server DB. Satu API memakai
   pool maksimum 10 koneksi dan worker 4; CLI/migrasi dapat menambah koneksi.

Dengan Docker bridge biasa, trafik keluar umumnya di-SNAT menjadi IP runner;
konfigurasi jaringan lain dapat berbeda. Periksa sumber yang benar-benar
terlihat pada server DB, jangan berasumsi IP container harus masuk `pg_hba.conf`.

### Mengapa akses IP private tetap bisa berjalan?

- `web` dan `api` terhubung ke network external Traefik serta network `app`
  khusus stack (`internal: true`). Traefik mengakses port container secara langsung.
- API keluar ke database melalui network Traefik yang mempunyai jalur keluar.
- `worker` **tidak masuk network Traefik**. Ia memakai network bridge `egress`
  biasa untuk mengakses database private, provider, dan webhook.
- Network `app` hanya untuk komunikasi internal. SSR memakai alias
  `notipay-api-internal`, bukan nama generik `api` yang bisa bentrok dengan stack
  lain pada network Traefik bersama.

`external: true` berarti network dikelola di luar Compose, **bukan berarti IP
database harus public**. Tidak perlu `network_mode: host` atau publikasi port
database pada runner. Jalur host, IP forwarding/NAT Docker, dan firewall tetap
harus berfungsi. Pastikan subnet Docker pada network Traefik/egress **tidak
tumpang tindih dengan subnet private server database**; konflik route tidak
bisa diperbaiki hanya dengan menambah label Traefik.

## 4. Salin file dan isi konfigurasi

Pilih commit yang workflow-nya sudah sukses; ambil SHA lengkap di komputer
pengembangan dengan `git rev-parse HEAD`. Pada runner:

```sh
mkdir -p ~/atlas-notipay
chmod 700 ~/atlas-notipay
```

Dari root repository komputer pengembangan (ganti tujuan SSH):

```sh
scp compose.production.yaml .env.production.example deploy@RUNNER:~/atlas-notipay/
```

Pada runner, hanya untuk setup baru:

```sh
cd ~/atlas-notipay
cp .env.production.example .env.production
chmod 600 .env.production
```

Jangan menimpa environment yang sudah ada. Tidak perlu clone source di server.
Gunakan file deployment dari versi yang sesuai image, bukan sembarang `main`
terbaru. Isi template menggunakan editor tepercaya:

| Variabel | Nilai |
| --- | --- |
| `IMAGE_PREFIX` | `ghcr.io/gremari-atha/atlas-notipay`. |
| `IMAGE_TAG` | `sha-` + SHA lengkap workflow sukses, atau rilis seperti `1.0.0`. Satu tag untuk kedua image. |
| `COMPOSE_PROJECT_NAME` | Default `atlas-notipay`; gunakan nama berbeda jika menjalankan instance lain. |
| `DATABASE_URL` | URL **database khusus Notipay** di IP private server DB, sama untuk API/worker. |
| `SECRETS_ENCRYPTION_KEY` | Key persisten tersendiri, tepat 64 karakter hex; backup bersama database. |
| `APP_HOST` | Domain tanpa skema/path, misalnya `pay.domain-anda.id`. |
| `APP_ORIGIN` | Origin browser persis, misalnya `https://pay.domain-anda.id`, tanpa trailing slash/path. Harus sesuai `APP_HOST`. |
| `TRAEFIK_NETWORK` | Default `traefik-public`; network yang benar-benar dipakai Traefik. |
| `TRAEFIK_HTTP_ENTRYPOINT`, `TRAEFIK_HTTPS_ENTRYPOINT` | Default `web` dan `websecure`. |
| `TRAEFIK_CERT_RESOLVER` | Default `myresolver`, sudah dikonfigurasi di Traefik. |
| `TRAEFIK_ROUTER_PREFIX` | Default `notipay`; nama router/service/middleware harus unik pada provider Traefik bersama. Untuk instance kedua ganti ini **dan** nama project/domain/database. |
| `RESEND_API_KEY`, `RESEND_FROM` | Key serta pengirim/domain terverifikasi untuk email verifikasi dan reset. |
| `RESEND_API_URL` | Kosong untuk layanan normal. |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Opsional; kosongkan keduanya jika tidak dipakai. |
| `ADMIN_TOKEN` | Secret tersendiri untuk Admin; masih perlu enroll TOTP. |
| `SUPPORT_EMAIL` | Kontak asli, boleh kosong. |

Contoh URL database (ganti seluruh nilai contoh):

```dotenv
DATABASE_URL=postgres://notipay:URL_ENCODED_PASSWORD@10.0.0.10:5432/notipay?sslmode=require
```

Gunakan percent-encoding untuk karakter khusus username/password URI. Jangan
menggunakan hostname `postgres` atau `localhost` dari Compose lokal: keduanya
bukan server database terpisah. IP private tidak otomatis mengenkripsi trafik.

Pilih TLS mengikuti konfigurasi server:

- `verify-full` disarankan dengan CA tepercaya dan hostname/IP yang cocok dengan
  sertifikat. Jika menggunakan CA privat, mount berkas CA secara read-only pada
  **API dan worker**, lalu set `sslrootcert` ke path dalam container di URL.
- `require` meminta koneksi terenkripsi tetapi jangan menganggapnya jaminan
  verifikasi identitas server seperti `verify-full`.
- `disable` hanya jika sengaja menerima trafik plaintext pada jaringan private
  tepercaya; bukan fallback otomatis ketika TLS gagal.

Buat key enkripsi dengan `openssl rand -hex 32`; jalankan generator **terpisah**
untuk `ADMIN_TOKEN`. Gunakan password database yang disiapkan operator DB,
bukan password PostgreSQL lokal. Jangan mengganti key enkripsi ketika database
telah berisi secret. `.env.production` tidak perlu di-`source`.

Google OAuth memakai client **Web application**, redirect URI:

```text
https://pay.domain-anda.id/api/v1/auth/google/callback
```

Tidak perlu CORS/subdomain API terpisah. Browser memakai `/api` pada origin yang
sama; `APP_ORIGIN` juga menentukan cookie `Secure` dan validasi Origin.

## 5. Preflight dan deploy pertama

### Login GHCR jika image private

Pada Bash interaktif runner:

```bash
read -r -p 'GitHub username untuk pull: ' GHCR_USERNAME
read -r -s -p 'PAT classic (read:packages): ' GHCR_TOKEN
printf '\n'
printf '%s' "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USERNAME" --password-stdin
unset GHCR_TOKEN
```

Lewati jika kedua image public. Gunakan pengguna OS yang sama untuk login dan
pull; jangan mencampur `docker` dan `sudo docker` tanpa mengatur credential
store yang sesuai. Lindungi akun server dan konfigurasi Docker.

### Validasi konfigurasi dan konektivitas database

```sh
docker compose --env-file .env.production -f compose.production.yaml config --quiet
docker compose --env-file .env.production -f compose.production.yaml pull
```

Jangan mencetak `config` tanpa `--quiet` ke log: hasil resolve berisi secret.
Compose hanya memeriksa keberadaan variabel, bukan apakah alamat private dapat
dihubungi atau user database benar.

Periksa jaringan dari **kedua jalur container**, bukan hanya dari host, dengan
migrasi serta readiness yang benar-benar membaca database:

1. Operator DB menyediakan database baru/kosong Notipay dan kredensialnya.
2. Jalankan migrasi API secara eksplisit (ini **menulis schema**, bukan sekadar
   ping; jalankan hanya ke database Notipay yang sudah benar):

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml run --rm --no-deps --label traefik.enable=false api migrate
   ```

3. Jalankan layanan dan periksa readiness worker yang membaca database melalui
   jalur `egress`:

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml up --detach --no-build --wait
   docker compose --env-file .env.production -f compose.production.yaml ps
   docker compose --env-file .env.production -f compose.production.yaml exec -T api /notipay healthcheck
   docker compose --env-file .env.production -f compose.production.yaml exec -T worker /notipay healthcheck
   ```

API juga memigrasikan schema otomatis saat startup; migrasi eksplisit pertama
membantu membedakan masalah DB dari masalah domain/Traefik. Healthcheck worker
benar-benar membaca konfigurasi di database. Tidak ada `depends_on: postgres`
karena database ada di server lain. Kalau DB belum siap, atasi konfigurasi/
firewall; kebijakan restart tidak menyediakan database atau membuat role.

### Kontrak routing dan keamanan

- HTTPS frontend: router priority **10** menuju web port 3000.
- HTTPS API: `Host(domain) && (Path(/api) || PathPrefix(/api/))`, priority **100**,
  menuju API port 8080, **tanpa StripPrefix**. `/apix` bukan path API.
- HTTP seluruh domain diarahkan ke HTTPS, termasuk path API, tanpa mengganti
  path/query. Router dan middleware memakai prefix khusus agar tidak bertabrakan
  dengan router `api`/`web`/`redirect-to-https` Atlas lain.
- Middleware `nosniff`, penghapusan header `Server`, kompresi, dan kebijakan
  **`Referrer-Policy: no-referrer`** berlaku pada kedua router. Kebijakan global
  ini lebih ketat dari default Caddy lama, sehingga tidak melemahkan halaman
  token/checkout yang sudah memakai `no-referrer`. Cache-Control aplikasi tidak
  ditimpa; jangan tambahkan middleware cache pada autentikasi atau data privat.
- Worker berlabel `traefik.enable=false`; tidak membuka port host atau route.
  Tidak ada service PostgreSQL atau volume database produksi pada runner.

Network Traefik bersama bukan isolasi antar-aplikasi: container lain di network
yang sama dapat menghubungi port API/web. Autentikasi tetap wajib di aplikasi;
firewall host saja bukan pengganti isolasi container. Worker punya jalur egress
sendiri dan database tetap dibatasi di server DB.

Periksa kebijakan access log/analytics Traefik: jangan merekam cookie,
Authorization, body autentikasi, atau URL lengkap dengan token verifikasi/reset
dan kode OAuth. Middleware header tidak otomatis menyamarkan log proxy.

## 6. Verifikasi aplikasi

Ganti domain, jangan gunakan `curl -k` untuk menyembunyikan masalah TLS:

```sh
curl --fail https://pay.domain-anda.id/health
curl --fail https://pay.domain-anda.id/api/health/live
curl --fail https://pay.domain-anda.id/api/health/ready
curl -I http://pay.domain-anda.id/api/health/live
```

Periksa juga `/api/path-tidak-ada`: harus **404 JSON dari Go**, bukan HTML
frontend. HTTP harus redirect ke HTTPS dengan path tetap. `up --wait` sukses
tidak membuktikan sertifikat/domain/routing Traefik sudah benar.

```sh
docker compose --env-file .env.production -f compose.production.yaml logs --tail=100 api worker web
```

Jika masalah proxy, periksa log/konfigurasi **Traefik pada stack infrastruktur**,
bukan mencari service Caddy di Notipay. Samarkan informasi sensitif sebelum
membagikan log. Kemudian uji:

1. Registrasi → email verifikasi nyata → konfirmasi → onboarding, atau login
   Google jika dikonfigurasi; cookie login, SSR halaman bersesi, logout, serta
   reset password jika menggunakan akun password.
2. Konfigurasi Merchant dan koneksi provider milik sendiri. Jangan menganggap
   healthcheck valid sebagai bukti QRIS/token provider valid.
3. Admin: isi token, lalu `exec -T api /notipay admin-totp-init` dengan opsi
   Compose yang sama. URI enrollment rahasia; impor langsung ke authenticator.
   Jangan mengulang `init` pada database yang sudah memiliki TOTP.
4. Bila memakai pembelian Kredit, konfigurasi Merchant Atlas dari Admin.
5. Buat API key, konfigurasi webhook sebelum transaksi uji, verifikasi signature
   raw-body/timestamp/event ID serta nominal/pesanan di receiver. Ikuti
   [Payment API](payment-api.md), [webhook](webhooks.md), dan
   [uji ShopeePay](shopeepay-testing.md). Pembayaran produksi tetap uang nyata.

## 7. Update dan rollback

Deployment satu runner ini **bukan zero-downtime**. Jadwalkan maintenance dan
pertimbangkan transaksi aktif: downtime tidak memperpanjang tenggat pembayaran
atau retry webhook. Traefik serta PostgreSQL eksternal tetap berjalan.

1. Tunggu seluruh workflow versi baru sukses. Catat versi/digest sebelumnya.
2. Operator database membuat backup teruji; simpan environment/key dan file
   deployment versi lama secara aman.
3. Salin file deployment baru jika berubah. Jangan menimpa `.env.production`
   dengan template; ubah `IMAGE_TAG` dan konfigurasi yang memang dibutuhkan.
4. Validasi serta pull **sebelum** menghentikan aplikasi lama:

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml config --quiet
   docker compose --env-file .env.production -f compose.production.yaml pull
   ```

5. Hentikan penulis lama sebelum API baru memigrasikan schema:

   ```sh
   docker compose --env-file .env.production -f compose.production.yaml stop worker web api
   docker compose --env-file .env.production -f compose.production.yaml up --detach --no-build --wait
   ```

6. Periksa healthcheck kedua proses Go, domain/TLS, sesi browser, dan pekerjaan
   worker. Jika gagal, jangan menghapus data atau mengganti key enkripsi.

Environment baru diterapkan dengan `up`/recreate, bukan `restart` saja.
Tag rilis SemVer opsional dapat dipublish dengan `git tag v1.0.0` dan
`git push origin v1.0.0` dari commit yang telah diuji.

**Rollback image bukan rollback database.** Schema dimigrasikan otomatis tanpa
downgrade otomatis. Gunakan image/config lama hanya bila schema kompatibel;
jika perlu restore, koordinasikan operator DB, key asli, serta rekonsiliasi
pembayaran/webhook. Efek provider/receiver tidak ikut mundur saat database
direstore. Jangan restore otomatis ke deployment aktif.

### Jika sebelumnya sudah memakai Compose produksi Caddy lama

Ini perubahan arsitektur, bukan hanya mengganti tag image. Backup dan pindahkan
database secara terencana bila sudah ada data lokal; jangan mengarahkan aplikasi
ke database kosong sambil menganggap riwayat lama otomatis ikut. Pertahankan
key enkripsi dan verifikasi hasil restore sebelum melanjutkan.

Hentikan stack lama dengan **file/environment lamanya** sebelum memulai stack
baru agar port Caddy dan container PostgreSQL lokal tidak tertinggal. `up`
dengan file baru tidak otomatis menghentikan service yang dihapus. Jangan pakai
`--remove-orphans`/`down -v` secara asal; volume lama harus tetap tersedia untuk
pemulihan sampai migrasi tervalidasi. Compose lokal tidak berubah.

## 8. Backup dan penghentian

Backup database dilaksanakan pada **server DB** atau tooling database tepercaya,
bukan `compose exec postgres` di runner karena service itu tidak ada.
Contoh dari shell operator DB yang memiliki client PostgreSQL sesuai versi:

```sh
umask 077
pg_dump -h DB_PRIVATE_HOST -p 5432 -U notipay -d notipay -W -Fc > notipay.dump
pg_restore --list notipay.dump
```

Gunakan kebijakan TLS/CA yang sama; parameter `PGSSLMODE`/`PGSSLROOTCERT` dapat
ditetapkan pada client untuk kebijakan tersebut. Password diminta interaktif,
bukan ditaruh di command/history. Sesuaikan akses berdasarkan lokasi eksekusi;
client harus diizinkan oleh firewall/`pg_hba.conf`. Dump/list yang sukses tetap
bukan bukti restore teruji. Backup konsisten secara logis tidak mencakup semua
perubahan yang terjadi sesudah snapshot backup.

Simpan dump terenkripsi off-server, key enkripsi/environment dan versi image/
deployment secara terlindungi. Jangan commit dump; isinya memuat data pribadi
dan autentikasi. Backup sertifikat Traefik merupakan tanggung jawab stack
infrastruktur, terpisah dari Notipay. Uji restore di lingkungan terisolasi.

Menghentikan aplikasi runner:

```sh
docker compose --env-file .env.production -f compose.production.yaml down
```

Ini tidak menghentikan Traefik atau PostgreSQL eksternal. Network external tidak
dihapus Compose. Jangan menjalankan prune volume/network global pada runner.

## 9. Troubleshooting

| Gejala | Pemeriksaan |
| --- | --- |
| Pull ditolak | Akses kedua package, PAT classic `read:packages`, SSO, dan pengguna OS credential store. |
| `manifest unknown` | Nama/tag kedua image dan seluruh job workflow; gunakan SHA lengkap. |
| `network ... not found` | `TRAEFIK_NETWORK` harus sama dengan network Traefik yang sudah ada pada daemon runner. |
| 404/502 Traefik | Label rule domain, entrypoint/resolver, priority, network, port API 8080/web 3000, healthcheck, dan constraint provider. |
| Domain HTTPS gagal | DNS, port 80/443 milik Traefik, konfigurasi resolver dan log Traefik; jangan menambahkan Caddy. |
| Host bisa akses DB tetapi container tidak | Route/NAT Docker, subnet Docker bertabrakan subnet private, network egress/internal, serta firewall forward. Uji API dan worker, bukan host saja. |
| DB timeout / connection refused | IP/port private, listen_addresses, port container pada server DB jika ada, routing dan firewall. |
| `no pg_hba.conf entry` / autentikasi DB gagal | Sumber yang terlihat di DB, rule database/role, password URI ter-encode, dan kebijakan TLS. |
| Migrasi gagal | Database khusus Notipay, role owner/izin DDL, ketersediaan/versi PostgreSQL; jangan memakai database Atlas API. |
| Login/POST ditolak | APP_ORIGIN harus HTTPS persis sesuai APP_HOST dan browser. Jangan memakai IP private/public sebagai origin browser. |
| SSR salah layanan | Gunakan alias app `notipay-api-internal`; jangan ganti dengan nama generik api pada network bersama. |
| Secret tidak dapat dibuka | API/worker harus memakai key asli database; jangan generate key pengganti. |

## Pengujian konfigurasi dari repository

```sh
make test-deployment
```

Tes ini memeriksa model Compose ter-resolve, label routing, ketiadaan port host/
database lokal, kesamaan URL DB API/worker, dan variabel wajib tanpa menjalankan
layanan. Tidak membaca file environment pribadi.

Uji integrasi **opsional** pada mesin pengembangan Linux dengan Node.js,
Docker Compose, OpenSSL, curl, dan daemon lokal `/var/run/docker.sock`:

```sh
make test-deployment-smoke
```

Harness membangun image, membuat resource bernama acak, dan menjalankan Traefik
serta PostgreSQL fixture. DB tidak masuk network aplikasi; port pada host
mensimulasikan endpoint DB eksternal untuk jalur API dan worker. Tes memeriksa
routing `/api` tanpa strip, 404 JSON, HTTPS/redirect, header, kompresi, cookie
Secure, SSR bersesi, logout/Origin, callback OAuth invalid, dan stop/up. Sertifikat
fixture hanya untuk tes, bukan ACME publik; tidak ada pembayaran atau email live.

**Jangan jalankan harness di runner produksi.** Ia memasang socket Docker pada
Traefik fixture; meski mount read-only dan provider dibatasi ke label fixture,
akses socket tetap sangat berprivilege. Hanya resource fixture yang dibersihkan,
bukan stack lokal/Atlas lain. Hasilnya tidak menggantikan uji IP private,
sertifikat, firewall, atau layanan eksternal pada server sebenarnya.

## Referensi

- [Traefik Docker routing](https://doc.traefik.io/traefik/reference/routing-configuration/other-providers/docker/).
- [Docker bridge networking](https://docs.docker.com/engine/network/drivers/bridge/).
- [PostgreSQL remote authentication](https://www.postgresql.org/docs/18/auth-pg-hba-conf.html).
- [GitHub Container registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry).
- [Payment API](payment-api.md), [webhook](webhooks.md), [OpenAPI](openapi.yaml).
