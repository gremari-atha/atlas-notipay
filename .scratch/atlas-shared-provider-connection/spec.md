# Rencana: Merchant Atlas memakai koneksi GoPay akun internal

Status: Disetujui untuk implementasi oleh pemilik pada 2026-12-09.

## 1. Tujuan dan batas

Pengelola Atlas mempunyai akun Pengguna yang memakai akun GoPay yang sama dengan
penerimaan pembelian Kredit. Merchant Atlas dapat memakai koneksi akun internal
tersebut tanpa login kedua, penyalinan sesi, atau pembuatan koneksi duplikat.

Hubungan yang diizinkan:

```text
Koneksi GoPay A — tetap milik Pengguna internal X
├── Merchant Pengguna X
└── Merchant Atlas — hubungan dipilih dan disimpan oleh Admin
```

- Hanya Admin dapat menetapkan/mengganti sumber koneksi Merchant Atlas.
- Satu Merchant Atlas memakai satu sumber pada satu waktu: koneksi khusus Atlas
  atau satu koneksi Pengguna internal yang ditunjuk.
- Beberapa Merchant Pengguna yang sama tetap boleh memakai koneksi miliknya.
- Tidak ada sharing antar-Pengguna, akses Pengguna ke koneksi khusus Atlas, atau
  hak Admin untuk melakukan OTP/reconnect atas nama Pengguna internal.
- Tidak mengubah kontrak pembayaran publik/integrasi, biaya, expiry, finalitas,
  namespace deduplikasi, ataupun kepemilikan dana.
- Dokumen ini hanya rencana. Tidak menjalankan migrasi, login provider, pembayaran
  live, perubahan konfigurasi Merchant, ataupun perubahan data saat penyusunannya.

## 2. Alur Admin yang dituju

### Memilih koneksi internal

1. Buka Merchant Atlas → Sumber koneksi.
2. Pilih **Koneksi khusus Atlas** atau **Koneksi akun internal**.
3. Untuk akun internal, cari Pengguna melalui email menggunakan pencarian Admin
   yang sudah tersedia, lalu pilih satu akun secara eksplisit. Pencarian tidak
   otomatis menjadikan hasil pertama sebagai akun internal.
4. Baca daftar koneksi GoPay milik akun terpilih, pilih satu, lalu tampilkan:
   email pemilik, identitas Merchant/outlet provider yang tersedia, kondisi sesi,
   kondisi feed, dan pratinjau Merchant Pengguna yang memakainya. Daftar panjang
   tetap dibatasi/dipaginasi.
5. Tampilkan konfirmasi bahwa ini akun yang dikendalikan pengelola Atlas, dana
   pembelian Kredit menuju akun GoPay terkait, dan gangguan sesi berdampak pada
   kedua penggunaan. Wajib isi alasan perubahan untuk audit.
6. Simpan seluruh konfigurasi Merchant Atlas secara atomik. Pilihan di form belum
   menjadi izin yang berlaku sebelum penyimpanan berhasil.

**Penunjukan internal:** untuk versi awal tidak menambah role Pengguna, menu
allowlist global, atau sistem undangan. Pemilihan dan konfirmasi Admin saat
menyimpan Merchant Atlas merupakan penunjukan eksplisit koneksi internal. Ini
pernyataan operasional Admin, bukan bukti otomatis bahwa Admin menguasai akun.

### Setelah tersimpan

- Kartu koneksi menunjukkan sumber, email pemilik internal, kondisi sesi/feed,
  dan penanda **Dipakai bersama akun internal**.
- Jika perlu OTP/reconnect: arahkan pengelola membuka akun Pengguna internal;
  jangan memasang form autentikasi Admin dengan ID koneksi Pengguna.
- Sediakan Ganti sumber koneksi dan pilihan kembali ke koneksi khusus Atlas.
- Pada halaman koneksi Pengguna internal, tampilkan **Juga digunakan oleh Merchant
  Atlas** dan peringatan dampak reconnect. Jangan membuka daftar pembeli Kredit.
- Nama/QRIS/kontak Merchant Atlas tidak otomatis disalin dari Merchant Pengguna.
  QRIS tetap dipilih/dikonfirmasi secara terpisah. Jangan memakai copy lama yang
  menyiratkan QRIS tidak boleh berasal dari akun yang juga dipakai Pengguna.

