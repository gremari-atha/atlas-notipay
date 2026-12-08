# Menjalankan Atlas Notipay di lokal

Panduan ini menjalankan seluruh aplikasi melalui Docker Compose: frontend,
API, worker, PostgreSQL, dan reverse proxy Caddy. Jalankan semua perintah dari
direktori root repository, tempat `compose.yaml` berada.

> Menjalankan stack tidak otomatis membuat akun, memverifikasi email, atau
> menyimulasikan pembayaran sukses. Integrasi email, Google, dan ShopeePay tetap
> membutuhkan konfigurasi serta kredensial masing-masing.

Login ShopeePay baru memerlukan [tahap perangkat browser pemilik](shopee-device-bridge.md)
melalui ekstensi lokal Chrome/Chromium. Rebuild saja belum cukup: ikuti pemasangan
dan pairing pada panduan tersebut. Metode ini sudah diuji offline, **belum
terverifikasi OTP/login live atau siap produksi**; jangan mengirim nomor/password/
OTP lewat chat.

## 1. Prasyarat

- Docker Engine dengan plugin Docker Compose, atau Docker Desktop dengan Compose.
  Gunakan versi Compose yang mendukung `up --wait`.
- OpenSSL untuk membuat secret; `curl` untuk pemeriksaan HTTP.
- Koneksi internet untuk mengunduh image/dependensi saat build dan mengakses
  layanan eksternal yang digunakan.
- Port lokal **8080** dan **8443** tersedia.

Periksa instalasi:

```sh
docker version
docker compose version
openssl version
```

Tidak perlu memasang Go, Node.js, atau PostgreSQL di host untuk cara ini;
build dan runtime dijalankan di container.

## 2. Siapkan konfigurasi

**Jika belum ada file konfigurasi lokal**, salin template:

```sh
cp .env.example .env
```

Jangan menimpa `.env` yang sudah ada. Jika sebelumnya menggunakan `.env.local`,
gunakan file itu dan tambahkan `--env-file .env.local` pada **setiap** perintah
Compose, misalnya:

```sh
docker compose --env-file .env.local up --build --detach --wait
```

Contoh berikutnya menggunakan `.env` default. File environment lokal diabaikan
Git; jangan commit, mengirim, atau menampilkan isinya dalam log/tiket.

### Secret wajib

Jalankan generator dua kali, lalu salin masing-masing hasil ke variabel berbeda:

```sh
openssl rand -hex 32
openssl rand -hex 32
```

| Variabel | Isi |
| --- | --- |
| `POSTGRES_PASSWORD` | Hasil generator pertama. Hex aman untuk password yang disisipkan ke `DATABASE_URL`. |
| `SECRETS_ENCRYPTION_KEY` | Hasil generator kedua, tepat 64 karakter hex; jangan memakai nilai password database. |

`SECRETS_ENCRYPTION_KEY` mengenkripsi token provider, secret webhook, dan TOTP
Admin. API dan worker menerima kunci yang sama melalui Compose. Kunci kosong
membuat penyimpanan Merchant ditolak; format salah membuat startup gagal.

**Simpan kunci ini bersama strategi backup database. Jangan menggantinya sekadar
untuk mencoba ulang:** secret yang sudah tersimpan tidak dapat dibaca dengan
kunci baru. Mengganti `POSTGRES_PASSWORD` di `.env` juga tidak mengubah password
role PostgreSQL pada volume yang sudah terisi.

### Alamat lokal

Pertahankan konfigurasi berikut untuk akses dari komputer yang sama:

```dotenv
SITE_ADDRESS=:80
HTTP_BIND=127.0.0.1
HTTP_PORT=8080
HTTPS_BIND=127.0.0.1
HTTPS_PORT=8443
APP_ORIGIN=http://localhost:8080
```

Gunakan **`http://localhost:8080`** secara konsisten, bukan bergantian dengan
`http://127.0.0.1:8080`. `APP_ORIGIN` harus persis sesuai origin browser, termasuk
skema dan port, karena dipakai untuk validasi request akun dan URL aplikasi.
Konfigurasi lokal ini menggunakan HTTP, bukan HTTPS pada port 8443.

### Konfigurasi opsional

