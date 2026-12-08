# ShopeePay: implementasi dan uji pembayaran manual — tiket 10

> **Arsip, 2026-12-08:** dukungan runtime dan pengujian executable ShopeePay
> telah dihapus (ADR 0004). Hasil historis tidak berlaku sebagai panduan operasi
> saat ini. Provider aktif hanya GoPay; lihat [sesi](provider-sessions.md).

**Status: uji pembayaran dan pencocokan live terbatas dilaporkan lulus oleh pengguna
pada 2026-11-16.** Cakupan dan keterbatasannya dicatat di bawah. Tes otomatis memakai
HTTP fixture dan PostgreSQL; agen tidak menjalankan pembayaran live atau memeriksa
database deployment untuk memverifikasi laporan ini. Jangan menganggap label
`provider_http` sebagai sertifikasi live: itu asal transport, termasuk pada fixture.

## Hasil live yang dilaporkan pengguna — 2026-11-16

Tanggal ini adalah tanggal pencatatan laporan percakapan, bukan timestamp setiap
pembayaran. Pengguna menerima hasil uji pembayaran/pencocokan ShopeePay sebagai
lulus untuk skenario berikut:

- Pembayaran yang masih memenuhi batas waktu berhasil melalui dua aplikasi
  bank/e-wallet. Nama aplikasi, versi, dan perangkat tidak disebutkan; tidak ada
  klaim dukungan semua aplikasi QRIS.
- Referensi ID transaksi provider cocok saat diperiksa manual pada portal web.
  Dana masuk ke saldo ShopeePay sesuai pembayaran; saldo provider ini terpisah
  dari saldo **Kredit Atlas** yang dikonfirmasi pada laporan lanjutan berikut.
- Pengguna mengonfirmasi **dua pembayaran sukses dan dua pembayaran gagal/tidak
  terkonfirmasi**, dengan **tepat dua potongan Kredit Atlas**, hanya pada dua
  pembayaran sukses. Dua pembayaran gagal tidak menghasilkan potongan biaya.
  Perilaku biaya tepat sekali pada skenario ini dinyatakan lulus uji live oleh pengguna.
- `createTime` provider menurut pengamatan pengguna sesuai waktu transaksi masuk
  saat QRIS dipindai dan dibayar. Tidak ada pengukuran independen akurasi clock,
  pembulatan, atau latensi last-absent/first-visible.
- Halaman pembayaran tetap melanjutkan alur setelah reload. Laporan tidak merinci
  pengamatan pembaruan status otomatis tanpa reload atau sesudah restart worker.
- Transfer sesudah batas pembayaran ketika masih menunggu verifikasi tidak
  dikonfirmasi, mengikuti penjelasan pengguna bahwa `createTime` melewati expiry
  tidak valid dan perilaku itu dinilai sesuai. Transfer sesudah akhir jendela
  pengecekan juga tidak dikonfirmasi. QRIS tidak terlihat selama menunggu verifikasi.
- Dua transaksi dengan Nominal pokok sama dan Kode unik berbeda terverifikasi
  masing-masing. Pengguna juga mengamati ID provider yang telah dipakai tidak
  dikonsumsi lagi ketika record dengan Total pembayaran sama masih ada dalam fetch.

Aturan kode tetap `[created_at, expires_at)` untuk waktu bukti provider, dan
penerapan harus sebelum `checking_ends_at`. Jendela penyelesaian pengecekan **bukan
tambahan waktu membayar**: pembayaran tepat waktu yang datanya baru tersedia dalam
jendela masih dapat dikonfirmasi, sedangkan pembayaran yang dilakukan setelah
expiry tidak. Skenario data terlambat ini tetap dibuktikan secara terkontrol;
laporan live tidak mengamati keterlambatan data tersebut secara khusus.

Tidak ada nominal/ID konkret, capture mentah, atau waktu rinci yang diserahkan
dalam laporan. Biaya tepat sekali kini didukung tes otomatis dan konfirmasi live
pengguna tentang jumlah potongan; nilai rupiah/Kredit setiap posting tidak dirinci.
Ketiadaan detail itu tidak membatalkan hasil live yang dilaporkan atau mewajibkan pembayaran ulang.
Compose dimatikan dan data dipertahankan oleh pengguna; agen tidak menyalakan
service, mengambil token, atau mengubah data saat mencatat hasil.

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

## Ringkasan kelengkapan laporan

| Item | Hasil |
| --- | --- |
| Tanggal/zona waktu, versi/commit Atlas | Laporan dicatat 2026-11-16; waktu pembayaran dan commit tidak dirinci |
| Aplikasi Pembayar + versi/perangkat | Dua bank/e-wallet berhasil; nama/versi/perangkat tidak disebutkan |
| ID Atlas / referensi provider (salinan tersanitasi) | Referensi provider diperiksa cocok di portal oleh pengguna; nilai tidak diserahkan |
| Pokok/kode/total dan biaya/saldo sebelum–sesudah | Dana ShopeePay sesuai; tepat dua potongan Kredit untuk dua pembayaran sukses, tidak ada potongan untuk dua pembayaran gagal; nilai per posting tidak dirinci |
| Waktu konfirmasi aplikasi / provider_received | Dilaporkan sesuai waktu transaksi masuk; tanpa timestamp pembanding |
| Last-absent / first-visible dan metode pengamatan | Tidak dilaporkan; tidak disimpulkan latensi pasti |
| Status Atlas / halaman Pembayar / satu posting biaya | Dua sukses, dua gagal/tidak terkonfirmasi; satu potongan Kredit per pembayaran sukses dikonfirmasi live. Reload melanjutkan; pembaruan otomatis tanpa reload tidak dirinci |
| Reload/restart mempertahankan hasil | Reload dilaporkan berhasil; restart worker tidak dilaporkan |
| Keterlambatan alami dalam/di luar jendela | Data terlambat muncul belum dilaporkan; transfer setelah expiry/akhir pengecekan dilaporkan tidak dikonfirmasi |

Laporan hanya menyebut aplikasi/skenario yang benar-benar diuji. Sanitasi semua
bukti sebelum dibagikan; jangan commit respons/capture yang belum diperiksa.