### Penggantian sumber

- Perubahan koneksi, QRIS, atau filter outlet Merchant Atlas ditolak selama
  Merchant Atlas mempunyai pembayaran `pending`/`verifying`, sebagaimana pengaman
  sekarang. Backend wajib memeriksa ulang, tidak mempercayai state form.
- Pembayaran biasa milik Pengguna internal tidak perlu dihentikan hanya karena
  Merchant Atlas berpindah sumber; keduanya tetap memakai snapshot masing-masing.
- Melepas hubungan berarti mengganti ke sumber lain yang valid, bukan menghapus
  koneksi Pengguna. Tidak menyediakan tombol hapus koneksi atau transfer pemilik.
- Membatalkan form tidak mengubah hubungan. Jika respons simpan hilang, baca ulang
  konfigurasi tersimpan; jangan membuat koneksi provider baru secara otomatis.

## 3. Rekomendasi aturan operasional untuk disetujui

| Kondisi | Perilaku yang direncanakan |
| --- | --- |
| Pemilik internal terverifikasi, selesai onboarding, tidak dibekukan; sesi ready dan feed tidak ditolak | Boleh dipilih untuk sumber baru. Ready bukan jaminan kepemilikan QRIS atau keberhasilan pembayaran. |
| Sesi perlu reconnect / scope tidak lengkap | Tidak boleh membuat hubungan baru; sumber tersimpan tetap ditampilkan dengan arahan pemulihan. |
| Feed mengalami gangguan sementara | Tampilkan peringatan, bukan klaim logout. Jangan menciptakan koneksi kedua sebagai fallback. |
| Akun internal dibekukan setelah hubungan aktif | Tolak pembelian Kredit baru melalui sumber itu; hubungan tetap tersimpan, transaksi yang sudah diterima tetap diselesaikan. |
| Akun internal hanya diblokir membuat transaksi biasa | Tidak otomatis mematikan pembelian Kredit Merchant Atlas; blokir transaksi berbeda dari pembekuan akses. |
| Pembeli Kredit dibekukan | Guard pembeli yang sekarang tetap berlaku. |
| Retry pembuatan yang sudah terikat key | Kembalikan transaksi asal sesuai guard autentikasi pembeli; jangan memperlakukan retry sebagai pembelian baru atau memindahkan koneksinya. |
| Semua Merchant Pengguna pada koneksi diarsipkan | Tidak memutus Merchant Atlas; siklus hidup koneksi tidak bergantung pada satu Merchant Pengguna. |
| Sesi GoPay dirotasi/reconnect oleh pemilik | ID koneksi, pemilik, dan scope akun sama tetap; sesi baru dipakai kedua penggunaan, hasil worker lama tetap difencing. |

**QRIS:** validasi payload dan informasi scope yang memang dapat diperiksa.
Ketidaksesuaian yang terbukti ditolak; jangan menganggap nama toko atau token
siap sebagai bukti kepemilikan. Jika identitas QRIS tidak dapat dipetakan ke
identitas feed secara andal, nyatakan batas pemeriksaan dan minta konfirmasi
Admin serta uji penerimaan berizin sebelum mengaktifkan penggunaan riil.

## 4. Rancangan data dan otorisasi

### Satu koneksi asli, satu hubungan Merchant Atlas

- Pertahankan `provider_connections.id`, `user_id`, dan `owner_kind` milik asli.
- `merchants.connection_id` Merchant Atlas langsung menunjuk koneksi asli itu.
- Tambahkan penanda sumber Merchant Atlas, misalnya `connection_source` dengan
  nilai `dedicated` / `internal_user`. Penanda hanya sah untuk konfigurasi Atlas;
  tidak memberikan izin sharing kepada Merchant Pengguna.
- Pemilik internal diturunkan dari koneksi yang tersimpan. ID pemilik yang dikirim
  form hanya untuk validasi kecocokan pemilihan, bukan otoritas menentukan pemilik.
- Tidak perlu tabel ACL serbaguna atau tabel sesi bersama: hubungan singleton
  Merchant Atlas merupakan izin penggunaan terbatas yang diaudit.

### Pengaman database