| Variabel | Kapan dibutuhkan |
| --- | --- |
| `RESEND_API_KEY`, `RESEND_FROM` | Registrasi/verifikasi email dan pemulihan password. Gunakan pengirim/domain terverifikasi di Resend. |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Login Google; boleh keduanya kosong jika tidak digunakan. |
| `ADMIN_TOKEN` | Login Admin; buat dengan pemanggilan `openssl rand -hex 32` tersendiri. Masih perlu inisialisasi TOTP. |
| `SUPPORT_EMAIL` | Kontak dukungan; boleh kosong. |

Biarkan `RESEND_API_URL` kosong untuk layanan Resend normal. Tidak ada inbox
email lokal bawaan pada Compose ini. Tanpa konfigurasi email, landing tetap
dapat dibuka tetapi pengiriman verifikasi/reset tidak dipalsukan berhasil.

Untuk Google, daftarkan OAuth client bertipe **Web application** dengan redirect
URI persis:

```text
http://localhost:8080/api/v1/auth/google/callback
```

Jika origin/port diubah, sesuaikan URI tersebut juga. Saat Google dikonfigurasi,
API memerlukan akses internet untuk discovery dan autentikasi Google.

## 3. Jalankan aplikasi

Validasi konfigurasi tanpa mencetak nilai secret:

```sh
docker compose config --quiet
```

Bangun dan jalankan stack:

```sh
docker compose up --build --detach --wait
docker compose ps
```

Build pertama mengunduh image dan dependensi sehingga dapat memerlukan waktu.
API menerapkan migrasi database saat startup; tidak perlu menjalankan migrasi
manual. Worker dimulai setelah API sehat.

Buka **http://localhost:8080** di browser.

| Service | Peran |
| --- | --- |
| `caddy` | Pintu masuk browser; meneruskan `/api` ke Go dan halaman lain ke web. |
| `web` | Frontend dan server-side rendering. |
| `api` | Autentikasi, konfigurasi, transaksi, dan migrasi. |
| `worker` | Pengecekan provider, tenggat pembayaran, serta pengiriman webhook. |
| `postgres` | Penyimpanan data persisten. |

Hanya Caddy mempublikasikan port host. Database, API, dan web tidak perlu dibuka
langsung ke host atau internet.

### Pemeriksaan kesehatan

```sh
curl --fail http://localhost:8080/health
curl --fail http://localhost:8080/api/health/live
curl --fail http://localhost:8080/api/health/ready
docker compose exec -T worker /notipay healthcheck
```

Healthcheck sukses menunjukkan proses siap, **bukan** bukti email terkirim,
token ShopeePay valid, pembayaran sukses, atau webhook sudah diterima.

Jika gagal, periksa log:

```sh
docker compose logs --tail=100 api worker web caddy postgres
```

Periksa dan samarkan informasi sensitif sebelum membagikan log.

## 4. Buat akun dan Merchant pertama

1. Buka `/mulai`, daftar menggunakan email dan password minimal 12 karakter.
2. Buka email verifikasi, lalu konfirmasikan melalui tombol pada halaman tautan.
   Jika pengiriman gagal setelah registrasi, akun bisa sudah tersimpan: perbaiki
   konfigurasi email, masuk, lalu kirim ulang verifikasi. Kirim ulang dibatasi
   satu kali per menit. Tidak ada bypass verifikasi untuk penggunaan lokal.
3. Alternatifnya, gunakan login Google jika sudah dikonfigurasi. Email Google
   harus terverifikasi. Jangan mencoba mencampur metode password dan Google
   untuk email yang sama.
4. Selesaikan `/onboarding` dengan nama dan kode Merchant, QRIS statis asli
   milik Anda (teks atau gambar yang didukung), koneksi akun ShopeePay atau GoPay,
   WhatsApp, serta rentang Kode unik. Filter outlet dan URL webhook opsional.
   Kedua provider memakai **Hubungkan akun** dengan nomor/OTP dan pilihan scope;
   GoPay tidak memerlukan salinan access token manual. Jangan mencoba login akun
   asli selama development fixture atau sebelum izin uji live diberikan.
5. Setelah onboarding, buka dashboard. Verifikasi akun memberi bonus awal
   **1.000 Kredit** tepat sekali; saldo ini bukan saldo uang di provider.

