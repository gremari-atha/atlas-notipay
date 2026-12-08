# Atlas Notipay

Panduan: [jalankan lokal](docs/menjalankan-lokal.md) ·
[deploy server melalui GHCR](docs/deploy-ghcr.md) ·
[integrasi aplikasi](docs/integrasi-aplikasi.md).

Perubahan pra-rilis: transaksi `/api/v1` dan webhook baru memakai representasi
QRIS ala Midtrans (bukan kompatibilitas SDK/Snap/signature). Login/refresh HTTP
ShopeePay dan sesi GoPay sedang divalidasi offline; **belum ada verifikasi live
alur baru atau akun GoPay Merchant**. Lihat [sesi provider](docs/provider-sessions.md)
dan [kontrak GoPay](docs/gopay-contract.md). Uji live membutuhkan izin baru pemilik.

ShopeePay kini memiliki [tahap perangkat browser pemilik](docs/shopee-device-bridge.md)
melalui ekstensi lokal untuk uji berizin, tanpa browser automation. Login lanjutan
dan feed tetap HTTP; penerimaan report/OTP asli belum terbukti. Jangan memakai
metode ini sebagai klaim siap produksi hanya karena fixture lulus.

Produksi memakai Traefik yang sudah ada di runner dan PostgreSQL pada server
database melalui IP private (`compose.production.yaml`). Compose lokal di bawah
tetap mandiri dengan Caddy dan PostgreSQL lokal; jangan menggabungkan kedua file.

Fondasi tiket [01](.scratch/atlas-notipay/issues/01-landing-dan-deployment.md), identitas email tiket [03](.scratch/atlas-notipay/issues/03-identitas-email-dan-bonus.md), onboarding Merchant tiket [04](.scratch/atlas-notipay/issues/04-onboarding-merchant-pertama.md), login Google tiket [05](.scratch/atlas-notipay/issues/05-login-google.md), pemulihan password tiket [06](.scratch/atlas-notipay/issues/06-pemulihan-password-dan-akun.md), autentikasi Admin tiket [07](.scratch/atlas-notipay/issues/07-autentikasi-admin-dan-totp.md), dan payment link/expiry tiket [08](.scratch/atlas-notipay/issues/08-payment-link-dan-expiry.md).

Landing, akun, onboarding, dashboard, serta payment link berjalan dengan TanStack Start SSR dan HTTP Go. Tarif, Merchant, saldo, dan riwayat **bukan konstanta frontend**: PostgreSQL 18 → HTTP Go → SSR/browser. Bonus verifikasi 1.000 Kredit diposting tepat sekali. Tiket [09](.scratch/atlas-notipay/issues/09-pencocokan-dan-biaya-tepat-sekali.md) menambahkan settlement/biaya atomik; tiket [10](.scratch/atlas-notipay/issues/10-pembayaran-shopeepay-nyata.md) memasang adapter HTTP ShopeePay berdasarkan kontrak terbatas. **Pengguna melaporkan uji pembayaran/pencocokan live terbatas lulus pada 2026-11-16**, termasuk dua bank/e-wallet; [catatan hasil dan panduan](docs/shopeepay-testing.md) menjelaskan cakupan serta hal yang belum dilaporkan. Ini bukan sertifikasi seluruh aplikasi atau kesiapan produksi menyeluruh. Tidak ada bypass onboarding atau endpoint paksa sukses.

## Demo lokal

Panduan langkah demi langkah, penyiapan akun/Merchant, webhook lokal, dan
troubleshooting tersedia di [Menjalankan Atlas Notipay di lokal](docs/menjalankan-lokal.md).
Untuk perubahan integrasi/sesi kedua provider, lihat [bukti pengujian dan blocker
yang belum selesai](docs/multiprovider-verification.md); fixture lulus bukan
verifikasi login ShopeePay atau kompatibilitas GoPay Merchant asli.

Prasyarat: Docker Engine + Compose. Buat konfigurasi lokal (jangan commit `.env`):

```sh
cp .env.example .env
openssl rand -hex 32
```

Isi `POSTGRES_PASSWORD` dengan hasil generator. Gunakan karakter URL-safe (hasil hex di atas aman), karena password dipakai pada `DATABASE_URL`. Jalankan generator sekali lagi untuk **kunci berbeda**, lalu isi `SECRETS_ENCRYPTION_KEY` (64 karakter hex) sebelum menyimpan Merchant. `SUPPORT_EMAIL` opsional; kosong berarti halaman menyatakan kontak belum dikonfigurasi, bukan memakai alamat fiktif.

```sh
docker compose up --build --detach --wait
```

Buka **http://localhost:8080**. Hanya Caddy yang mempublikasikan port. Lima service:

| Service | Peran | Pemeriksaan |
| --- | --- | --- |
| `caddy` | Satu origin, routing dan TLS | Health Compose melalui admin lokal Caddy |
| `web` | TanStack Start SSR, halaman/aset | `/health` (liveness web) |
| `api` | HTTP Go dan migrasi saat startup | `/api/health/live`, `/api/health/ready` |
| `worker` | Image Go yang sama, deadline persisten, polling HTTP ShopeePay/GoPay, refresh sesi, dan delivery webhook | Internal `:8080/health/live`, `:8080/health/ready` |
| `postgres` | PostgreSQL 18.6 | `pg_isready` |

`/api` dan seluruh turunannya menuju Go **tanpa menghapus prefix**. Endpoint API tidak dikenal menghasilkan JSON 404, bukan halaman frontend. Browser memakai URL relatif; SSR meneruskan cookie pemanggil ke `API_INTERNAL_URL=http://api:8080`. Web tidak diberi kredensial database. Halaman akun dan API tidak di-cache.

## Akun email dan pengiriman verifikasi

Navigasi memakai [shell sesuai konteks halaman](docs/navigation.md): marketing,
autentikasi/onboarding, Pengguna, Admin, dan checkout terpisah. CTA landing mengikuti
sesi server serta langkah verifikasi/penyiapan; sidebar Pengguna/Admin tetap hadir
di halaman turunan dengan panel navigasi mobile dan lokasi logout konsisten.

[Dashboard Pengguna](docs/user-dashboard.md) memprioritaskan saldo Kredit,
pembuatan pembayaran, dan lima transaksi terbaru. Riwayat Kredit terpusat di
`/kredit`; filter transaksi tetap terbawa saat kembali dari detail. Catatan
implementasi, cakupan uji terpilih, serta bukti sebelum/sesudah ada di dokumen itu.

Set `APP_ORIGIN` persis sesuai origin browser, termasuk skema dan port (`http://localhost:8080` pada demo). Pada produksi gunakan `https://domain-anda`: cookie otomatis `Secure`. Cookie selalu host-only, `HttpOnly`, `Path=/`, `SameSite=Lax`, maksimal 7 hari tanpa sliding expiry. Semua POST akun memerlukan header `Origin` yang cocok; header proxy/Host tidak menentukan origin tepercaya.

Isi `RESEND_API_KEY` dan `RESEND_FROM` dengan pengirim/domain yang sudah diverifikasi di Resend. API memiliki akses keluar untuk HTTPS Resend; database tetap di network internal. `RESEND_API_URL` biasanya kosong, memakai `https://api.resend.com/emails`; override hanya untuk transport yang dikendalikan operator/harness. Jangan menyalin fixture key ke deployment.