Migrasi baru, tanpa mengedit migrasi historis, memperbarui
`enforce_merchant_connection_owner()` agar hanya menerima tiga kasus:

1. Merchant Pengguna → koneksi milik Pengguna yang sama.
2. Merchant Atlas sumber dedicated → koneksi milik Atlas.
3. Merchant Atlas sumber internal_user → koneksi Pengguna yang dipilih eksplisit.

Kasus Pengguna A → koneksi Pengguna B atau koneksi Atlas tetap ditolak, termasuk
melalui penulisan langsung yang melewati form. Penanda sumber dan hubungan harus
konsisten. Kepemilikan koneksi tidak boleh berubah untuk mengakali hubungan;
review/tegakkan immutability pemilik yang diperlukan oleh invariant ini.

Baris Merchant Atlas lama mendapat sumber dedicated. Tidak ada pemindahan
koneksi, penulisan ulang pembayaran, ledger, konsumsi provider, atau byte event.

### Modul pemilihan koneksi Atlas

Pusatkan aturan sumber/kepemilikan/kesiapan pada modul koneksi Merchant Atlas
dengan interface kecil untuk membaca kandidat, menyimpan hubungan, dan memeriksa
kelayakan pembelian baru. Jangan menyebar pengecualian lintas pemilik ke seluruh
query Pengguna atau membuat resolver yang membolehkan semua koneksi.

Kesiapan tampilan dan validasi pembuatan memakai aturan yang konsisten, tetapi
otorisasi perubahan tetap khusus Admin dan validasi pembuatan tetap atomik.

## 5. Kontrak backend dan perlindungan data

Path/field berikut adalah usulan implementasi untuk review, bukan endpoint baru
yang sudah tersedia:

- Gunakan pencarian Pengguna Admin yang sudah ada.
- Tambahkan pembacaan kandidat terbatas, misalnya
  `GET /api/v1/admin/users/{id}/provider-connections`, dengan proyeksi khusus:
  ID, provider, email/ID pemilik, scope Merchant/outlet, kondisi sesi/feed,
  alasan ketidaklayakan, dan ringkasan pemakaian. Tanpa token, OTP, cookie,
  nomor telepon login, respons upstream, atau diagnostik transaksi mentah.
- Perluas GET/PUT `/api/v1/admin/atlas-merchant` dengan sumber koneksi dan
  ringkasan pemilik. PUT memvalidasi ulang pemilik, scope, kesiapan, kondisi
  transaksi aktif, serta alasan/konfirmasi Admin dalam satu commit dengan audit.
- Proyeksi koneksi Pengguna mendapat boolean seperti `used_by_atlas`, bukan akses
  ke Merchant Atlas, daftar pembeli, atau konfigurasi penerimaan Kredit.
- Guard sesi Admin, Origin, revalidasi sesi saat commit, dan batas input mengikuti
  pola yang sudah ada. API key atau sesi Pengguna tidak dapat memilih sumber Atlas.
- Endpoint autentikasi Admin tetap menolak reconnect koneksi Pengguna; endpoint
  Pengguna tetap hanya menerima koneksi miliknya, walau sekarang dipakai Atlas.
- Audit mencatat ID koneksi/pemilik/sumber lama dan baru serta alasan, tanpa
  kredensial. Membaca ulang tidak menambah audit perubahan. Penyimpanan ulang
  tidak membuat koneksi atau pekerjaan polling tambahan.

**Isolasi data memerlukan pemeriksaan khusus:** diagnostik koneksi bersama dapat
memuat transaksi pembelian Kredit milik Pengguna lain. Pada koneksi yang dipakai
Atlas, jangan tampilkan daftar record feed mentah melalui endpoint Pengguna,
API integrasi, detail transaksi, atau diagnostik tersimpan setelah hubungan
dilepas. Gunakan ringkasan kesehatan tersanitasi untuk pemilik koneksi; bukti per
pembayaran tetap hanya dapat dibaca oleh pihak yang berhak atas pembayaran itu.
Jangan menganggap filter `connection.user_id == payment.user_id` sudah cukup.

## 6. Pembayaran, worker, dan konkurensi

