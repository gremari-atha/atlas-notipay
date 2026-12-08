# Rencana API bergaya Midtrans dan provider kedua

Status: needs-info

Dibuat: 2026-12-04. Diperbarui: 2026-12-05 setelah klarifikasi pemilik.
**Tambahan OTP GoPay tiket 11 tersedia offline dan full-race lulus. Browser
provider lulus sebelum/sesudah restart; satu kegagalan Google pada run penuh
tidak terulang pada pengulangan terfokus dan dicatat. Uji live belum diizinkan.**
Keputusan scope di bawah dikonfirmasi pemilik. Kontrak implementasi berada di
[payment-api](../../docs/payment-api.md), [sesi](../../docs/provider-sessions.md)
dan [catatan verifikasi](../../docs/multiprovider-verification.md). Login otomatis
ShopeePay tetap wajib tetapi belum selesai: konteks perangkat sah belum tersedia
untuk mengatasi token degraded/OTP suppression. GoPay Merchant satu outlet belum
terbukti menerima wire source GoBiz. Jangan mengartikan fixture lulus sebagai
fitur live terverifikasi atau mengganti kebutuhan login dengan copy token.

### Keputusan pemilik, 2026-12-05

- Belum ada konsumen API/webhook dan Atlas belum dideploy. Kontrak integrasi
  **langsung diubah pada v1**, tanpa v2 atau mode kompatibilitas publik ganda.
- Login dan refresh sesi **ShopeePay wajib masuk scope utama**. Tujuannya agar
  Pengguna tidak perlu mengambil dan mengganti token portal secara manual.
- Format data/config provider boleh berubah untuk mendukung sesi otomatis;
  data lokal yang masih diperlukan tetap dimigrasikan tanpa menghapus ledger,
  pembayaran, event atau konsumsi bukti secara diam-diam.
- Validasi live GoPay memakai **GoPay Merchant dengan satu outlet**. Source
  referensi GoBiz belum menjadi bukti bahwa akun GoPay Merchant menerima flow
  yang sama; perbedaan ini harus dijelaskan pada pengujian, bukan diabaikan.
- Seluruh cara integrasi dan operasi sesi wajib terdokumentasi. Pengujian asli
  tetap dilakukan setelah implementasi dan tes development selesai.

## 1. Tujuan

1. Memudahkan integrasi pembayaran dengan respons yang familier bagi integrator
   Midtrans, terutama pembuatan dan pembacaan status transaksi QRIS.
2. Membandingkan ShopeePay Atlas dengan `alhifnywahid/merchantid`; mengambil
   perbaikan yang terbukti berguna tanpa menghilangkan pengaman Atlas, terutama
   login, discovery merchant/outlet, dan pembaruan sesi otomatis sebagai fitur wajib.
3. Menambahkan GoPay Merchant sebagai provider kedua setelah ShopeePay, berdasarkan
   perbandingan `merchantid` dan `myzert/YURIPAY-GOPAY`.
4. Development dan CI sepenuhnya memakai transport terkontrol serta data sintetis.
   Uji akun/pembayaran asli baru setelah implementasi dan pengujian offline lulus.

### Bahan keputusan

- [Riset Midtrans dan pemetaan Atlas](../../research-docs/midtrans-api-alignment.md).
- [Perbandingan source kedua repo](../../research-docs/provider-reference-comparison.md).
- [Kontrak ShopeePay yang berlaku](../../docs/shopeepay-contract.md).
- [ADR 0001](../../docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md).
- [Kontrak integrasi sekarang](../../docs/payment-api.md) dan
  [webhook](../../docs/webhooks.md).

## 2. Batasan yang dipertahankan

- QRIS statis tetap milik Pengguna; Atlas membuat payload dinamis lokal. GoPay di
  sini merupakan **sumber Transaksi provider**, bukan integrasi charge Midtrans,
  wallet pembayar, transfer, pencairan, atau deeplink GoPay.
- Satu pekerjaan polling per Koneksi provider yang memiliki Transaksi aktif;
  bukan satu polling per pembayaran atau per tab browser.
- Pengakuan pembayaran mensyaratkan pencarian lengkap, ID stabil, uang bruto
  tepat, status sukses yang diketahui, mata uang, kanal, outlet dan waktu yang
  sesuai. Kegagalan halaman berikutnya tidak boleh meloloskan kandidat parsial.
- Dedup permanen `(provider, connection_id, provider_transaction_id)`, fencing,
  snapshot, idempotensi dan posting Kredit atomik tetap berlaku.
- Tidak ada force-success, fallback bukti berdasarkan notifikasi UI, pencocokan
  hanya nominal, atau pengambilan status sukses dari callback pembayar.
- Kedaluwarsa pembayaran Atlas tidak membatalkan QRIS provider; `verifying`
  bukan perpanjangan waktu membayar.
- Perubahan lain yang sudah ada di working tree, khususnya pekerjaan dashboard,
  tidak disentuh sebagai bagian dari penyusunan rencana ini.