- `/mulai` → registrasi → `/verifikasi-email`. Password minimal 12 karakter, maksimal 1.024 byte, di-hash Argon2id (64 MiB, 3 pass, 4 lane, salt acak 16 byte; maksimal dua hashing bersamaan per proses). Email di-trim dan di-lowercase, **tanpa menghapus titik atau plus-tag**. Database membatasi satu metode login per email.
- Email berisi tautan `/verifikasi?token=…` berlaku 24 jam. Membuka GET tidak mengubah akun; tombol konfirmasi melakukan POST untuk menghindari konsumsi oleh scanner email. Hash SHA-256 token verifikasi/sesi saja yang disimpan. Jangan mencatat URL tautan lengkap di log/analytics; halaman verifikasi memakai `no-referrer`.
- Verifikasi, posting `registration_bonus` dengan sumber unik, dan saldo 1.000 berjalan dalam satu transaksi PostgreSQL. Retry token terpakai mengakui hasil lama, bukan memberi bonus lagi atau membuat sesi baru. Membuka tautan di browser berbeda memerlukan login sebelum onboarding.
- Kirim ulang memerlukan sesi akun terkait dan dibatasi satu penerbitan per menit secara persisten. Tautan lama mempertahankan expiry aslinya; dua tautan valid tidak menggandakan bonus. Invalid/expired link menyediakan jalur masuk dan kirim ulang.
- **Tanpa konfigurasi email, pengiriman tidak dipalsukan berhasil.** Registrasi tetap menyimpan akun dan sesi, lalu melaporkan `email_send_failed` (503). Setelah konfigurasi diperbaiki, masuk dan kirim ulang. Error/timeout setelah commit dapat dipulihkan lewat login atau retry verifikasi. Pengiriman sinkron; tidak ada outbox yang menyimpan kredensial token mentah.
- Sesudah verifikasi, `/onboarding` menampilkan form Merchant pertama. Penanda onboarding persisten ditetapkan atomik bersama Merchant dan Koneksi provider. Go menolak dashboard/pembuatan pembayaran langsung bila verifikasi/onboarding belum selesai.
- Logout mencabut sesi yang disajikan saja; sesi browser lain tidak ikut dicabut. Pembekuan akses diperiksa pada **setiap** autentikasi sesi dan terpisah dari blokir transaksi. Admin dapat menerapkan/membuka pembatasan melalui `/admin/pengguna`; freeze mencabut seluruh sesi secara permanen. Lihat [pembatasan akun](docs/account-restrictions.md).

Lihat [OpenAPI](docs/openapi.yaml) untuk kontrak akun dan saldo/100 posting ledger terbaru. Pengujian memakai HTTP fixture kontrak Resend; ini **bukan bukti pengiriman live**. Belum ada pengiriman live yang dijalankan oleh agen. Deployment tetap memerlukan verifikasi domain/pengirim, uji inbox nyata, TLS, kebijakan anti-abuse/rate limit operasional, dan kredensial operator.

## Login Google

Isi `GOOGLE_CLIENT_ID` dan `GOOGLE_CLIENT_SECRET` dari OAuth client **Web application** milik operator. Daftarkan redirect URI persis `APP_ORIGIN` + `/api/v1/auth/google/callback`. Tombol tersedia di `/mulai` dan `/masuk`; kredensial kosong melaporkan Google belum dikonfigurasi, bukan berpura-pura berhasil. Secret hanya diberikan kepada API. Jika dikonfigurasi, startup memerlukan discovery Google; API membutuhkan egress HTTPS untuk discovery/token/JWKS.

Authorization-code flow memakai state persisten sekali pakai (10 menit), cookie browser `HttpOnly; SameSite=Lax`, PKCE S256, nonce, dan verifikasi ID token RS256/issuer/audience/expiry/iat di server. Email Google harus benar-benar terverifikasi; jika belum, tidak dibuat akun/sesi/bonus. Email/subject unik dan satu transaksi akun/bonus/sesi mencegah duplikasi. Password dan Google tidak ditautkan atau digabung; konflik metode memberi pesan yang jelas. Sesi/logout, freeze, kepemilikan, dan onboarding memakai aturan akun yang sama. Callback/replay invalid memerlukan flow baru, bukan pengulangan kode lama.

[Konfigurasi dan bukti Google](docs/google-login.md) memisahkan fixture bertanda tangan dari uji live. **Uji manual pengguna pada 2026-11-14 berhasil** untuk login Google → onboarding dan penolakan registrasi password dengan email akun Google yang sama. Skenario live lain serta deployment produksi belum diklaim tervalidasi. Override issuer hanya untuk harness terkontrol dan tidak diteruskan Compose produksi. Jangan merekam query callback, cookie, atau token pada log/analytics/capture.

## Akun dan pemulihan password

- `/akun` membaca email/metode login aktual dari `/api/v1/auth/me` dengan sesi pemilik, tanpa cache, termasuk sebelum verifikasi/onboarding. Hanya akun password melihat pengelolaan password. Akun Google diarahkan mengelola keamanan melalui Google; tidak ada penambahan metode password.
- `/masuk` → **Lupa password?** → `/lupa-password` menerima email tanpa memerlukan sesi. Akun password menerima tautan Resend `/reset-password?token=…`, berlaku **1 jam**, sekali pakai. Membuka GET tidak mengubah password; pengguna mengisi password baru dan melakukan POST. Kebijakan password/Argon2id sama dengan registrasi. Halaman token memakai `no-store`, `no-referrer`, dan `noindex`; jangan catat URL/token mentah ke log/analytics/capture.
- Hanya SHA-256 token yang dipersistenkan. Password baru, pencabutan **semua** sesi lama, dan invalidasi seluruh tautan reset akun yang belum terpakai commit atomik. Dua request token sama hanya satu yang berhasil; invalid/expired/terpakai konsisten `reset_invalid` (400) dengan instruksi meminta tautan baru. Login serentak memeriksa ulang hash di bawah account lock sehingga password lama tidak menerbitkan sesi yang hidup setelah reset.
- Reset tidak membuat sesi, memverifikasi email, memberi bonus, melengkapi onboarding, atau membuka freeze. Masuk ulang dengan password baru; token reset tidak dapat membaca Akun/dashboard. Sesi browser akun lain tidak ikut dicabut.
- Penerbitan tautan dibatasi satu per menit per akun, persisten termasuk ketika pengiriman gagal. `email_send_failed` (503) bukan sukses palsu; password/sesi belum berubah. Perbaiki konfigurasi Resend lalu minta tautan baru setelah satu menit. Tidak ada outbox token plaintext. Email tidak dikenal mendapat acknowledgement generik tanpa membuat akun/email; Google mendapat `login_method_mismatch` (409). Pesan metode/rate-limit tetap dapat mengungkap jenis/keberadaan akun sebagaimana kontrak login; pembatasan anti-abuse per-IP/global dan pemantauan deployment tetap diperlukan.
- Bukti pengujian menggunakan transport HTTP Resend terkontrol, bukan inbox nyata. **Pengiriman reset live belum diuji oleh agen.** Konfigurasi memakai `RESEND_*` dan `APP_ORIGIN` yang sama dengan verifikasi; sebelum produksi operator perlu menguji inbox dan domain pengirim nyata melalui HTTPS.

## Admin: login dan pemulihan TOTP

1. Isi `ADMIN_TOKEN` dengan hasil generator **tersendiri** (`openssl rand -hex 32`), serta `SECRETS_ENCRYPTION_KEY` yang persisten. Token hanya diberikan kepada proses Go API, bukan SSR/web. Kedua faktor wajib; token kosong atau TOTP belum diinisialisasi tidak membuka dashboard.
2. Jalankan CLI melalui akses server tepercaya (jangan dari job yang merekam stdout):

   ```sh
   docker compose exec -T api /notipay admin-totp-init
   ```

   CLI menghasilkan URI `otpauth://…` setelah commit. Impor URI itu langsung ke aplikasi authenticator tepercaya (SHA1, 6 digit, periode 30 detik); jangan masukkan ke situs QR publik, log, tiket, atau analytics. URI adalah rahasia perangkat, bukan respons API. Inisialisasi ulang ditolak agar konfigurasi lama tidak tertimpa tanpa sadar.
3. Buka `/admin/masuk`, kirim token dan kode TOTP sekali untuk membuat sesi. `/admin` menampilkan autentikasi, expiry absolut, generasi, dan 100 audit terbaru, serta tautan konfigurasi Merchant Atlas.

Cookie `atlas_admin_session` terpisah dari `atlas_session`, host-only, `HttpOnly`, `SameSite=Lax`, `Secure` pada HTTPS. Sesi opaque acak 256 bit hanya disimpan sebagai SHA-256, berlaku **maksimal satu jam tanpa sliding expiry**; backend memeriksa waktu/generasi pada setiap pembacaan. Fingerprint SHA-256 token environment mengikat sesi ke token proses; token plaintext tetap berasal dari environment. Token tidak dikirim ulang pada pembacaan dashboard/logout, tidak disimpan di localStorage, dan bukan credential Bearer untuk endpoint Admin. Credential Pengguna tidak diterima sebagai sesi Admin, termasuk bila nama cookie diganti.