- `ReadAtlas`, ketersediaan pembelian Kredit, serta pembuatan pembelian saat ini
  menyaring `connection.owner_kind='atlas'`. Ubah hanya jalur Atlas agar mengenali
  dua sumber yang sah. Query Merchant Pengguna tetap ketat pada pemiliknya.
- Pembayaran menyimpan ID koneksi asli, bukan alias atau ID koneksi bayangan.
- Pertahankan satu job polling/lease/refresh per ID koneksi, dengan rentang
  pencarian yang mencakup pembayaran pelanggan dan pembelian Kredit aktif.
- Alokasi total tetap bersama pada ID koneksi yang sama. Pembayaran biasa dan
  pembelian Kredit dengan pokok sama tidak boleh mendapat total aktif sama.
- Bukti provider tetap hanya dapat dikonsumsi sekali pada namespace
  `(provider, connection_id, provider_transaction_id)` lintas kedua jenis.
- Settlement tetap memakai pemilik pembayaran: biaya pembayaran biasa dipotong
  dari Pengguna pembuat pembayaran; pembelian Kredit menambah Kredit pembeli,
  bukan otomatis pemilik koneksi. Merchant Atlas tetap tidak mengirim webhook
  eksternal seperti Merchant Pengguna.
- Worker membuka kredensial memakai identitas pemilik koneksi asli agar enkripsi
  dan refresh tidak memakai identitas pembeli atau pemilik Merchant Atlas.
- Gangguan ditampilkan di kartu Admin dan notifikasi koneksi pemilik yang sudah
  ada. Tidak perlu sistem inbox Admin baru pada versi awal.
- Review urutan lock antara akun pembeli, akun pemilik internal, Merchant, koneksi,
  job, freeze, pergantian sumber, dan ledger. Jangan menambahkan lock pemilik
  internal setelah lock pembeli secara sembarang: dua pembeli dan worker pada
  koneksi bersama dapat membentuk deadlock. Tetapkan urutan konsisten dan uji
  balapan freeze/save/create/settlement. Pemeriksaan kelayakan tidak boleh hanya
  terjadi pada request pratinjau UI.

## 7. Area kode yang diperkirakan terdampak

| Area | File/acuan utama |
| --- | --- |
| Migrasi hubungan pemilik/sumber dan proyeksi privat | `internal/operations/migrations/` (migrasi baru setelah yang terbaru saat implementasi) |
| Pilihan sumber dan penyimpanan Merchant Atlas | `internal/merchant/atlas.go`, `internal/merchant/merchant.go` |
| Proyeksi koneksi dan penanda pemakaian Atlas | `internal/merchant/read.go` |
| Guard reconnect tetap terisolasi | `internal/merchant/provider_sessions.go`, `internal/httpapi/provider_auth.go` |
| Pembacaan kandidat, mutasi Admin dan audit | `internal/admin/`, `internal/httpapi/admin.go` |
| Kesiapan dan pembuatan pembelian Kredit | `internal/payment/purchase.go`, `internal/payment/payment.go` |
| Polling, deduplikasi, settlement bersama | `internal/payment/worker.go` (utamakan pembuktian ulang; ubah hanya jika diperlukan) |
| Proyeksi diagnostik/privasi | View `payment_details`, `provider_connection_details`, serializer terkait |
| UI Admin dan data frontend | `web/src/components/atlas-merchant.tsx`, `web/src/lib/admin.ts`, `web/src/lib/merchant.ts` |
| UI pemilik internal | `web/src/components/provider-connection.tsx` dan halaman koneksi |
| Kontrak dan operasi | `docs/openapi.yaml`, `docs/provider-sessions.md`, dokumentasi Merchant Atlas/pembelian Kredit |

Ini memperluas aturan kepemilikan yang didokumentasikan sekarang, khusus untuk
penggunaan oleh Merchant Atlas; bukan membatalkan fencing, GoPay-only, atau
namespace settlement pada ADR 0001/0002/0004. Saat implementasi disetujui, catat
keputusan baru melalui ADR dan perjelas pengecualian pada `GLOSSARY.md` mengikuti
workflow domain docs. Jangan mengubah keputusan historis diam-diam.

## 8. Tahapan implementasi yang diusulkan

Tiket eksekusi tersedia pada `issues/01`–`05`, dikerjakan berurutan.