## 3. Rekomendasi standar API

### 3.1 Cakupan dan versi

Gunakan **gaya respons Midtrans Core API QRIS**, bukan klaim drop-in replacement.
Ubah kontrak integrasi langsung pada **`/api/v1`**. Tidak membuat namespace v2,
negosiasi format, atau toggle kompatibilitas konsumen lama karena belum ada
konsumen. Dashboard/sesi, Admin, akun, Kredit dan proyeksi checkout publik tidak
perlu dirombak menjadi format Midtrans; pisahkan serializer integrasi dari model
internal agar perubahan tidak memecahkan frontend tanpa sengaja.

Endpoint yang direncanakan:

| Endpoint | Kontrak |
| --- | --- |
| `POST /api/v1/transactions` | Request Atlas dengan tambahan `order_id`; respons transaksi datar ala Midtrans. |
| `GET /api/v1/transactions/{transaction_id}` | Representasi transaksi yang sama, status terkini, tanpa HTTP provider. |
| `GET /api/v1/orders/{order_id}/status` | Pencarian tepat menurut ID pesanan unik milik pemanggil. Namespace terpisah menghindari ambiguitas ID pesanan versus ID transaksi. |
| `GET /api/v1/transactions` | Pencarian/pagination Atlas; item memakai representasi transaksi baru, koleksi tetap kontrak Atlas yang didokumentasikan. |

Tidak menambahkan alias `/v2/charge`, Basic Auth, SDK Snap, cancel, refund, atau
expire paksa hanya demi kemiripan. API key Bearer Atlas tetap digunakan.

### 3.2 Request: jangan menyamarkan Nominal pokok sebagai gross amount

- Tetap `merchant_code`, `amount`, `mode`, `callback_url`, `reference_id`,
  `description`, `metadata`, dan `Idempotency-Key` seperti Atlas.
- `amount` tetap Nominal pokok integer rupiah. Atlas menambahkan Kode unik.
- Tambahkan `order_id` wajib untuk transaksi integrasi baru: 1–50 karakter ASCII
  huruf/angka, `-`, `_`, `.`, `~`; unik per Pengguna untuk setiap percobaan
  pembayaran. Ini keputusan Atlas yang lebih ketat, bukan janji seluruh perilaku
  penggunaan ulang order Midtrans.
- Satu pesanan bisnis dapat memakai `ORDER-123-attempt-1`, `ORDER-123-attempt-2`,
  dan `reference_id=ORDER-123` yang sama. Jangan mengubah sifat referensi lama.
- Key dan intent identik mengembalikan pembayaran lama; ID pesanan sama dengan
  key berbeda ditolak `409 order_id_conflict`, bukan diam-diam membuat pembayaran.
- ID pesanan ikut canonical intent untuk transaksi integrasi baru. Field baru
  yang absen tidak mengubah intent dashboard yang tetap menggunakan module sama.
- Key lokal yang sudah terikat sebelum perubahan tidak boleh menciptakan
  pembayaran kedua atau diberi ID pesanan belakangan secara diam-diam; intent
  berubah tetap konflik. Tidak ada scope idempotensi baru hanya karena deployment.
- Representasi baru boleh membaca transaksi historis; hilangkan `order_id` yang tidak tersedia,
  jangan mengarang dari `reference_id`, dan jangan mewajibkan backfill palsu.

Jika kemudian dibutuhkan request `transaction_details.gross_amount` yang benar-
benar kompatibel, desain alokasi total/Kode unik perlu dibahas tersendiri. Jangan
menganggap itu perubahan nama field biasa.

### 3.3 Respons yang direkomendasikan

Field inti:

`status_code`, `status_message`, `transaction_id`, `order_id`, `merchant_id`,
`gross_amount`, `currency`, `payment_type`, `transaction_status`,
`transaction_time`, `expiry_time`, `qr_string`, `actions`, `redirect_url`.

- Objek transaksi langsung, tidak dibungkus `data`.
- `gross_amount` = **Total pembayaran**, string desimal tepat dua digit pecahan.
  Contoh pokok 25000 + kode 123 menghasilkan `"25123.00"`, bukan `"25000.00"`.
- `payment_type="qris"`, baik sumbernya ShopeePay maupun GoPay.
- `merchant_id` adalah ID Merchant Atlas, bukan MID Midtrans/provider.
- `transaction_time` / `expiry_time` memakai format `YYYY-MM-DD HH:mm:ss` WIB;
  ekstensi tetap menyediakan waktu RFC 3339 UTC untuk komputasi tidak ambigu.
- `status_code` adalah string hasil operasi, bukan penentu lunas: create baru
  HTTP 201/`"201"`; retry identik dan GET HTTP 200/`"200"`, termasuk GET expired.
- `actions` hanya memuat gambar QR yang benar-benar disediakan Atlas saat masih
  boleh membayar; endpoint gambar menolak setelah expiry. `redirect_url` adalah
  payment link Atlas, bukan protokol Snap.