TOTP menerima toleransi satu langkah waktu di kedua sisi; sinkronkan jam server/perangkat. Counter yang telah diterima tidak dapat dipakai kembali. Setelah lima kegagalan TOTP **dengan token environment valid**, login ditahan satu menit secara global/persisten lintas proses. Token salah tidak menghabiskan budget TOTP sehingga pemanggil tanpa faktor pertama tidak dapat mengunci Admin. Ini bukan pengganti pembatasan per-IP/edge untuk penyalahgunaan token salah dan pemantauan; lindungi permukaan Admin di deployment. POST login/logout memerlukan origin yang persis sama, termasuk penolakan `Sec-Fetch-Site: cross-site`.

Jika perangkat hilang, jalankan melalui akses server:

```sh
docker compose exec -T api /notipay admin-totp-reset
```

Reset mengganti secret terenkripsi dan generasi, menghapus **seluruh sesi Admin**, mengosongkan counter/throttle, serta menulis audit dalam satu transaksi. API lain tidak memakai cache autentikasi lokal dan menolak sesi lama setelah commit, termasuk login bersamaan dengan faktor lama. Enroll URI baru lalu masuk kembali. Jika output CLI hilang/gagal ditulis setelah commit, jangan menganggap perubahan dibatalkan: ulangi **reset**, bukan init, untuk memperoleh secret baru. Reset tanpa inisialisasi awal ditolak. Kegagalan database/audit sebelum commit membatalkan seluruh perubahan.

Audit reusable menyimpan actor, tindakan, waktu, sasaran, alasan, dan hasil; alasan CLI berupa deskripsi tetap tanpa input bebas yang dapat menyisipkan secret. Kunci AES-256-GCM dari environment mengenkripsi TOTP di PostgreSQL dengan nonce acak dan AAD khusus. Simpan key bersama strategi backup; mengganti key saja membuat secret lama tidak terbaca. **Rotasi token login bukan reset TOTP:** ganti `ADMIN_TOKEN` lalu `docker compose up -d --force-recreate api` (muat ulang seluruh proses API bila ada beberapa); restart biasa tidak memuat perubahan environment Compose. Tidak ada akun Admin tambahan atau login alternatif. Jangan merekam body login, cookie, URI enrollment, token, atau secret ke log/capture. Bukti otomatis memakai credential disposable, bukan login Admin produksi.

### Pengaturan global (tiket 24)

Dashboard Admin → **Pengaturan global** (`/admin/pengaturan`) mengubah tarif dan
durasi pembayaran berikutnya. Default 0,5% dan 900 detik; tarif nol diperbolehkan
tanpa biaya minimum. Decimal divalidasi tepat sebelum disimpan, setiap perubahan
berversi dan diaudit atomik. Formulir lama tidak dapat menimpa versi terbaru.
Landing membaca tarif dari sumber persisten yang sama; pembayaran lama/retry
mempertahankan snapshot biaya, QRIS, dan deadline. Jendela pengecekan tetap dua
menit. Lihat [kontrak dan batas nilai](docs/global-settings.md).

### Ringkasan dan operasional Admin (tiket 26)

`/admin` merangkum Pengguna, pembayaran pelanggan, pembelian Kredit, posting biaya,
pemberian/bonus/penyesuaian dan masalah operasional dari PostgreSQL. Telusuri
`/admin/transaksi` → snapshot/bukti/ledger/event, `/admin/operasional` → koneksi,
upaya/keberhasilan terakhir, job dan hasil batch, serta `/admin/audit` → audit
terpadu berhalaman. Tidak ada token mentah atau mutasi status final lewat diagnostik.
Run webhook gagal setelah deadline diringkas dalam inbox Pengguna per Merchant
dan jam deadline, dengan hitungan serta tautan kegagalan tanpa duplikasi tick.
Lihat [kontrak, sumber diagnostik dan semantik job](docs/admin-operations.md).

### Retensi operasional (tiket 27)

Worker membersihkan log upaya webhook 30 hari, notifikasi 90 hari, dan diagnostik
provider 7 hari melalui batch persisten maksimal 100 row. Run aktif dilindungi;
transaksi, ledger/penyesuaian, bukti minimum, idempotensi, konsumsi provider, dan
body event tidak ikut dihapus. Inbox/riwayat menjelaskan data yang dibersihkan;
replay event lama tetap tersedia. Jadwal/hasil dapat diperiksa melalui
`retention_jobs` atau API pekerjaan Admin. Lihat [kebijakan dan operasi](docs/retention.md).

## Merchant pertama dan dashboard