1. **Aturan sumber, migrasi, dan kontrak data.** Tetapkan invariant dan error,
   migrasi aditif, proyeksi aman, serta tes database/otorisasi.
2. **Backend pemilihan Admin dan jalur pembelian Kredit.** Pemilihan kandidat,
   penyimpanan diaudit, kesiapan, freeze, dan retry; tes transaksi nyata.
3. **Pembuktian satu koneksi.** Tes gabungan allocator, worker, refresh/fencing,
   settlement dua jenis, restart, privasi, dan konkurensi. Perbaiki hanya celah
   yang dibuktikan; jangan refactor umum provider.
4. **UI Admin dan penanda Pengguna.** Sumber dedicated/internal, pemilihan akun,
   konfirmasi, status pemulihan, dan kondisi terkunci. Tes browser terarah serta
   review mobile/desktop dan keyboard.
5. **Verifikasi akhir dan panduan cutover.** Dokumentasi, regresi lintas jalur
   terkait, dan bukti sebelum fitur dinyatakan siap.

Tahapan ini berurutan; bukan instruksi menjalankan agen paralel. Nomor tiket
ditentukan setelah rencana disetujui agar tidak berbenturan dengan pekerjaan lain.

## 9. Pengujian dan kriteria selesai

Ini perubahan backend/keuangan, bukan tiket UI-only. Tes backend terarah memang
diperlukan; hindari mengulang full suite pada setiap tahap. Jalankan typecheck/
build frontend pada tahap frontend dan tes browser yang terdampak. Pada tahap
akhir jalankan verifikasi terpadu terkait; full suite satu kali sebelum merge/
rilis jika itu gate repo, bukan setiap edit. Tidak perlu load test 1.000 transaksi
ulang kecuali ada perubahan scheduler/indikasi regresi yang konkret.

- [x] Migrasi mempertahankan konfigurasi dedicated, pembayaran, ledger, dan event
  lama; hubungan lintas Pengguna tetap ditolak oleh database dan backend.
- [x] Hanya sesi Admin sah dapat memilih sumber; ID pemilik yang dipalsukan,
  koneksi asing pada endpoint Pengguna, API key, sesi habis, dan Origin salah ditolak.
- [x] Memilih koneksi existing tidak memanggil login/OTP, menyalin token, atau
  menambah row koneksi. Batal dan respons simpan hilang tidak membuat hubungan ganda.
- [x] Dua permintaan bersamaan, pembayaran biasa dan pembelian Kredit, memakai
  satu connection ID dengan total aktif berbeda dan satu jalur polling bersama.
- [x] Satu record provider hanya menyukseskan satu pembayaran lintas jenis;
  biaya/penambahan Kredit dibukukan sekali kepada akun yang tepat, termasuk retry
  dan restart. Webhook pelanggan tidak tertukar dengan pembelian Kredit.
- [x] Satu refresh memperbarui koneksi bersama; hasil versi/lease lama tidak commit.
  Admin tidak bisa menggunakan endpoint auth-nya untuk reconnect koneksi Pengguna.
- [x] Source switch berlomba dengan create tidak memindahkan transaksi aktif.
  Freeze pemilik/pembeli, settlement, dan create diuji tanpa deadlock atau hasil
  parsial; transaksi aktif tetap selesai meskipun pemilik internal dibekukan.
- [x] Pergantian koneksi ditolak ketika Merchant Atlas aktif, tetapi perubahan
  metadata yang sebelumnya diizinkan tidak ikut diblokir tanpa alasan.
- [x] Pengguna lain tidak memperoleh identitas pemilik internal, koneksi, secret,
  diagnostik, atau transaksi pembeli lain melalui top-up, history, API, atau webhook.
  Pemilik internal juga tidak mendapat daftar pembelian Kredit pihak lain lewat
  diagnostik feed, termasuk setelah hubungan dilepas.
- [x] UI existing dedicated tetap bekerja; akun internal terpilih, error pencarian,
  kandidat tidak siap, koneksi perlu reconnect, dan pergantian sumber dipahami
  tanpa membuka rincian teknis. Penanda Pengguna tidak membocorkan data pembeli.
- [x] QRIS yang jelas tidak cocok ditolak; batas pembuktian identitas dan hasil
  fixture/live dilaporkan jujur, tidak dianggap sertifikasi kepemilikan otomatis.