- `qr_string` adalah snapshot historis; integrator wajib berhenti menampilkannya
  pada expiry meskipun string masih tersedia dalam API privat.
- Tambahkan `settlement_time` hanya dari waktu konfirmasi durable yang maknanya
  dijelaskan; bukan waktu pencairan dana atau waktu baca API.
- Jangan membuat `fraud_status="accept"`, issuer, acquirer atau referensi provider
  yang belum terbukti. Gunakan `atlas.provider` untuk label koneksi yang diketahui.

Ekstensi `atlas` menyimpan detail yang bukan kontrak Midtrans: `status`,
`status_version`, `principal_amount`, `unique_code`, `service_fee`, `rate_percent`,
`kind`, `merchant_code`, `provider`, `mode`, `reference_id`, metadata privat, waktu UTC,
`checking_ends_at`, dan `server_now`. Nominal rupiah di ekstensi tetap integer
sesuai batas kanal Atlas; `service_fee` dinyatakan dalam Kredit, bukan tambahan
uang Pembayar. Metadata tidak bocor ke QR publik. `kind` membedakan pembayaran
pelanggan dari pembelian Kredit pada hasil riwayat yang mencakup keduanya.

Contoh respons create **dipersingkat**, seluruh ID/URL berikut ilustrasi:

```json
{
  "status_code": "201",
  "status_message": "QRIS transaction is created",
  "transaction_id": "ATLAS_TRANSACTION_ID",
  "order_id": "ORDER-123-attempt-1",
  "merchant_id": "ATLAS_MERCHANT_ID",
  "gross_amount": "25123.00",
  "currency": "IDR",
  "payment_type": "qris",
  "transaction_status": "pending",
  "transaction_time": "2026-12-04 17:00:00",
  "expiry_time": "2026-12-04 17:15:00",
  "redirect_url": "https://notipay.example/pay/PUBLIC_TOKEN",
  "atlas": {
    "kind": "payment",
    "status": "pending",
    "status_version": 1,
    "merchant_code": "toko-saya",
    "provider": "gopay",
    "principal_amount": 25000,
    "unique_code": 123,
    "service_fee": 125,
    "reference_id": "ORDER-123",
    "created_at": "2026-12-04T10:00:00Z",
    "expires_at": "2026-12-04T10:15:00Z",
    "checking_ends_at": "2026-12-04T10:17:00Z"
  }
}
```

`qr_string` dan `actions` tidak ditampilkan pada contoh singkat ini, bukan berarti
dihapus dari kontrak. Contoh tersebut bukan hasil menjalankan endpoint baru.

| Status internal | `transaction_status` integrasi | Implikasi |
| --- | --- | --- |
| `pending` | `pending` | QR hanya sebelum expiry. |
| `verifying` | `pending` | QR disembunyikan; `atlas.status=verifying`, tunggu hasil. |
| `success` | `settlement` | Pembayaran dikenali Atlas, bukan bukti pencairan provider. |
| `expired` | `expire` | Final tidak terkonfirmasi; bukan pembatalan QRIS provider. |

### 3.4 Error dan konsistensi

Kontrak integrasi v1 baru memakai `status_code`, `status_message`, `error_messages` serta ekstensi
`atlas.error_code`, `request_id`, dan error field. Semua jalur autentikasi,
validasi, not-found, 405, konflik dan gangguan harus memakai bentuk yang sama,
termasuk error yang muncul sebelum handler transaksi.

HTTP tetap 400/401/403/404/409/503 sesuai makna Atlas. Jangan menyalin kode bisnis
khusus Midtrans untuk error Kredit atau mengembalikan seluruh error sebagai 200.
Pertahankan `X-Request-ID`, `no-store`, isolasi pemilik dan penyamaran secret.

### 3.5 Webhook

Ubah format webhook baru secara langsung agar field transaksi selaras respons
integrasi. Tidak perlu opt-in per Merchant atau mempertahankan dua pilihan format
publik. Simpan event ID, versi status, waktu kejadian dan penanda versi skema agar
pengujian/replay tidak ambigu; penomoran skema internal bukan namespace API v2.

- Payload event disimpan immutable pada transisi; retry/replay mengirim byte dan
  format lama, bukan menjalankan serializer terbaru terhadap status terkini.
- Event lokal yang sudah ada tidak ditulis ulang. Dokumentasikan bahwa replay
  event sebelum perubahan memakai skema historis; hentikan run uji lama melalui
  prosedur eksplisit bila memang tidak diperlukan, bukan menghapus histori.
- Tetap gunakan HMAC timestamp + body mentah, event ID, dan status version Atlas.
  Jangan menambahkan `signature_key` semu atau memakai API key yang hanya disimpan
  sebagai hash sebagai pengganti secret webhook.
- Notifikasi baru pending/verifying/settlement/expire tetap membedakan status
  internal melalui ekstensi, dan tidak mengubah deduplikasi/efek Kredit.
