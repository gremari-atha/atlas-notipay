# ShopeePay: implementasi dan uji pembayaran manual — tiket 10

**Status: adapter terpasang; pembayaran live QRIS hasil Atlas belum diuji.**
Pengguna menyiapkan QRIS dan akun ShopeePay berwenang, lalu menjalankan pembayaran
manual. Tes otomatis memakai HTTP fixture dan PostgreSQL; tidak ada request live
Shopee atau pembayaran uang nyata yang dilakukan agen. Jangan menganggap label
`provider_http` sebagai sertifikasi live: itu asal transport, termasuk pada fixture.

## Yang sudah diimplementasikan

- Worker produksi melakukan POST list-only ke endpoint portal pada
  [kontrak](shopeepay-contract.md#kontrak-request-yang-disepakati-dari-uji-manual),
  default 30 record, filter QRIS/incoming/service, sorter, metadata, dan header
  portal dipertahankan pada setiap halaman. Tidak ada browser automation/gateway.
- Timeout per request 10 detik dan budget pencarian worker 20 detik, maksimal
  100 halaman/10.000 record/1 MiB per body. Redirect tidak diikuti agar JSON token
  tidak diteruskan. URL produksi tetap, tidak dapat diganti environment.
- Decoder ketat dari kontrak offline dipakai kembali; adapter memeriksa kanal dan
  jenis setiap record serta memetakan field valid secara eksplisit. Metadata
  keterbatasan bukti offline tidak dianggap izin settlement. Tidak ada tebakan
  separator/status/waktu atau pemakaian agregat sebagai nominal pembayaran.
- Nominal string grouped-dot, status 1/3/5, `createTime` epoch detik/presisi 1s
  bermakna `provider_received`, berdasarkan konfirmasi pemilik. Hanya 3 sukses.
  Field unknown/ambigu tidak memenuhi pencocokan dan memiliki diagnostik aman.
- Key konsumsi `(provider, ID koneksi persisten, transactionId string)` tidak
  memakai token. Rotasi akun sama tetap pada koneksi yang sama. Akun lain bukan
  rotasi; gunakan ulang koneksi untuk Merchant akun sama ketika pengelolaan
  tersebut tersedia. Duplikasi akun lintas koneksi masih risiko ADR 0001;
  identitas permanen/keunikan global tidak diklaim terverifikasi.
- Cursor identik boleh berlanjut dengan identitas record baru. Halaman pendek
  bukan terminal. Kegagalan/tanpa progres/batas pekerjaan membuang hasil parsial.
- HTTP 200 + integer `code=200020` saja menjadi kredensial ditolak. Timeout,
  408/429/5xx melakukan backoff; 401/403/kode lain tetap tidak terklasifikasi.
- Detail Merchant/koneksi dan transaksi pemilik menampilkan kondisi serta satu
  snapshot diagnostik tersanitasi, bukan respons lengkap. Hanya kode/nilai numerik
  terpilih dan nominal digit bertitik/koma, maksimal lima record; token, pesan,
  nama, ID, cursor, field tambahan tidak disimpan. Payload maksimal 8 KiB, retensi
  tujuh hari, snapshot identik tidak menggandakan penyimpanan/memperpanjang retensi.
  Pembayaran sukses mempertahankan bukti minimum dan deduplikasi secara terpisah.

## Persiapan pengguna

1. Cadangkan database dan kunci enkripsi. Jangan reset volume, mengganti kunci,
   atau menimpa Merchant lama untuk pengujian. Gunakan QRIS khusus Atlas yang
   benar-benar milik Anda; hindari pembayaran luar Atlas selama eksperimen.
2. Muat versi baru memakai file konfigurasi deployment yang benar. Untuk setup
   lokal repo yang memakai `.env.local`:

   ```sh
   docker compose --env-file .env.local up --build --detach --wait
   docker compose --env-file .env.local ps
   docker compose --env-file .env.local exec worker /notipay healthcheck
   ```

   API menerapkan migrasi 010 sebelum worker mulai. Worker sekarang memerlukan
   outbound HTTPS ke `shopeepay.shopee.co.id`; Compose memberinya jaringan edge,
   sementara PostgreSQL tetap internal. API/worker harus memiliki kunci enkripsi
   yang sama. Readiness proses bukan bukti token atau QRIS valid.
3. Login akun Atlas terverifikasi. Pada onboarding masukkan payload **QRIS statis
   asli**, token portal pada field password, serta filter outlet `storeName`
   persis jika digunakan. Jangan kirim token melalui chat, argv, log, HAR, atau
   screenshot Network. Tidak ada tes jaringan saat menyimpan konfigurasi.
4. Bila onboarding lama sudah memakai data contoh/token salah, UI penggantian
   belum tersedia (tiket 11). Jangan membuat koneksi duplikat akun provider yang
   sama atau menghapus data untuk melewatinya; minta penanganan konfigurasi terarah.
5. Siapkan aplikasi Pembayar dan saldo untuk **satu pembayaran kecil nyata**.
   Untuk contoh deterministik, pilih rentang Kode unik 23–23 pada onboarding dan
   Nominal pokok Rp5.000, sehingga Total pembayaran Rp5.023. Jangan menguji nominal
   di bawah Rp1.000: format output provider untuk nilai itu belum teramati.

## Pembayaran tepat waktu

1. Catat waktu UTC/WIB server, aplikasi Pembayar + versi, perangkat, nama skenario,
   kondisi koneksi, tarif, dan saldo Kredit awal. Jam server harus tersinkronisasi.
2. Dashboard → **Buat pembayaran**. Catat ID Atlas, pokok, Kode unik, total, biaya,
   waktu dibuat, expiry, dan akhir pengecekan. Biaya tersimpan adalah pembanding;
   contoh default 0,5% dari Rp5.000 = **25 Kredit**, bukan dari Rp5.023.
3. Buka payment link di browser Pembayar (boleh tanpa login). Pindai **QRIS hasil
   Atlas**, bukan QRIS asli. Verifikasi nama tujuan dan total persis sebelum
   menyetujui. Jika aplikasi menolak QRIS/nominal berbeda, **jangan bayar**: catat
   aplikasi, pesan tersanitasi, dan waktu. Itu ketidakcocokan konkret, bukan alasan
   melonggarkan parser/pencocokan atau mengklaim aplikasi lain didukung.
4. Bayar sekali, cukup jauh sebelum expiry. Simpan tanda terima secara privat.
   Catat waktu konfirmasi aplikasi, nominal yang didebit, dan referensi provider.
5. Amati portal provider dan detail Atlas. Catat pemeriksaan terakhir saat record
   belum terlihat serta pertama terlihat, bila dapat diamati; gunakan waktu yang
   jelas zonanya. Jika tidak sempat mengamati ketidakhadiran sebelumnya, tulis
   **last-absent tidak teramati**, bukan mengarang latensi pasti. Target polling
   koneksi 10 detik bukan jaminan waktu kemunculan data/penyelesaian pagination.
6. Pastikan record provider sukses bernominal **total yang sama persis**, outlet
   sesuai, serta waktu diterima di `[dibuat, expiry)`. Detail Atlas harus menjadi
   `success`, menyimpan ID provider string/nominal mentah/status/waktu/presisi dan
   provenance. Halaman Pembayar memperbarui sukses otomatis dan menyembunyikan QRIS.
7. Riwayat Kredit harus memuat **satu** biaya dengan nilai tersimpan. Reload/login
   ulang, lalu restart worker bila aman; status, bukti, saldo dan satu biaya tetap
   sama. Jangan membayar ulang untuk memicu retry.

Jika pembayaran nyata sudah masuk tetapi Atlas tetap pending/verifying/expired,
**jangan bayar ulang atau paksa sukses**. Periksa kondisi koneksi, kode diagnostik,
outlet tepat, nominal/status/waktu, serta kelengkapan pagination. Catat mismatch
secara spesifik tanpa token. Expired tetap final; penanganan dana dilakukan
terpisah oleh pemilik QRIS, bukan dengan membuka finalitas otomatis.

## Waktu terlambat dan finalitas

Tes HTTP/PostgreSQL terkontrol mencakup pembayaran tepat waktu yang baru muncul
dalam jendela pengecekan, hasil yang selesai tepat pada akhir jendela, serta waktu
bayar tepat pada expiry. Hasil di luar batas eksklusif tidak menjadi sukses.
Ini **bukan** pengamatan live. Jangan sengaja membayar sesudah expiry, memutus
provider, atau memaksakan keterlambatan untuk melengkapi bukti. Jika keterlambatan
nyata terjadi alami, catat terpisah; QRIS lama tetap dapat menerima dana walaupun
Atlas sudah final expired.

## Catatan hasil (isi setelah menjalankan)

| Item | Hasil |
| --- | --- |
| Tanggal/zona waktu, versi/commit Atlas | Belum diuji |
| Aplikasi Pembayar + versi/perangkat | Belum diuji |
| ID Atlas / referensi provider (salinan tersanitasi) | Belum diuji |
| Pokok/kode/total dan biaya/saldo sebelum–sesudah | Belum diuji |
| Waktu konfirmasi aplikasi / provider_received | Belum diuji |
| Last-absent / first-visible dan metode pengamatan | Belum teramati |
| Status Atlas / halaman Pembayar / satu posting biaya | Belum diuji |
| Reload/restart mempertahankan hasil | Belum diuji |
| Keterlambatan alami dalam/di luar jendela | Belum teramati |

Laporan hanya menyebut aplikasi/skenario yang benar-benar diuji. Sanitasi semua
bukti sebelum dibagikan; jangan commit respons/capture yang belum diperiksa.