Gunakan pola tes yang ada di `tests/credit_purchase_test.go`,
`tests/merchant_management_test.go`, `tests/provider_session_test.go`,
`tests/provider_worker_test.go`, `tests/settlement_test.go`, dan
`tests/account_restriction_test.go`; tambah skenario lintas fitur khusus hubungan
ini. Pilih tes browser Merchant Atlas, koneksi, dan pembelian Kredit yang benar-benar
berubah. Fixture provider cukup untuk otomatisasi; uji live perlu izin baru dan
pemilik standby, bukan bagian aksi otomatis saat implementasi.

## 10. Cutover aman dari dua koneksi akun GoPay yang sama

1. Backup database dan kunci enkripsi. Deploy migrasi dan kode yang sudah lolos
   pengujian; konfigurasi lama tetap dedicated sampai Admin menyimpan perubahan.
2. Pastikan tidak ada pembelian Kredit aktif di Merchant Atlas pada koneksi lama.
   Baca kondisi aktual, bukan hanya menunggu durasi nominal.
3. Pilih koneksi internal existing dan konfirmasi kecocokan QRIS/scope. Jangan
   membuat koneksi internal baru hanya demi pindah sumber.
4. Pertahankan koneksi lama dan riwayatnya; jangan otomatis menggabungkan konsumsi,
   memindahkan pembayaran lama, atau mengganti pemilik token.
5. Jelaskan bahwa bukti historis pada dua connection ID belum memiliki deduplikasi
   global berdasarkan akun GoPay. Jangan menawarkan replay/rekonsiliasi lintas
   koneksi lama secara otomatis; cek overlap waktu jika ada pembayaran tertunda
   atau permintaan pemeriksaan manual. Sharing mencegah duplikasi untuk pemakaian
   ke depan pada ID bersama, bukan membetulkan sejarah koneksi duplikat.
6. Dengan izin pemilik, buktikan satu pembayaran pelanggan dan satu pembelian
   Kredit pada koneksi bersama; catat hasil dan pembukuan, tanpa menyamakan tes
   fixture dengan pembayaran live.
7. Untuk kembali ke dedicated, tunggu pembelian Kredit aktif selesai lalu pilih
   sumber dedicated yang valid. Jangan menjalankan versi aplikasi lama yang tidak
   memahami sumber internal selama konfigurasi masih menggunakannya; jangan
   rollback dengan menghapus migrasi, database, atau riwayat.

## 11. Poin review sebelum implementasi

Alur utama sudah disepakati. Detail baru berikut adalah rekomendasi dalam rencana
ini dan perlu disetujui bersama, bukan diasumsikan sudah berlaku:

1. Penunjukan internal cukup melalui pemilihan/konfirmasi Admin di Merchant Atlas,
   tanpa role atau allowlist global terpisah.
2. Pembekuan pemilik internal menutup pembelian Kredit baru melalui sumber itu,
   tetapi tidak menghentikan settlement aktif; blokir transaksi biasa tidak
   otomatis menghentikan Merchant Atlas.
3. Pemilik koneksi mendapat ringkasan kesehatan dan penanda dipakai Atlas, bukan
   daftar record feed yang dapat membocorkan pembelian Kredit pihak lain.
4. Versi awal hanya mengganti sumber ketika Merchant Atlas tidak mempunyai
   transaksi aktif; tidak menambah pause/drain atau perpindahan live otomatis.

Persetujuan mencakup keempat poin di atas. Catatan hasil eksekusi ada pada tiket.

## 12. Hasil implementasi offline

Selesai 2026-12-09. Matriks kriteria ke tes/perintah/hasil dan batas pembuktian
ada pada `docs/atlas-shared-verification.md`; panduan cutover/rollback pada
`docs/atlas-shared-connection.md`. Checklist di atas menandai bukti fixture dan
implementasi, bukan uji GoPay live. Validasi QRIS struktural/CRC tetap berlaku;
identitas akun tujuan lintas issuer tidak disertifikasi otomatis dari scope
Merchant GoPay. Tidak dilakukan cutover development/produksi, migrasi data
destruktif, login/OTP/pembayaran live, commit, atau push.