- Dokumentasikan terang bahwa verifier/SDK notifikasi Midtrans tidak bisa langsung
  dipakai untuk webhook Atlas.

## 4. Rencana module provider

### Keputusan dari perbandingan kedua repo

Snapshot yang diteliti: MerchantID `1fa55b3e1024861ef74968f9cdb1bb1bfb899fea`
dan YURIPAY `f60b4aee3fc6a3761c23e26dc73717e6be6751ac`. Detail serta tautan
baris source ada di [laporan perbandingan](../../research-docs/provider-reference-comparison.md).

| Area | Pilihan yang direkomendasikan |
| --- | --- |
| Respons ala Midtrans | Dokumentasi resmi sebagai acuan; YURIPAY terutama meniru **webhook**, bukan menyediakan response charge/status yang konsisten seperti Core API. Ambil ide representasi, bukan klaim kompatibilitasnya. |
| ShopeePay transaction feed | Pertahankan feed Atlas. MerchantID menolak cursor berulang walaupun ada progres, memakai partial results saat cap tercapai, dan tidak memvalidasi kanal QRIS per row seperti Atlas. |
| ShopeePay auth/discovery | MerchantID sebagai referensi utama fitur wajib login, pemilihan merchant/store dan lifecycle sesi; jangan menyalin fingerprint/telemetry statis bersama. |
| GoPay auth/refresh | MerchantID sebagai referensi utama: flow terbaca, single-flight, persist token berotasi sebelum aktivasi. Adaptasi ke persistence/lease Atlas, bukan hanya lock memori. |
| GoPay transaction feed | MerchantID sebagai kandidat request offset/pagination, YURIPAY sebagai pembanding. Perbedaan parameter `size` vs `page_size`, unit uang, gross/real gross, status, waktu dan terminal harus diuji; jangan menganggap salah satu sudah menjadi kontrak resmi. |
| GoPay session YURIPAY | Tidak dipakai: module utama terobfuscasi; tidak menyalin fallback access-token-sebagai-refresh-token atau asumsi umur sesi 30 hari. |
| Matching/settlement | Tetap module pembayaran Atlas, bukan matcher kedua repo; timestamp invalid, gross/net alternatif, hasil parsial dan satu halaman tidak cukup sebagai bukti. |

Lisensi snapshot: MerchantID MIT, YURIPAY ISC. Bila menyalin bagian kode
substansial, sertakan notice lisensi/copyright yang diwajibkan. Lisensi source
bukan izin penggunaan API privat provider; ketentuan provider belum dinilai.

### 4.1 Seam yang dipertahankan

Pertahankan `provider.Adapter.Fetch` sebagai interface kecil pengambilan halaman.
Adapter ShopeePay dan GoPay menormalisasi bukti sebelum module pembayaran melihatnya.
Tambahkan dispatcher eksplisit berdasarkan `Request.Provider`, bukan percabangan
provider di algoritme settlement. Provider tidak dikenal gagal tertutup.

Perubahan minimum yang sudah terlihat dari source lokal:

| Lokasi | Kebutuhan |
| --- | --- |
| `internal/operations/migrations/004_merchants.sql` | Constraint saat ini hanya `shopeepay`; tambahkan migrasi baru, jangan edit histori. |
| `cmd/notipay/main.go` | Worker saat ini dipasang langsung dengan `shopeepay.HTTP{}`; pasang dispatcher dua adapter. |
| `internal/merchant/validation.go` | Validasi provider/credential menurut jenis yang didukung. |
| `internal/merchant/manage.go` | Hapus asumsi `input.Provider="shopeepay"`; baca jenis koneksi nyata, cek ownership dan konsistensi provider. |
| `internal/merchant/atlas.go` | Alur Merchant Atlas harus ikut mendukung jenis koneksi dan rotasi yang benar. |
| `internal/merchant/merchant.go` | Ganti asumsi satu token string dengan sesi/kredensial terstruktur berversi untuk ShopeePay dan GoPay. |
| Frontend Merchant/onboarding/koneksi/Admin | Label ShopeePay dan input token masih tersebar; pilih provider dahulu, tampilkan hanya konfigurasi yang relevan. |

### 4.2 Kredensial, identitas dan refresh

- Kredensial terstruktur berversi, terenkripsi dan terikat pemilik/koneksi/tujuan.
  Jangan menyimpan refresh token, cookie, atau password pada konfigurasi plaintext,
  log, URL, browser storage atau respons baca.
- Koneksi lama ShopeePay tetap dapat dibaca; migrasi tidak mengganti ID koneksi
  atau mereset konsumsi bukti. Gunakan pembacaan format lama yang eksplisit.
- Refresh kedua provider: satu refresh per koneksi melalui claim/lease; I/O tanpa
  transaksi database terbuka; simpan token hasil refresh secara atomik dan
  conditional pada versi/generasi asal. Rotasi pengguna yang lebih baru menang.