- Form memerlukan nama, kode tetap (1–64 huruf/angka ASCII, minus, underscore), teks QRIS statis asli, koneksi ShopeePay atau GoPay, rentang Kode unik (default 0–999 inklusif), serta WhatsApp valid. Alur utama **Hubungkan akun** memakai nomor/OTP dan pilihan merchant/outlet untuk kedua provider; GoPay tidak memerlukan access token manual. Token ShopeePay lama tetap opsi transisi tanpa kemampuan refresh sesi induk. Rentang menerima integer 0–9223372036854775807; API baca mengirim string desimal agar tidak dibulatkan JavaScript. Filter outlet dan URL webhook opsional. Nomor kontak lokal `08…` dinormalisasi menjadi `+628…`; nomor internasional memiliki 8–15 digit. URL harus HTTP/HTTPS tanpa kredensial atau fragmen.
- Validasi QRIS berjalan lokal: parser TLV, nested template, tag wajib/duplikasi, CRC16-CCITT asli, IDR/Indonesia, dan tipe statis `01=11`. Error menunjuk field dan perbaikan; payload rusak/dinamis tidak disimpan. Form onboarding dan Merchant menerima teks atau [gambar QRIS](#gambar-qris-tiket-12); konversi dan gambar pembayaran tersedia pada payment link. Validasi struktural **bukan** verifikasi kepemilikan atau status aktif QRIS.
- Merchant dan Koneksi provider adalah record berbeda. Foreign key kepemilikan mencegah Merchant Pengguna menggunakan koneksi akun lain. Kode unik per akun, tidak berubah dan tetap dicadangkan saat diarsipkan. Dashboard → **Kelola Merchant** (`/merchant`) mendukung tambah, ubah, dan arsip. Merchant baru dapat memilih koneksi sendiri yang sudah ada atau menghubungkan akun terlebih dahulu. Koneksi akun lain dan Merchant Atlas tidak tersedia.
- Satu transaksi PostgreSQL menyimpan Merchant, koneksi `untested` (belum diuji), dan penanda onboarding permanen. Tidak ada HTTP Shopee, webhook, atau pembayaran percobaan pada jalur ini. Simpan bersamaan hanya membuat satu Merchant; retry berikutnya mengembalikan `onboarding_complete` (409). Bila respons terputus, muat ulang atau baca `/api/v1/auth/me`; UI menuju dashboard jika commit sudah berhasil.
- Draf onboarding hanya ada pada form di browser saat ini. Browser lain sebelum selesai melihat form kosong. Setelah selesai, semua sesi mengikuti penanda persisten; token ditolak atau Merchant diarsipkan tidak mengunci dashboard lagi. Dashboard memuat Merchant, saldo, sampai 100 posting Kredit dan 50 pembayaran terbaru melalui API Go, tanpa polling provider. Rotasi secret dan delivery tersedia pada [webhook](docs/webhooks.md).
- `GET /api/v1/dashboard/merchants[/{id}]` dan `/api/v1/provider-connections[/{id}]` memerlukan sesi terverifikasi, tidak dibekukan, dan hanya menampilkan record milik sesi (maksimal 100 per halaman daftar; lanjutkan dengan `?after=ID_terakhir` selama halaman penuh). Urutan stabil `(created_at,id)`; cursor akun lain/tidak ada menghasilkan halaman kosong. Halaman pengelolaan dan pilihan Merchant pembuatan pembayaran memuat seluruh halaman agar arsip lama tidak menyembunyikan konfigurasi berikutnya. Record milik orang lain memakai 404 yang sama dengan record tidak ada. Token dan secret selalu `********`, termasuk respons pembuatan; ledger juga selalu mengikuti pemilik sesi. Ini endpoint dashboard, bukan endpoint API key integrasi.
- Token dan secret webhook acak dari sistem disimpan sebagai envelope versi 1 **AES-256-GCM**: nonce acak, authenticated data terikat pemilik/record/tujuan, kunci 32 byte dari `SECRETS_ENCRYPTION_KEY`. Kunci kosong menolak penyimpanan dengan `secrets_unconfigured` (503), **bukan** fallback plaintext; key salah format menolak startup. API dan worker mendapat key yang sama; web tidak mendapat key. Simpan key secara aman bersama strategi backup database. Jangan mengganti/menghilangkan key saat data sudah ada; re-enkripsi/key rotation operasional belum disediakan.

### Beberapa Merchant dan koneksi bersama (tiket 11)

- `/koneksi` menampilkan satu kartu per koneksi, kode Merchant yang berbagi koneksi (termasuk arsip), kondisi feed/sesi, diagnostik tersanitasi, dan **Hubungkan ulang**. Membuka halaman atau menyimpan konfigurasi Merchant **tidak memanggil provider**; memilih autentikasi/OTP/scope memanggil HTTP provider. Polling feed hanya saat ada pembayaran aktif, satu pekerjaan per koneksi; Total pembayaran aktif unik lintas Merchant meskipun filter outlet berbeda.
- Filter kosong menerima semua outlet yang terbaca, termasuk record tanpa nama outlet. Filter terisi hanya menerima nama outlet tepat, case-sensitive; substring dan record tanpa nama tidak cocok. Filter bukan bukti kepemilikan QRIS.
- Nama, WhatsApp, rentang Kode unik, dan URL webhook dapat diubah. Transaksi lama mempertahankan snapshot. QRIS, koneksi, dan filter outlet tidak dapat diganti selama masih ada pembayaran `pending`/`verifying`, termasuk ketika Merchant diarsipkan. Penguncian owner yang sama dengan pembuatan pembayaran menutup race snapshot-versus-edit. Sesudah final, pindah sumber melalui pilihan koneksi milik sendiri yang terpisah. Status konfigurasi siap bukan jaminan saldo atau kelayakan akun; semuanya diperiksa kembali saat membuat pembayaran.
- Rotasi token membutuhkan pernyataan **akun provider yang sama** (UI: ketik `AKUN SAMA`; HTTP: `same_account_confirmed: true`). **Ini pernyataan pengguna, bukan verifikasi identitas permanen provider**; adapter tidak mempunyai bukti itu menurut ADR 0001. Token akun berbeda bukan rotasi yang sah dan memerlukan koneksi baru. Risiko pengguna memberikan pernyataan salah tidak dapat dideteksi otomatis dengan kontrak saat ini.
- Rotasi mempertahankan ID koneksi dan seluruh konsumsi ID provider, mengenkripsi token baru, menaikkan versi/fence, membatalkan hak hasil HTTP lama, dan membuka percobaan aktif kembali tanpa backoff lama. Status menjadi `untested`; waktu/hasil akses sebelumnya dipertahankan sebagai riwayat, **bukan** bukti token baru berhasil. Keberhasilan akses nyata berikutnya baru menentukan `healthy`. Tidak ada polling koneksi idle hanya untuk mengecek token. [Insiden dan notifikasi](docs/notifications.md) tetap terbuka sampai akses nyata berhasil.
- Arsip idempoten menolak pembayaran baru, bukan menghapus Merchant, mereset onboarding, atau membatalkan pekerjaan aktif. Kode historis tidak didaur ulang. Dashboard dan riwayat tetap dapat dibuka setelah Merchant terakhir diarsipkan. Arsip tidak menghentikan delivery webhook aktif.
- HTTP mutasi sesi: `POST /api/v1/dashboard/merchants`, `PATCH /api/v1/dashboard/merchants/{id}`, `POST /api/v1/dashboard/merchants/{id}/archive`, `POST /api/v1/provider-connections/{id}/token`; semua memerlukan Origin tepat, verifikasi, onboarding, dan akses tidak dibekukan. Bukan endpoint pengelolaan kredensial melalui API key integrasi. Setelah respons simpan tidak pasti, muat ulang daftar sebelum mencoba membuat Merchant lagi; kode unik mencegah duplikasi intent dengan kode yang sama.
- Bukti otomatis: `go test -race ./tests -run '^TestMerchantManagement' -count=1` menggunakan HTTP/PostgreSQL dan worker produksi/provider sintetis untuk sharing, isolasi, collision lintas Merchant, filter tepat, race edit/create, snapshot, verifying, arsip, rotasi/retry, ID terpakai, dan hasil in-flight lama. `node web/scripts/test-stack.mjs tests/merchant.spec.ts` menguji form manajemen, penyamaran, penguncian field, rotasi dan arsip melalui Caddy sebelum/sesudah restart. Ini bukan uji token atau pembayaran Shopee live.

### Gambar QRIS (tiket 12)

- Pilih **Gambar QRIS** pada onboarding atau form tambah/ubah Merchant. PNG/JPEG saja, maksimal **5 MiB (5.242.880 byte)**, sisi maksimal **8.192 piksel**, dan total maksimal **16.000.000 piksel**. HEIC, WebP, GIF, SVG, dan PDF tidak didukung: ekspor sebagai PNG/JPEG statis. Gunakan gambar tajam dengan seluruh QR dan tepi putih; jika tidak terbaca, pilih gambar lain atau tempel payload asli.
- Dekode memakai ZXing WASM di Web Worker browser, bukan layanan eksternal atau `BarcodeDetector` khusus browser. Worker dan WASM disajikan dari origin aplikasi; tidak memerlukan CDN atau request Shopee. Pekerjaan dibatasi 15 detik, dapat dibatalkan dengan kembali ke teks/memilih gambar lain, dan dihentikan saat form ditutup. Header dimensi diperiksa sebelum decoding raster agar gambar terkompresi kecil tidak melewati batas piksel.
- Hasil satu QR mengisi **QRIS statis (teks)** untuk diperiksa/dikoreksi. Bila ada beberapa payload berbeda, tidak dipilih otomatis: pilih kandidat secara eksplisit, periksa teksnya, lalu gunakan kandidat; atau potong gambar menjadi satu QR. QR berulang dengan payload sama bukan konfigurasi berbeda. Pembaca hanya dapat menawarkan QR yang berhasil terbaca, bukan menjamin semua simbol rusak/tersembunyi ditemukan.
- Hasil dekode bukan bukti validitas atau kepemilikan. Penyimpanan tetap mengirim **JSON `qris_payload` yang sama dengan teks** ke endpoint onboarding/tambah/ubah Merchant; parser Go yang sama memeriksa TLV/CRC/statis/Indonesia/IDR dan penguncian transaksi aktif. QR biasa/non-QRIS, CRC rusak, dan QRIS dinamis menghasilkan error field dari server; koreksi teks atau pilih gambar baru.
- Saat membaca, error gambar, atau kandidat belum dikonfirmasi, simpan dinonaktifkan agar payload lama tidak tersimpan tanpa sengaja. **Gunakan teks** membatalkan pembacaan/pilihan dan mempertahankan draf teks; mengedit teks juga membatalkan hasil tertunda. Kegagalan decoding tidak mengubah payload draf atau konfigurasi tersimpan. Tidak ada penyimpanan gambar, object storage, localStorage, atau migrasi database tambahan; hanya payload tervalidasi yang persisten. Batalkan form bila tidak ingin menerapkan perubahan.
- Fixture non-payable dan generatornya ada di `web/tests/fixtures/qris/`. `node web/scripts/test-stack.mjs tests/qris-image.spec.ts` menguji upload PNG/JPEG, pemilihan ambigu, koreksi/validasi backend, kesetaraan teks, batas input, pembatalan, serta form onboarding/merchant di desktop dan emulasi mobile Chromium. Emulasi bukan bukti Safari/iPhone/perangkat fisik atau penerimaan pembayaran provider.

### API key dan akses baca integrasi (tiket 13)

- Dashboard → **API key** (`/api-key`) membuat beberapa key bernama (1–100 karakter). Nilai utuh hanya ada pada respons pembuatan dan tampilan sementara untuk disalin; tidak disimpan di browser storage, URL, atau loader SSR. Tutup tampilan atau reload menghilangkan secret. Simpan di secret manager server Anda, bukan aplikasi publik/browser. Jangan merekam respons pembuatan, clipboard, atau header Authorization ke log/analytics.
- PostgreSQL menyimpan identitas, nama, prefix tersamar, waktu UTC dibuat/dicabut, dan **SHA-256 verifier** dari secret acak 256-bit; bukan secret mentah atau ciphertext yang dapat dibaca ulang. Daftar/detail/cabut tidak pernah mengembalikan secret. Semua key satu akun memiliki akses yang sama tanpa permission granular; bukan akses Admin atau pengelolaan token provider.
- `GET /api/v1/merchants` dan `GET /api/v1/credit-balance` khusus `Authorization: Bearer <API_KEY>`. Cookie sesi Pengguna/Admin, token sesi sebagai bearer, dan key pada query tidak diterima. Endpoint dashboard Merchant dipindah ke `/api/v1/dashboard/merchants[/{id}]`; key integrasi tidak dapat dipakai sebagai sesi dashboard. Kontrak lengkap ada di [OpenAPI](docs/openapi.yaml).
- Daftar Merchant mengembalikan hanya `id`, `code`, `name`, `configuration_ready`, dan `unready_reason` (`""`, `archived`, `credentials_rejected`), maksimal 100 per halaman dengan `?after=ID_terakhir`. Semua key akun melihat Merchant akun itu saja, termasuk arsip. Readiness adalah kesiapan **konfigurasi**, bukan verifikasi QRIS atau jaminan kelayakan pembayaran; biaya sesuai nominal, saldo, dan blokir diperiksa lagi saat pembuatan. Respons saldo hanya `{ "data": { "balance": -125 } }`, integer Kredit bertanda termasuk nol/negatif, tanpa ledger privat.
- Autentikasi membaca pencabutan dan pembekuan terkini pada setiap request; guard verifikasi email dan onboarding sama dengan dashboard. Blokir transaksi tidak menghentikan operasi baca. Tidak ada HTTP provider pada operasi baca. Credential invalid/dicabut memakai `unauthenticated` (401); guard akun memakai `email_unverified`, `onboarding_incomplete`, atau `account_frozen` (403), dengan error JSON dan request identifier bersama.
- Pengelolaan sesi: `GET/POST /api/v1/dashboard/api-keys`, `GET /api/v1/dashboard/api-keys/{id}`, dan `POST /api/v1/dashboard/api-keys/{id}/revoke` dengan JSON `{}` serta Origin tepat untuk mutasi. Daftar berpaginasi sama, mencakup key dicabut. Pencabutan idempoten mempertahankan identitas/waktu pencabutan dan berlaku pada request autentikasi berikutnya, bukan membatalkan request yang sudah berjalan. ID asing/tidak ada menghasilkan `not_found` (404) yang sama.
- Bila respons pembuatan hilang, **jangan retry otomatis**: muat ulang daftar, cabut key yang belum pasti, lalu buat key baru. Secret tidak dapat dipulihkan. Semua respons `no-store`. Gunakan HTTPS di produksi; contoh berikut memakai environment server-side, bukan parameter URL:

```sh
curl --fail-with-body -H "Authorization: Bearer $ATLAS_API_KEY" https://atlas.example/api/v1/merchants
curl --fail-with-body -H "Authorization: Bearer $ATLAS_API_KEY" https://atlas.example/api/v1/credit-balance
```

- Bukti otomatis: `go test -race ./tests -run '^TestAPIKey' -count=1` dan `node web/scripts/test-stack.mjs tests/api-key.spec.ts` menguji beberapa key, isolasi akun, guard, beda jenis credential, nilai negatif, tidak ada readback, restart, salin sekali, dan pencabutan.

### API pembayaran dua mode (tiket 14)

- `POST /api/v1/transactions` dengan Bearer API key dan `Idempotency-Key` menerima `order_id` unik, `merchant_code`, `amount` integer, dan mode `payment_page` (callback wajib) atau `qris_payload` (callback opsional). Respons datar memuat `transaction_id`, `gross_amount` string total termasuk Kode unik, `qr_string`, `redirect_url`, dan ekstensi `atlas`. Kedua mode memakai domain pembuatan dashboard tanpa hold Kredit atau HTTP provider. GET detail atau `/api/v1/orders/{order_id}/status` membaca hasil lokal terbaru.
- Scope idempotensi akun/operasi, bukan API key; retry lintas key, dashboard, dan request bersamaan menghasilkan pembayaran sama dengan snapshot asli dan status terbaru. Kegagalan validasi/rollback tidak mengikat key. Referensi tidak unik dan metadata privat maksimal 4 KiB; lihat [panduan integrasi, retry, dan error](docs/payment-api.md) serta [OpenAPI](docs/openapi.yaml).
- Halaman publik menampilkan hasil final lima detik sebelum kembali ke callback, dengan tautan **Kembali sekarang**. Pending/verifying tidak redirect; tanpa callback hasil tetap terlihat. Query `transaction_id`/`status` di-encode dan hanya petunjuk tampilan, **bukan bukti pembayaran**; aplikasi integrator wajib memverifikasi melalui API terautentikasi atau webhook bertanda tangan saat tersedia.

### Pencarian dan riwayat transaksi (tiket 15)

- Dashboard → **Riwayat transaksi** (`/transaksi`) menyediakan filter tepat kode Merchant, status, waktu dibuat (input WIB), ID transaksi dan Reference ID. Referensi boleh dipakai beberapa percobaan; semua filter digabungkan. Loading, kosong, error/retry, filter aktif dan navigasi halaman ditampilkan terpisah.
- `GET /api/v1/transactions` (Bearer) dan `GET /api/v1/dashboard/transactions` (sesi) memakai query backend yang sama: `merchant_code`, `status`, `id`, `reference_id`, `created_from` inklusif, `created_before` eksklusif, `limit` 1–100 (default 50), dan `cursor`. Filter waktu memakai RFC 3339 berzona. Integrasi mengirim `items`/`next_cursor` datar; dashboard tetap `data.items`/`data.next_cursor`. Cursor kosong berarti akhir. Lihat [kontrak pencarian](docs/payment-api.md#search-payment-history).
- Urutan terbaru `(created_at,id)` dengan keyset dan index historis tidak menggeser halaman berikutnya saat ada transaksi baru. Cursor terikat filter dan anchor milik pemanggil, bertahan setelah restart; jangan diubah/dibuat sendiri. Status tetap dapat berubah, bukan snapshot beku. Tidak memuat seluruh riwayat ke memori atau menghubungi provider.

### Webhook bertanda tangan (tiket 16)

- Kelola Merchant → **Buat / rotasi secret webhook** menampilkan secret baru sekali; konfigurasi biasa tetap menyamarkan secret. Gunakan URL HTTP/HTTPS publik; worker menolak tujuan privat dan tidak mengikuti redirect.
- Event pending/verifying/success/expired disimpan immutable bersama commit domain. URL tersedia saat event dibuat menghasilkan run otomatis satu jam, upaya segera lalu jeda 10/20/40/80/... detik, timeout maksimal 10 detik dan dibatasi sisa jendela. Tanpa URL tetap ada event tanpa run, bukan backfill saat URL ditambah.
- Worker delivery persisten terpisah dari posting pembayaran/Kredit. Setiap upaya memakai URL/secret terbaru dan timestamp/signature baru atas event ID/body yang sama. Riwayat event/run/attempt tampil di detail transaksi, termasuk status HTTP dan outcome tersanitasi.
- Ikuti [panduan verifikasi body mentah dan HMAC](docs/webhooks.md): timestamp lima menit, constant-time compare, deduplikasi event ID, status version monoton. Tidak ada jaminan exactly-once atau urutan kedatangan. Ringkasan kegagalan tetap tiket 26.
- Detail mempertahankan Merchant, nominal, tarif/biaya, mode, referensi dan deadline asli. Bukti provider ditampilkan hanya bila dikaitkan dan terotorisasi; error baca tidak dianggap bukti kosong. Salin link/payload tidak membuat transaksi atau memperpanjang waktu. Blokir transaksi, saldo negatif dan arsip Merchant tidak menutup riwayat; autentikasi/freeze tetap berlaku. Data privat tetap tidak masuk halaman Pembayar.
- Bukti otomatis: `go test -race ./tests -run '^TestPaymentHistory' -count=1` dan `node web/scripts/test-stack.mjs payment-history.spec.ts` mencakup filter, pagination/insert/restart, referensi duplikat, isolasi akun/cursor, snapshot, pencarian/detail/copy dan tampilan mobile.

### Pemulihan webhook (tiket 17)

- Detail transaksi → **Riwayat webhook** → **Perbaiki konfigurasi webhook** untuk mengubah URL/merotasi secret di Kelola Merchant. Upaya baru memakai konfigurasi terbaru; request yang sudah terkirim tidak dapat ditarik kembali. Perubahan konfigurasi tidak backfill event lama atau memperpanjang deadline.
- **Kirim ulang event** membuat run manual satu jam memakai event ID/body/waktu kejadian/status snapshot asli, termasuk event lama tanpa URL. Konfigurasi belum lengkap tetap boleh diantrekan dalam jendela yang sama. Run aktif otomatis/manual dipakai bersama, bukan diduplikasi; riwayat membedakan asal run dan hasil upaya.
- `POST /api/v1/dashboard/transactions/{id}/events/{eventId}/replay` memerlukan sesi pemilik, Origin tepat dan `Idempotency-Key`. Key tetap terikat setelah selesai/kedaluwarsa/restart; key berbeda juga tidak menumpuk run aktif. UI mempertahankan key saat respons tidak pasti. Replay tidak mengubah status/biaya/Kredit/deduplikasi provider. Lihat [panduan pemulihan](docs/webhooks.md#pemulihan-dan-kirim-ulang-manual) untuk kontrak serta perilaku setelah reload.
- Migrasi `015_webhook_recovery.sql` menyimpan asal run dan intent replay. Bukti: `go test -race ./tests -run '^TestWebhook' -count=1` dan `node web/scripts/test-stack.mjs webhook.spec.ts` (perbaikan konfigurasi, receiver nyata, respons hilang, retry, restart, otorisasi, konkurensi, tidak ada efek finansial tambahan, Axe dan mobile/desktop). Receiver terkontrol bukan uji layanan pihak ketiga atau pembayaran Shopee live.

### Inbox dan insiden koneksi (tiket 18)

- Lonceng header dan `/notifikasi` menampilkan jumlah belum dibaca, daftar 20 item per halaman, filter belum dibaca, dan aksi tandai satu/semua dibaca. Polling setiap 30 detik hanya saat tab dashboard terlihat; kembali ke tab langsung memperbarui. Inbox memakai satu snapshot daftar/jumlah, tidak menghubungi provider atau mengirim email operasional.
- Penolakan kredensial terkonfirmasi memulai satu insiden/notifikasi. Tick berulang, token baru yang juga ditolak, dan gangguan sementara tidak menambah spam atau menutup insiden. Pemulihan diberitahukan sesudah akses nyata berhasil, bukan saat token disimpan. Dashboard/detail koneksi memakai insiden persisten yang sama dengan worker dan menautkan form perbaikan.
- Saldo melintasi dari tidak negatif ke negatif menulis satu notifikasi dalam commit posting biaya yang sama. Saldo tetap negatif dan sukses pembayaran pelanggan tidak membuat pesan individual. Pemicu pembelian/pemberian/pembatasan serta ringkasan webhook tetap tiket masing-masing.
- [Kontrak dan batas pengujian](docs/notifications.md), [OpenAPI](docs/openapi.yaml). Tautan hanya ke objek milik akun; arsip tetap dapat dibuka dan objek tidak tersedia dijelaskan. Bukti: `go test -race ./tests -run '^TestNotification|^TestSettlementConcurrentFees' -count=1` dan `node web/scripts/test-stack.mjs notification.spec.ts` sebelum/sesudah restart, termasuk polling terkontrol, read-all, isolasi, rollback, konkurensi, badge, pagination, dan pemulihan nyata melalui adapter sintetis—bukan uji Shopee live.

### Pembelian Kredit (tiket 19)

- Admin → **Konfigurasi Merchant Atlas** (`/admin/merchant-atlas`) mengatur satu Merchant/koneksi milik platform, QRIS, rentang kode, kontak bantuan, serta alasan audit. Token terenkripsi dan disamarkan; QRIS/koneksi/outlet dikunci saat ada transaksi aktif. Akun provider berbeda memerlukan koneksi baru setelah transaksi aktif selesai, bukan rotasi token.
- Dashboard → **Beli Kredit** (`/kredit`) menerima pokok Rp10.000–Rp5.000.000 dalam kelipatan Rp1.000, tanpa biaya Atlas. Saldo negatif/kosong dan blokir pembayaran biasa tidak menghalangi; freeze tetap berlaku. Merchant Atlas belum siap menonaktifkan pembelian, tanpa fallback ke Merchant Pengguna.
- Pembayaran memakai alokasi/QRIS/expiry/pencocokan yang sama. Pokok saja ditambahkan pada saldo pembeli dengan ledger dan notifikasi tepat sekali dalam commit sukses, bukan melalui browser/webhook. Halaman pembayaran memakai kontak bantuan Atlas dan polling status 10 detik. Riwayat pembelian, detail transaksi, ledger, serta inbox tetap persisten.
- [Kontrak, invariants, dan batas bukti](docs/credit-purchases.md), [OpenAPI](docs/openapi.yaml). Tes HTTP/PostgreSQL: `go test -race ./tests -run '^(TestAtlasMerchant|TestCreditPurchase)' -count=1`. Browser: `node web/scripts/test-stack.mjs credit-purchase.spec.ts`. Provider terkontrol bukan uji pembayaran Shopee live.

### Pemberian Kredit individual (tiket 20)

- Admin → **Pemberian Kredit** (`/admin/kredit`) mencari/memilih satu Pengguna, memeriksa identitas/saldo/riwayat, lalu mengisi jumlah integer positif dan alasan internal wajib. Judul/isi pesan opsional harus diisi berpasangan; keduanya kosong tidak menghasilkan notifikasi.
- Posting `admin_grant`, penambahan saldo bertanda, hasil persisten, audit, dan pesan inbox opsional commit atomik. Kredit pemberian sama kegunaannya dengan Kredit lain; saldo negatif ditambah, bukan direset. Alasan internal tidak dikirim otomatis dan pesan hanya teks biasa.
- Saldo pencarian/hasil/riwayat memakai string desimal pendamping (`balance_exact` / `balance_after_exact`) dan BigInt untuk tampilan browser yang tepat, termasuk akumulasi di atas batas safe-integer JavaScript. Field integer API yang sudah ada tetap kompatibel.
- Identitas operasi tetap pada retry/konkurensi/hasil tak pasti. Form mempertahankan key/input melewati reload dan membaca ulang hasil tersimpan; input dikunci sampai hasil dipastikan. **Pemberian baru** membuat operasi baru, bukan retry. Semua operasi khusus sesi Admin, dengan Origin tepat untuk mutasi.
- [Kontrak, pemulihan, dan batas bukti](docs/credit-grants.md), [OpenAPI](docs/openapi.yaml). Tes HTTP/PostgreSQL: `go test -race ./tests -run '^TestAdminCreditGrant' -count=1`; browser: `node web/scripts/test-stack.mjs tests/admin-credit-grant.spec.ts`.

### Pemberian Kredit massal (tiket 21)

- Admin → **Pemberian Kredit massal** (`/admin/kredit-massal`) memilih beberapa Pengguna atau seluruh akun terverifikasi saat tindakan dimulai. Daftar pilihan dideduplikasi; snapshot semua disiapkan worker per 100 record dengan identitas visibilitas PostgreSQL tetap, bukan timestamp browser.
- Worker produksi menyimpan progres dan hasil per penerima. Posting, hasil, audit penerima, serta pesan opsional commit bersama. Worker paralel memakai row lock/`SKIP LOCKED`; crash sebelum commit rollback, crash sesudahnya tidak mengulang sukses. Tidak membutuhkan Redis/broker.
- Dashboard menampilkan tahap snapshot, total, selesai, gagal, sisa, riwayat batch, dan hasil per 50 penerima. Kegagalan terisolasi dan diulang otomatis dengan backoff; **Lanjutkan penerima gagal** mempercepat retry sesudah masalah diperbaiki. Penerima sukses tidak diproses ulang.
- [Kontrak dan operasi batch](docs/credit-batches.md). Tes HTTP/PostgreSQL/worker: `go test -race ./tests -run '^TestAdminCreditBatch' -count=1`; browser: `node web/scripts/test-stack.mjs tests/zz-admin-credit-batch.spec.ts`. Full suite: `make test GO_TEST_TIMEOUT=60m`.

### Penyesuaian Kredit (tiket 22)

- Admin → **Penyesuaian Kredit** (`/admin/penyesuaian-kredit`) mencari pembelian expired, memeriksa snapshot/sumber historis, lalu mencatat pemeriksaan pembayaran dengan alasan dan referensi. Penerima menerima Nominal pokok melalui posting terpisah; transaksi asal tetap `expired`. ID bukti memakai deduplikasi yang sama dengan settlement otomatis.
- Koreksi pencatatan umum menambah atau mengurangi saldo bertanda tanpa mengubah posting lama. Saldo, ledger, bukti, hubungan penyelesaian, dan audit commit atomik; retry/input tersimpan dipulihkan menggunakan key yang sama.
- [Panduan pemeriksaan, kontrak, dan pemulihan](docs/credit-adjustments.md), [OpenAPI](docs/openapi.yaml). Tes: `go test -race ./tests -run '^TestCreditAdjustment' -count=1`; browser: `node web/scripts/test-stack.mjs credit-adjustment.spec.ts`. Fixture bukan verifikasi pembayaran Shopee live.

```sh
docker compose ps
curl http://localhost:8080/api/v1/public/settings
docker compose exec worker /notipay healthcheck
docker compose restart api worker web
docker compose down
```

`down` mempertahankan volume `postgres_data`, `caddy_data`, dan `caddy_config`. Jangan memakai `down --volumes` pada deployment yang datanya perlu disimpan. Untuk backup gunakan prosedur PostgreSQL yang sesuai; restart bukan backup.

### Blokir transaksi dan pembekuan akses akun (tiket 23)

- Admin → **Pengguna dan pembatasan akun** menampilkan detail Pengguna, alasan/hasil tindakan, dan riwayat. Blokir/buka blokir dan freeze/unfreeze terpisah; alasan internal wajib, hasil/audit/notifikasi atomik dan idempoten.
- Blokir menolak pembayaran biasa baru, tetapi login, riwayat, top-up, serta retry pembayaran tersimpan tetap tersedia. Freeze mencabut semua sesi dan menolak semua API key selama berlaku, termasuk retry; login/pembayaran/top-up baru ditolak. Unfreeze mengizinkan login baru dan key yang belum dicabut, bukan sesi lama.
- Saldo, riwayat, snapshot, halaman pembayaran publik, polling, settlement, expiry, dan webhook aktif tetap dipertahankan. Notifikasi freeze dapat dibaca setelah akses dibuka kembali. [Kontrak dan bukti pengujian](docs/account-restrictions.md); suite penuh `make test GO_TEST_TIMEOUT=90m`.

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

Worker menjalankan batch deadline PostgreSQL setiap detik (maksimal 100 per batch), dengan claim `FOR UPDATE SKIP LOCKED` dan seluruh efek dalam satu transaksi pendek. Restart mengejar deadline tersimpan tanpa memperpanjangnya. Kegagalan database membiarkan pekerjaan tetap dapat dicoba ulang; log tidak memuat error mentah/snapshot. Worker provider berbagi pekerjaan per koneksi dengan lease/fencing PostgreSQL, target interval 10 detik tersebar, dan konkurensi terbatas. Wiring produksi memakai dispatcher HTTP ShopeePay/GoPay dengan module refresh terpisah; fixture sintetis hanya dipasang harness tes. Satu diagnostik respons tersanitasi per koneksi dibersihkan setelah tujuh hari; bukti minimum/konsumsi pembayaran tetap disimpan. Tidak ada broker/Redis atau kebutuhan frontend tetap aktif. Lihat [rincian settlement dan pengujian](docs/payment-settlement.md).

## Payment link dan kedaluwarsa

- Dashboard → **Buat pembayaran** (`/transaksi/baru`) → pilih Merchant, Nominal pokok integer Rp1–Rp10 juta, dan deskripsi publik opsional. Backend memeriksa kesiapan, blokir/freeze, dan saldo terhadap biaya **half-up dari pokok saja**. Default tarif 0,5%, expiry 15 menit, pengecekan tambahan 2 menit. Tidak ada hold/pemotongan Kredit saat dibuat atau expired.
- Satu intent menggunakan `Idempotency-Key` stabil dalam scope akun/operasi. Klik ganda, respons hilang dan retry menghasilkan pembayaran sama dengan status terbaru. Key konflik menghasilkan 409; input gagal sebelum commit tidak mengikat key. Form menyimpan intent belum pasti di sessionStorage per akun/browser, mengunci input selama hasil belum diketahui, dan tetap memakai key yang sama setelah reload/retry. Data persisten bisnis tetap PostgreSQL; sessionStorage hanya sarana pemulihan request browser. Jika storage tidak tersedia, key tetap stabil selama form terbuka.
- Alokasi mencari celah Total pembayaran yang belum aktif pada **koneksi yang sama lintas Merchant**, bukan keunikan Kode unik. Lock koneksi dan primary key PostgreSQL menutup race. Rentang int64 besar tidak diekspansi; batas kanal diterapkan sebelum penjumlahan untuk mencegah overflow. Pemilihan deterministik tidak bergantung pada keberuntungan percobaan acak. Rentang habis/di luar kanal menghasilkan `amount_unavailable` (409) tanpa data parsial.
- Konverter TLV mengubah `01=12`, nominal `54`, dan CRC saja. Tag/nested template lain dipertahankan; hasil deterministik disimpan bersama tarif/biaya, kontak/nama Merchant, filter outlet dan deadline UTC. QRIS tidak mempunyai expiry/ID invoice resmi provider. PNG dari payload tersimpan memiliki quiet zone putih yang tidak terpengaruh tema.
- `/transaksi/{id}` membaca detail pemilik dan menyediakan salin link/payload asli; dashboard menyediakan 50 pembayaran terbaru agar hasil tetap dapat ditemukan setelah browser ditutup. `/pay/{token}` publik tanpa login menampilkan rincian, instruksi, kontak WhatsApp, QRIS dan countdown berbasis waktu server. Proyeksi publik terpisah dari snapshot privat: tidak memuat saldo, biaya, outlet filter, kredensial, atau metadata privat.
- Browser polling status lokal Atlas tiap 10 detik saat tab terlihat, dijeda saat tersembunyi, segera refresh saat kembali, berhenti pada hasil final. QRIS hanya tampil setelah sinkronisasi waktu server browser berhasil dan hilang saat tenggat meskipun respons terakhir masih pending. Kegagalan fetch mempertahankan status terakhir, bukan mengarang sukses/expired. URL pembayaran opaque adalah akses publik: jangan rekam token/link lengkap di analytics/log.
- Worker menyimpan `pending → verifying → expired` dengan versi 1/2/3. QRIS/public PNG berhenti dilayani tepat pada expiry meskipun worker terlambat; alokasi dilepas atomik pada final, bukan saat masuk verifying. Jika restart melewati kedua tenggat, kedua event tetap dicatat tanpa memperpanjang waktu. Expired final berarti **tidak terkonfirmasi**, bukan memastikan uang tidak masuk; QRIS lama masih mungkin menerima dana di provider.
- Migrasi `008_payments.sql` menyimpan snapshot/status, idempotensi, alokasi unik, event immutable, deadline jobs, pekerjaan koneksi dan delivery run webhook. `009_settlement.sql` menambah konsumsi identitas/bukti provider immutable, proyeksi detail dan notifikasi finansial; `010_provider_diagnostics.sql` memisahkan diagnostik sementara dari bukti permanen. Sukses, debit biaya/saldo, event/outbox dan pelepasan nominal commit atomik. Migrasi `014_webhooks.sql` menambah versi konfigurasi dan attempt delivery. Run otomatis hanya jika URL sudah ada saat event, deadline satu jam dari waktu event logis; tidak backfill otomatis.
- Detail pembayaran sukses menampilkan bukti provider privat, provenance serta presisi waktu. Halaman Pembayar menerima status terbaru tanpa menerima bukti privat. Biaya diposting sekali dengan sumber unik di ledger. Dua transaksi yang sudah diterima dapat membuat saldo negatif; keduanya tetap sukses dan riwayat tetap dapat dibaca. Transisi saldo menjadi negatif mencatat notifikasi atomik di inbox. Demo sintetis diberi label jelas dan bukan bukti integrasi Shopee.

Kontrak endpoint, error, dan field tersedia di [OpenAPI](docs/openapi.yaml). Tes memakai QRIS sintetis non-payable; Python `binascii.crc_hqx` dan parser independen memeriksa payload, bukan bukti penerimaan aplikasi pembayaran/provider nyata.

## Pengembangan dan pengujian

Verifikasi lintas fitur, pemetaan US 1–132, batas bukti live, dan profil kapasitas
1.000 transaksi tersedia di [laporan tiket 28](docs/integrated-verification.md).
`make test-capacity` menjalankan tiga profil terisolasi (1/10/100 koneksi);
ini opt-in dan tidak menghubungi Shopee/Google/Resend live.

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
- `make test-http`: seluruh tes Go dengan race detector; `GO_TEST_TIMEOUT` default 30 menit untuk paket integrasi yang memprovisikan container/binary terisolasi, dapat diubah saat memanggil Make. PostgreSQL 18 nyata, HTTP handler/binary produksi, clock dan HTTP Resend/Google terkontrol: identitas/bonus/sesi, reset expiry tepat satu jam/pemakaian tunggal/delapan request bersamaan/rollback atomik/semua sesi dicabut/race login password lama/freeze/Google/isolasi pemilik, klaim ID token bertanda tangan dan penolakannya, race login/konflik/bonus, validasi QRIS dan konfigurasi Merchant, rentang int64 tepat, rollback sesudah insert dua record, race delapan penyimpanan, kode arsip, kepemilikan konfigurasi/ledger, penyamaran rahasia, key kosong, larangan HTTP keluar saat simpan/baca konfigurasi, persistensi onboarding walau Merchant/koneksi berubah, serta outage. SQL hanya menyiapkan fixture, bukan jalur assertion persistensi; enkripsi dan hash token at-rest diperiksa lewat review kode, bukan assertion layout privat di seam HTTP.
- `make test-browser`: stack Compose terisolasi, Chromium melalui Caddy, email dan issuer Google fixture HTTP di proses harness terpisah (bukan service produksi), registrasi → verifikasi → onboarding → dashboard dari API, login Google → bonus/onboarding/dashboard, callback origin/error, browser kedua tanpa draf kemudian mengikuti penyelesaian, QRIS dinamis/error field, bonus/riwayat, logout, Akun aktual/password-versus-Google, lupa → reset → login ulang, penolakan cookie lama, invalid/expired/terpakai dan error penerbitan tautan, serta pengujian landing/aksesibilitas sebelumnya. Dilakukan ulang setelah restart kelima service dengan volume sama. Tahap terakhir mematikan database untuk membuktikan UI tidak mengarang tarif fallback. Volume tes dihapus hanya untuk project tes tersebut.
- Admin: tes HTTP/PostgreSQL dan CLI memeriksa vektor RFC 6238, faktor salah, replay/skew, expiry tepat satu jam, cookie/origin/isolasi credential, throttle persisten, reset/rollback/race login, restart, rotasi environment, dan pencabutan lintas dua proses API. Browser melalui Caddy memeriksa login/error, perlindungan SSR, keadaan sesi/audit, logout, dan replay cookie yang dicabut; dijalankan ulang setelah restart dengan enrollment CLI disposable.
- Payment link: 11 tes HTTP/PostgreSQL memakai clock terkontrol dan worker/executable produksi untuk half-up, no hold, race alokasi/intent, respons hilang, rollback/outbox, snapshot/isolasi pemilik, batas kanal/int64, deadline eksklusif/finalitas/reuse, dan restart. Python 3 diperlukan untuk parser/CRC QRIS independen. Browser memeriksa pembuatan/retry, halaman publik/PNG, aksesibilitas/mobile, clock browser salah, visibility/polling, fetch gagal pada expiry, serta pembayaran overdue yang diselesaikan worker tanpa browser. Fixture bukan QRIS payable atau bukti integrasi live.
- Settlement: `go test -race ./tests -run '^TestSettlement' -count=1` dan fixture adapter HTTP memeriksa pagination lengkap/berulang/tanpa progres/limit, pemilihan kandidat dan namespace ID string, biaya/saldo negatif/rollback notifikasi, lease takeover dan worker stale, lock database melewati deadline, expiry race, gangguan/backoff terpisah per koneksi, serta restart sebelum/sesudah commit. Browser melalui Caddy mengamati sukses otomatis, bukti sintetis privat dan satu biaya yang sama setelah reload; dijalankan ulang setelah restart stack. Binary worker fixture terpisah di `tests/fixtures/settlement-worker`, tidak masuk image produksi.
- ShopeePay: `make test-provider` menjalankan probe offline dan adapter HTTP nyata terhadap fixture, termasuk capture asli 10+10+4+terminal dengan cursor identik. `go test -race ./tests -run '^TestShopee' -count=1` memeriksa settlement/biaya/status Pembayar/restart/rotasi, filter tepat, kegagalan/backoff, batas waktu, sanitasi/retensi dan bukti minimum melalui HTTP/PostgreSQL. Worker produksi dinonaktifkan hanya pada override browser agar token fixture tidak dikirim ke Shopee live. Fixture bukan bukti pembayaran live; [panduan manual](docs/shopeepay-testing.md) mencatat skenario/aplikasi yang perlu diuji pengguna.
- Artefak browser dan trace kegagalan ada di `web/test-results/`; trace suite pemulihan password dan Admin dimatikan agar token/password/secret tidak tersimpan sebagai capture. Pemeriksaan axe bukan jaminan bahwa seluruh persyaratan aksesibilitas telah diuji otomatis.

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

Set `SITE_ADDRESS` ke domain nyata, `HTTP_BIND`/`HTTPS_BIND` ke interface publik yang dipilih, serta `HTTP_PORT=80` dan `HTTPS_PORT=443`. DNS harus menunjuk server dan port tersebut dapat dicapai agar Caddy menerbitkan TLS. Volume TLS wajib dipertahankan. API/worker memakai jaringan edge untuk outbound HTTPS Google/Resend/Shopee; PostgreSQL tetap internal tanpa port publik. Firewall/DNS deployment harus mengizinkan endpoint provider yang ditetapkan.

Lengkapi domain, `APP_ORIGIN`, kontak, identitas legal, kredensial produksi, kunci enkripsi, backup, firewall, dan kebijakan operasional sebelum peluncuran. Kredensial Resend diperlukan untuk email akun nyata, bukan demo landing. Kredensial provider diisi Pengguna dan tidak diuji saat onboarding. Kredensial Google, token Admin, dan enrollment TOTP nyata harus disediakan operator. Uji manual Google dan Shopee terbatas dicatat terpisah; domain/infrastruktur serta kesiapan produksi menyeluruh belum diklaim siap.

## Kontrak dan acuan

- [Kontrak executable ShopeePay tiket 02](docs/shopeepay-contract.md): kontrak offline selesai; adapter HTTP memakai codec wire bersama berdasarkan aturan eksplisit dan [ADR 0001](docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md). Laporan probe bukan keputusan settlement. Identitas permanen belum terbukti; uji pembayaran nyata mengikuti [panduan tiket 10](docs/shopeepay-testing.md).
- [OpenAPI](docs/openapi.yaml): konfigurasi publik, akun email/Google/sesi/reset password, onboarding, Merchant/koneksi privat, dashboard, saldo/ledger, guard, dan error stabil dengan `request_id`/header `X-Request-ID`.
- [Spesifikasi kanonis](.scratch/atlas-notipay/spec.md), [glosarium](GLOSSARY.md).
- Privasi mencantumkan retensi yang disepakati. Cleanup diagnostik provider tujuh hari tersedia sejak tiket 10; retensi data produk lainnya tetap tiket 27.