Penyimpanan Merchant hanya memvalidasi konfigurasi secara lokal, **tidak**
langsung menguji akses provider. Jangan memasukkan token ke chat, perintah
terminal, screenshot, atau file yang akan di-commit. Pengelolaan berikutnya
tersedia di `/merchant`, sedangkan **Hubungkan ulang** tersedia di `/koneksi`.
Autentikasi provider terpisah memanggil HTTP provider hanya saat pemilik memilih
Hubungkan akun/OTP/scope. Baca [batas pengujian dan sesi](provider-sessions.md)
sebelum akses asli; development memakai fixture, bukan kredensial nyata.

## 5. Coba transaksi dan integrasi

### Melalui dashboard

Pilih **Buat pembayaran**, isi Merchant serta Nominal pokok, lalu buka payment
link yang dihasilkan. Pastikan worker tetap berjalan untuk pembaruan status.

**Pembayaran melalui stack lokal tetap pembayaran uang nyata**, bukan sandbox.
Untuk uji sukses diperlukan QRIS/token valid dan pembayaran yang benar-benar
tercatat di provider. Periksa tujuan dan total pada aplikasi Pembayar sebelum
menyetujui. Tidak ada endpoint paksa sukses. Ikuti
[panduan uji ShopeePay](shopeepay-testing.md) untuk skenario pembayaran nyata.

### Dari backend aplikasi Anda

1. Buat API key melalui dashboard → **API key** (`/api-key`). Salin secret saat
   ditampilkan; secret tidak bisa dibaca kembali setelah tampilan ditutup.
2. Gunakan base URL **`http://localhost:8080`** untuk backend yang berjalan di
   host yang sama. `localhost` di dalam container/backend lain menunjuk ke
   container/mesin itu sendiri; sesuaikan konektivitas bila backend terpisah.
3. Pilih mode `payment_page` untuk halaman Atlas, atau `qris_payload` untuk
   menampilkan QR sendiri. `qris_payload` tidak mewajibkan `callback_url`.
4. Simpan API key hanya di backend. Lihat [Payment API](payment-api.md) untuk
   request pembuatan, idempotensi, dan pengecekan status.

Gunakan `expires_at` dari respons untuk menghentikan tampilan QR. Jika status
masih `verifying`, tunggu hasil final dari Atlas; countdown bukan bukti gagal.
`callback_url` hanya navigasi browser, **bukan bukti pembayaran**.

### Webhook ketika pengembangan lokal

Worker menolak tujuan privat, termasuk `localhost`, `127.0.0.1`, dan IP LAN.
Karena itu URL webhook tidak bisa langsung menunjuk ke backend lokal.

1. Jalankan endpoint penerima webhook pada backend Anda.
2. Sediakan URL **HTTPS publik**, misalnya tunnel ke endpoint lokal tersebut.
3. Di `/merchant`, isi URL webhook publik dan buat/rotasi secret webhook.
4. Simpan secret pada backend penerima, lalu verifikasi HMAC dari **raw body**,
   timestamp, event ID, serta hubungan transaksi dan nominal sebelum memprosesnya.
5. Konfigurasikan URL/secret **sebelum** membuat transaksi uji. Memasang URL baru
   tidak otomatis mengirim event lama; gunakan replay manual jika diperlukan.
6. Periksa **Riwayat webhook** pada detail transaksi untuk melihat hasil upaya.

Pengiriman dapat berulang/tidak berurutan: deduplikasi event ID dan terapkan
`status_version`. Kontrak lengkap, contoh verifikasi, dan retry ada di
[panduan webhook](webhooks.md).

Untuk akses aplikasi Atlas dari perangkat lain, konfigurasi default yang bind
ke `127.0.0.1` tidak cukup. Panduan ini tidak membuka akses LAN/internet secara
otomatis. Jika memakai origin publik/tunnel untuk Atlas, sesuaikan `APP_ORIGIN`
dan redirect URI Google; jangan mengekspos database atau service internal.

## 6. Admin (opsional)

Setelah mengisi `ADMIN_TOKEN` dengan secret tersendiri dan memastikan kunci
enkripsi persisten tersedia, terapkan perubahan environment:

```sh
docker compose up --detach --wait
docker compose exec -T api /notipay admin-totp-init
```

CLI menampilkan URI enrollment `otpauth://…`. Impor ke authenticator tepercaya;
**URI tersebut rahasia**, jangan salin ke situs QR publik atau log. Inisialisasi
hanya dilakukan sekali pada database tersebut. Buka
**http://localhost:8080/admin/masuk** dan masuk dengan token serta kode TOTP.

Tidak perlu menyiapkan Admin hanya untuk menjalankan landing atau akun Pengguna.
Prosedur pemulihan TOTP tersedia di [README](../README.md#admin-login-dan-pemulihan-totp).

## 7. Hentikan, jalankan lagi, dan perbarui

Hentikan serta hapus container/network stack **tanpa menghapus volume data**:

```sh
docker compose down
```

Jalankan kembali:

```sh
docker compose up --detach --wait
```

Sesudah perubahan kode, bangun ulang image:

```sh
docker compose up --build --detach --wait
```

Compose ini **tidak memakai hot reload**. Perubahan source tidak langsung tampil
di container yang sedang berjalan.

Sesudah perubahan `.env`, jalankan `docker compose up --detach --wait` agar
service dengan konfigurasi berubah dibuat ulang. `docker compose restart`
saja **tidak memuat perubahan environment**.

Jangan memakai opsi `down --volumes`/`down -v` atau menghapus volume untuk
memperbaiki masalah rutin: itu menghapus database persisten stack ini. Simpan
backup database dan kunci enkripsi sebelum melakukan perubahan berisiko.

## 8. Masalah yang sering terjadi

| Gejala | Pemeriksaan / tindakan |
| --- | --- |
| Compose meminta `POSTGRES_PASSWORD` | Isi file environment yang benar; jika memakai `.env.local`, sertakan `--env-file .env.local`. |
| Port 8080 sudah dipakai | Pilih port lain, misalnya `HTTP_PORT=8081`, dan ubah `APP_ORIGIN=http://localhost:8081`; sesuaikan Google bila digunakan, lalu jalankan ulang Compose. |
| POST akun ditolak karena Origin | Buka alamat persis sesuai `APP_ORIGIN`; jangan bergantian memakai `localhost` dan `127.0.0.1`. |
| `email_send_failed` | Periksa key, pengirim/domain Resend, dan koneksi keluar API. Akun bisa sudah tersimpan; masuk lalu kirim ulang setelah konfigurasi diperbaiki. |
| Google belum dikonfigurasi / gagal startup | Periksa kedua kredensial, redirect URI, dan akses internet API. Jika tidak dipakai, kosongkan kedua kredensial. |
| `secrets_unconfigured` / secret tidak dapat dibuka | Pastikan key berformat benar dan API/worker memakai key asli yang sama dengan database; jangan buat key baru untuk database lama. |
| Database gagal login setelah password `.env` diganti | Volume lama masih memakai password role lama. Pulihkan konfigurasi yang sesuai atau lakukan perubahan password database terencana; jangan menghapus volume. |
| Pembayaran tetap pending/verifying | Periksa worker, token/kondisi koneksi di `/koneksi`, filter outlet, total dan waktu pembayaran. Tidak ada polling provider ketika koneksi tidak punya transaksi aktif. Jangan bayar ulang atau paksa sukses. |
| Webhook gagal | Gunakan URL publik, pastikan secret/raw-body verification benar, periksa waktu server dan Riwayat webhook. Respons non-2xx, timeout, serta redirect dianggap gagal. |
| Build/readiness gagal | Periksa `docker compose ps` dan log service terkait; pastikan Docker berjalan, internet tersedia, serta resource/disk mencukupi. |

## Referensi

- [Konfigurasi environment](../.env.example) dan [definisi stack](../compose.yaml).
- [Payment API](payment-api.md), [webhook](webhooks.md), dan
  [kontrak OpenAPI](openapi.yaml).
- Dokumentasi resmi Docker Compose: [`up`](https://docs.docker.com/reference/cli/docker/compose/up/)
  dan [`down`](https://docs.docker.com/reference/cli/docker/compose/down/).