- Jalur aman sederhana: refresh yang berhasil memperbarui credential version,
  menjadwalkan ulang job dan menghentikan claim lama; polling berikutnya memakai
  credential baru. Jangan menyelesaikan pembayaran memakai hasil in-flight lama.
- Refresh tidak menandai koneksi `healthy`; pemulihan insiden menunggu akses daftar
  transaksi yang benar-benar berhasil. Bedakan token akses kedaluwarsa yang masih
  dapat di-refresh dari penolakan kredensial permanen dan gangguan sementara.
- Merchant/outlet ID dari sumber tidak otomatis membuktikan identitas akun yang
  permanen. Risiko koneksi duplikat dari akun provider yang sama perlu dinyatakan,
  sesuai keterbatasan ADR 0001; jangan menjanjikan dedup lintas koneksi yang belum ada.
- Daftar endpoint tujuan tetap terkontrol server; tidak menerima arbitrary URL
  provider dari Pengguna. Feed transaksi tidak mengikuti redirect pembawa
  kredensial. Auth SSO hanya boleh mengikuti hop host/path yang diizinkan secara
  eksplisit, dengan aturan cookie domain dan tanpa meneruskan header/body secret
  otomatis ke origin lain.

### 4.3 ShopeePay: perubahan berdasarkan bukti, bukan mengganti massal

Gunakan hasil perbandingan source sebagai hipotesis perbaikan auth, request,
pagination atau cakupan outlet. Setiap perubahan diuji terhadap fixture Atlas
yang sudah ada. Kemudahan login/token pada repo lain bukan bukti normalisasi
transaksinya lebih benar.

Perubahan endpoint/arti uang/status/waktu/terminal pagination dari kontrak sekarang
harus punya provenance baru dan penjelasan dampak ADR 0001. Tidak mengganti
kontrak yang sudah pernah diuji pemilik hanya karena implementasi lain lebih pendek.

**Login dan pemeliharaan sesi ShopeePay wajib pada rilis ini.** Alur utama UI
bukan lagi menyalin token Network portal. Referensi MerchantID dipakai untuk
session/cookie, discovery merchant/store, pertukaran SSO dan penerbitan ulang token
merchant. Detail wire tetap harus dibuktikan, bukan diasumsikan sebagai API resmi.

#### Alur Pengguna

1. Pilih ShopeePay → **Hubungkan akun**. Pengguna harus sudah terverifikasi;
   onboarding pertama tidak boleh mensyaratkan onboarding sudah selesai untuk
   memulai autentikasi provider. Merchant Atlas mempunyai jalur Admin terpisah.
2. Backend membuat percobaan login sementara milik sesi pemanggil, memulai flow
   auth yang didukung source, lalu mengembalikan tahap/challenge tersanitasi.
   Rekomendasi jalur awal OTP dengan interaksi pemilik; password tidak disimpan.
   Jika wire membutuhkan metode lain, tampilkan persyaratan itu secara eksplisit,
   bukan menyatakan login berhasil atau menyalin fingerprint bersama.
3. Pengguna memasukkan OTP bila diminta. OTP/password sementara tidak masuk log,
   event, analytics atau storage browser. Challenge/cookie sementara yang perlu
   bertahan antar-request disimpan terenkripsi, dibatasi masa berlaku dan percobaan.
4. Setelah sesi akun diperoleh, discovery merchant/outlet dan pilihan eksplisit
   dilakukan sebelum mint token merchant. Jangan otomatis memilih item pertama.
5. Backend menyimpan cookie/switch credential/token merchant dan scope yang
   diperlukan secara terenkripsi, lalu Koneksi provider dapat dipilih Merchant.
   QRIS milik Pengguna tetap divalidasi; login bukan bukti QRIS milik akun itu.
6. Setelah restart, backend melanjutkan sesi tersimpan tanpa memerlukan token
   browser. Saat token merchant perlu diperbarui, periksa sesi induk dan lakukan
   penerbitan ulang token secara otomatis, sesuai flow yang berhasil dibuktikan.
7. Bila sesi induk masih valid, Pengguna tidak perlu menyalin token atau login
   ulang. Bila sesi induk benar-benar dicabut/logged out, OTP baru diperlukan,
   atau provider meminta CAPTCHA, tampilkan **Perlu autentikasi ulang** dengan
   tindakan **Hubungkan ulang** pada koneksi yang sama. Jangan menjanjikan login
   permanen atau mengulang OTP/password tanpa interaksi pemilik.

#### Interface auth dan state

- Module sesi menyembunyikan cookie/SSO/mint token dari module pembayaran.
  `Adapter.Fetch` tetap menerima akses yang siap digunakan; tidak mengelola login
  interaktif, OTP atau mutasi sesi database secara diam-diam.
- Interface HTTP sesi Pengguna mencakup mulai auth, jawab challenge, pilih
  merchant/outlet, baca status dan hubungkan ulang. Ini khusus sesi Pengguna
  dengan pemeriksaan Origin, bukan API key integrasi. Route final didokumentasikan
  saat kontrak dirinci; jalur Admin tidak menerima sesi Pengguna dan sebaliknya.
- Percobaan auth terikat pemilik, provider dan koneksi sasaran; challenge tidak
  dapat dikonsumsi akun lain atau dua kali. Gunakan ID percobaan stabil dan aturan
  retry agar timeout/klik ganda tidak mengirim OTP baru terus-menerus.
- Bedakan state auth (`awaiting_challenge`, `selecting_scope`, `ready`,
  `refreshing`, `reauth_required`, `temporary_failure`) dari kondisi akses feed
  (`untested`, `healthy`, dst.). Cookie tersimpan atau refresh sukses bukan bukti
  akses transaksi sehat. State auth draft tidak ditafsirkan sebagai koneksi siap.
- Status auth dapat dibaca tanpa HTTP provider. Kegagalan jaringan/429/5xx atau
  format tak dikenal bukan otomatis logout; bukti penolakan autentikasi harus
  dibedakan, refresh dibatasi, tidak ada loop refresh → 401 → refresh tanpa batas.
- Refresh berbasis waktu hanya memakai expiry yang tersedia dan terbukti. Jika
  expiry tidak diketahui, jangan mengarang umur token; refresh saat kebutuhan akses
  dan penolakan yang terklasifikasi. Pemeliharaan sesi saat idle boleh dijadwalkan
  secara terbatas jika expiry diketahui, **terpisah dari polling transaksi**;
  tidak ada pembacaan transaksi saat tidak ada Transaksi aktif.
- Refresh/SSO memakai lease persisten, version fencing dan token rotation atomik
  sebagaimana §4.2. Jika provider sudah merotasi credential tetapi respons/persist
  hilang, tampilkan kegagalan pemulihan dan minta auth ulang bila tidak ada cara
  recovery yang terbukti; jangan mengklaim token lama pasti bisa di-retry.
- Hubungkan ulang mempertahankan ID koneksi dan dedup hanya untuk akun provider
  yang sama. Bandingkan identitas stabil bila tersedia; jika bukti belum memadai,
  konfirmasi akun sama tetap diperlukan. Akun berbeda harus menjadi koneksi baru.
- Token lama di data lokal dapat dipakai sebatas validitasnya, tetapi tidak dapat
  diubah menjadi sesi akun lengkap dari token saja. UI menandai perlu menghubungkan
  akun sekali untuk memperoleh kemampuan refresh; histori/ledger tetap utuh.

#### Batas keamanan dan bukti

Tidak menyalin blob device-risk upstream, tidak menyimpan password/OTP, tidak
melewati CAPTCHA, dan tidak mengabaikan kontrol risiko provider. Jika flow auth
ternyata membutuhkan data perangkat milik akun, gunakan hanya mekanisme akun
berwenang yang dapat dijelaskan dan diuji; laporkan blocker sebelum mengklaim
fitur selesai. Sesi akun memiliki akses lebih luas daripada token feed; minimalkan
cookie/credential yang disimpan, isolasi tenant, dan redaksi seluruh error.

**Syarat penerimaan inti:** expiry token merchant dengan sesi induk valid dapat
pulih tanpa penggantian token manual; sesi induk dicabut menghasilkan alur auth
ulang yang jelas. Keduanya diuji dengan fixture dahulu, lalu akun asli pada tahap
live. Fitur ini wajib, bukan ditunda atau diganti petunjuk copy token.

### 4.4 GoPay: kontrak sebelum settlement

Bangun kontrak offline yang mencatat sumber ID, tipe uang/unit, mata uang, bruto
versus neto, status final, kanal QRIS/pembayaran masuk, arti timestamp/zona,
merchant/outlet scope dan terminal pagination. Nilai unknown tidak disulap sukses.

Source pihak ketiga menjadi bahan fixture dokumentasi/sintetis, **bukan** bukti
provider terkini. Implementasi boleh dibangun offline; peluncuran real menunggu
uji akun berwenang dan pembayaran kecil dengan hasil yang dicatat.

Koreksi pemilik 2026-12-05: alur utama GoPay wajib nomor → OTP → discovery →
pilihan merchant/outlet eksplisit. Source MerchantID sudah menyediakan request
OTP dan pertukaran token; jangan mewajibkan pemilik memperoleh access token
manual. Pasangan access/refresh token diperoleh backend dan disimpan terenkripsi.
Import sesi terdahulu tetap dapat dibaca sebagai jalur backend lanjutan, bukan
pengganti login. Jangan otomatis memilih merchant pertama atau mengisi refresh
token dengan access token. Implementasi lanjutan: tiket 11.

Target live yang disepakati **GoPay Merchant, satu outlet**. Penamaan host/source
GoBiz pada kedua referensi tidak membuktikan kompatibilitas akun target. Catat
perbedaan wire/auth ketika ditemukan; jangan mengganti target menjadi GoBiz
tanpa persetujuan. Implementasi tetap harus memiliki scope eksplisit dan isolasi
outlet meskipun fixture live pertama hanya satu outlet.

## 5. Urutan pekerjaan dan kriteria penerimaan

| No. | Pekerjaan | Dependensi | Selesai bila |
| --- | --- | --- | --- |
| 01 | Rincikan kontrak API v1 baru dan sesi provider dari keputusan pemilik | Klarifikasi pemilik sudah tersedia | Pemetaan field/status/uang, scope ID pesanan, state auth/challenge/scope, batas nonresmi dan lisensi jelas. |
| 02 | Contract tests dan serializer respons integrasi baru | 01 | Fixture/golden pending, verifying, success, expired, error; field privat tidak bocor; format rupiah/waktu tepat. |
| 03 | Ubah endpoint integrasi v1 dan penyimpanan order ID/waktu konfirmasi | 02 | Create/read/order lookup/list, uniqueness dan konkurensi; idempotensi historis lokal serta auth tetap benar. |
| 04 | Dispatcher dan kredensial multiprovider | 01 | Migrasi additive, koneksi lama terbaca, secret selalu tersamar, unknown provider gagal, rotasi/fencing teruji. |
| 05 | Login, discovery dan refresh sesi ShopeePay **wajib** + perbaikan feed terpilih | 04 + bukti perubahan | Hubungkan akun tanpa copy token; token merchant dipulihkan otomatis saat sesi induk valid; relogin ketika dicabut; OTP/SSO aman, pilihan scope, restart/fencing dan fixture feed lama lulus. |
| 06 | Kontrak offline dan adapter GoPay | 04 | Auth/pagination/normalisasi/failure teruji tanpa jaringan provider; refresh persisten/fencing jika diperlukan. |
| 07 | UI provider pada onboarding/Merchant/koneksi/Merchant Atlas | 04–06 | Urutan ShopeePay lalu GoPay, form sesuai provider, reuse koneksi/rotasi/arsip/isolation dan pembayaran Kredit ikut benar. |
| 08 | Ganti kontrak webhook dan tulis panduan implementasi | 03 | Representasi selaras API v1 baru dan HMAC jelas; event lokal lama/replay byte-identik; semua contoh memakai kontrak baru, tanpa toggle format publik. |
| 09 | Regresi menyeluruh dan persiapan rilis | 03, 05–08 | Tes HTTP/database/browser lulus; restart/race/expiry/Kredit tidak berubah; panduan rollback dan runbook ada. |
| 10 | Validasi live terbatas bersama pemilik | 09 + izin/kredensial | Bukti pembayaran ShopeePay dan GoPay tersanitasi, scope akun/cakupan yang diuji jelas; tidak mengklaim sertifikasi penuh. |

Track API 02–03 dan provider 04–07 dapat dikerjakan independen setelah 01. Tidak
perlu menunggu kredensial asli untuk mulai implementasi; jangan meluncurkan GoPay
sebagai terverifikasi hanya karena mock lulus.

Untuk waktu konfirmasi, utamakan proyeksi event sukses yang sudah durable. Kolom
baru hanya bila benar-benar diperlukan; jangan menduplikasi sumber waktu tanpa
invariant yang jelas. Snapshot provider/merchant untuk respons historis harus
berasal dari transaksi/bukti saat itu, bukan konfigurasi Merchant yang sudah diganti.

## 6. Matriks pengujian

### Offline / development / CI

- Tidak ada koneksi ke portal provider; transport HTTP fixture dan QRIS non-payable.
- Paginasi multi-page, duplikat, cursor berulang dengan/tanpa progres, halaman
  kosong nonterminal, batas kerja, body rusak/terlalu besar, timeout/429/5xx.
- Uang bruto versus neto, integer/string, desimal/grouping/unit secara eksplisit,
  overflow, ID panjang/leading zero, status asing, timestamp/batas expiry.
- Refresh token terotasi, dua worker, timeout sesudah refresh, rotasi pengguna
  serentak, restart dan hasil stale tidak dapat commit.
- ShopeePay: login/challenge, salah/expired OTP, retry tanpa OTP spam, discovery
  merchant/store, SSO mint token, cookie terisolasi antar-pemilik, sesi tersimpan
  setelah restart, token merchant kedaluwarsa dengan sesi induk valid, sesi induk
  dicabut, CAPTCHA, jaringan gagal bukan logout, dan auth ulang akun berbeda.
- Dua koneksi beda provider pada Pengguna yang sama; dua Merchant berbagi satu
  koneksi; nominal sama lintas provider; ownership dan filter outlet tetap benar.
- Settlement/event/Kredit tepat sekali, konsumsi bukti tak terulang, pembelian
  Kredit Merchant Atlas menggunakan GoPay tanpa jalur finansial terpisah.
- Kontrak integrasi v1 baru, dua mode checkout, intent lokal historis, reference duplikat, order unik,
  error shape, GET pending bukan sukses pembayaran, webhook out-of-order/replay.
- Browser: onboarding/edit/rotasi/koneksi/Admin, label provider dan field kondisional,
  hubungkan akun/OTP/pilih scope/hubungkan ulang ShopeePay, secret tidak muncul
  lagi, pergantian provider tidak membawa field rahasia lama. Uji koneksi auth
  sebelum onboarding selesai dan jalur Merchant Atlas dengan sesi Admin.

### Live sesudah implementasi

1. Pemilik mengonfigurasi akun uji berwenang pada environment terisolasi; jangan
   mengirim password, OTP, cookie atau token lewat dokumen/tiket/chat.
2. Uji akses dan pencarian rentang nyata dengan semua halaman dan scope outlet.
3. Pembayaran kecil memakai QR hasil Atlas; cocokkan bruto, ID, waktu dan hasil
   di portal; bila memungkinkan gunakan pembayar lintas bank/e-wallet.
4. Uji dua Merchant berbagi koneksi, restart, retry, serta satu pembayaran tidak
   membayar dua transaksi. Jangan sengaja membocorkan token untuk menguji kegagalan.
5. Uji pembatalan di sisi pembayar/expiry Atlas tanpa menganggap dana pasti tidak
   masuk. Pembayaran terlambat yang berisiko hanya dilakukan atas persetujuan khusus.
6. Uji login dan refresh ShopeePay: sesi induk valid/token merchant tidak berlaku
   harus pulih otomatis; sesi induk dicabut harus meminta autentikasi ulang,
   bukan copy token. Uji masa berlaku/refresh GoPay Merchant satu outlet sesuai
   kondisi yang dapat diamati; keterbatasan dicatat, tidak dipalsukan sebagai live.
7. Catat hasil dan artefak tersanitasi; hapus akses uji dari environment setelah
   selesai jika tidak dipakai, tanpa menghapus bukti/ledger historis.

## 7. Dokumentasi implementasi yang wajib dikirim bersama perubahan

- `docs/integrasi-aplikasi.md`: panduan end-to-end dengan request/response baru
  pada v1, dua mode checkout, order ID versus reference ID, gross amount termasuk
  Kode unik, status dan tenggat, retry dan verifikasi webhook HMAC.
- `docs/payment-api.md` dan `docs/openapi.yaml`: kontrak definitif endpoint/status/
  error/list/auth; jelaskan kontrak integrasi berubah sebelum rilis pertama dan
  tidak menjanjikan kompatibilitas penuh Midtrans.
- `docs/webhooks.md`: payload baru, penanda skema, event ID/status version,
  timestamp/signature atas body asli, dedup, out-of-order dan replay historis.
- Panduan sesi/provider baru: langkah Hubungkan akun ShopeePay, OTP dan pilihan
  merchant/outlet, apa yang disimpan terenkripsi, refresh otomatis, kapan auth
  ulang diperlukan, batas logout/CAPTCHA, recovery dan konfigurasi GoPay Merchant.
- Kontrak/test runbook provider: sumber wire dan asumsi, fixture sintetis versus
  bukti live, perbedaan GoPay Merchant/GoBiz, scope satu outlet yang diuji, prosedur
  uji pembayaran kecil dan cara memasukkan akses asli tanpa membocorkannya.
- Dokumentasi onboarding/Merchant/koneksi/Merchant Atlas, README dan contoh yang
  masih menyuruh copy token diubah mengikuti alur baru; bantuan frontend ikut
  konsisten. Jangan mendokumentasikan fitur sebagai tersedia sebelum implementasi.

## 8. Rollout dan keputusan yang sudah ditutup

- Mulai dari deployment development/staging, lalu aktifkan GoPay bertahap untuk
  Merchant uji. Mematikan pilihan GoPay untuk pembayaran baru tidak boleh menghentikan
  penyelesaian Transaksi aktif atau menghapus riwayat.
- Satu kontrak integrasi v1 baru, tanpa opt-in format lama. Data provider lokal
  dimigrasikan; tidak reset database otomatis walaupun belum dideploy. Rollback
  aplikasi harus memperhitungkan transaksi/kredensial baru: jangan mengembalikan
  worker Shopee-only ketika masih ada transaksi aktif GoPay.
- Tidak melakukan down-migration yang membuang order ID, secret, event, konsumsi
  provider, atau ledger. Rollback mengutamakan penghentian pembuatan baru dan
  mempertahankan worker yang mampu menyelesaikan kedua provider.
- Catat ADR baru untuk standar respons, sesi otomatis dan penambahan GoPay pada
  implementasi. ADR 0001 tidak diam-diam diganti: aturan pagination/bukti/
  deduplikasi dipertahankan; cakupan semula list-only/token manual diperluas oleh
  keputusan pemilik menjadi auth/session lifecycle dengan pengamanan terpisah.
- Semua pertanyaan scope sebelumnya sudah dijawab; tidak perlu meminta kredensial
  asli atau klarifikasi yang sama lagi untuk mulai merinci kontrak dan implementasi.
  Kebutuhan tambahan hanya jika ditemukan blocker wire/provider baru yang konkret.
