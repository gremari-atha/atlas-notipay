# UX dashboard — catatan implementasi

> **Catatan penerimaan:** UX-01–11 di bawah adalah riwayat penyelesaian teknis,
> bukan penerimaan desain oleh pengguna. Desain kemudian ditolak pada review UX.
> Arah yang disetujui dan penerapannya pada seluruh halaman Pengguna/Admin dicatat
> terpisah pada [Dashboard kontekstual](dashboard-merchant-contextual.md).

Pelaksanaan mengikuti [spec](../.scratch/ux-dashboard/spec.md) dan
[tracker](../.scratch/ux-dashboard/implementation.md). **UX-01–11 selesai**;
gabungan akhir 85/85 dan outage tambahan 2/2 lulus. Belum dideploy.

## UX-01 — baseline

Sumber awal `f08ab47`. Baseline stack terisolasi lulus 7/7 tes browser, termasuk
keadaan baca operasional dan audit aksesibilitas Pengguna. Screenshot di
`evidence/ux-dashboard/01/before/`; blueprint ada pada tracker. Percobaan pertama
terhenti oleh timeout tool dan diulang, bukan dianggap hasil lulus.

## UX-02 — keterbacaan

Tanggal ditampilkan sebagai `4 Desember 2026, 14.30 WIB` dengan formatter bersama
`web/src/lib/date-format.ts`. Diagnostik/audit yang memerlukan detik tetap
memakainya. Zona waktu presentasi selalu Asia/Jakarta; timestamp/clock server
dan aturan expiry tidak diubah. Tanggal tidak tersedia dan invalid berbeda.

Aksi Pengguna menjadi **Buat pembayaran**, hasilnya **Tautan pembayaran**.
Pemulihan respons hilang menyebut pembayaran/pembelian yang sama, bukan meminta
Pengguna mengelola key. Mekanisme retry dan key tetap sama.

Regresi pembayaran, riwayat, dan dashboard: 15/15 lulus pada stack sintetis;
typecheck/build lulus. Bukti di `evidence/ux-dashboard/02/after/`. Hasil verifikasi
tambahan dan progres final selalu merujuk tiket; fixture bukan provider live.

## UX-03 — penelusuran Transaksi

Desktop menggunakan tabel; layar sempit menampilkan sel berlabel tanpa membuat
duplikat link. Filter Merchant memuat seluruh konfigurasi, termasuk arsip.
Periode berarti tanggal dibuat menurut WIB; rentang kalender menyertakan hari
terakhir. Preset menjadi timestamp tetap dalam URL saat diterapkan. Rentang jam
lama dipertahankan jika tidak diedit. Hapus filter mengulang halaman pertama.
Jumlah ditampilkan hanya jumlah halaman, bukan total global.

Tes utama 5/5, tambahan Merchant/navigasi 7/7, dan rerun filter 5/5 lulus.
Satu skenario tambahan sempat salah menggabungkan cursor dari filter lain;
server menolak dengan benar, lalu skenario diperbaiki. Bukti visual 360/768/1440
di `evidence/ux-dashboard/03/after/`.

## UX-04 — ringkasan dan pembayaran

Masalah koneksi, saldo yang perlu diisi, ketiadaan Merchant aktif, dan blokir
transaksi tampil sebelum metrik. Ringkasan tetap memakai angka seluruh waktu
dari server, terpisah dari lima pembayaran terbaru.

Detail pembayaran aktif mengarahkan salin/bagikan lalu pantau status otomatis.
Riwayat tidak diberi label baru dibuat; pembayaran final tetap melarang penggunaan
QRIS historis. Respons hilang dapat dipulihkan setelah reload melalui operasi
yang sama. Clipboard ditolak memberi jalur salin manual, bukan status sukses.
Checkout menampilkan petunjuk jangan membayar ulang saat pengecekan berjalan.
Clock, status finansial, dan redirect tidak diubah.

19 tes pembayaran/dashboard/navigasi lulus; dashboard visual final 1/1 lulus
setelah assertion struktur tabel dan padding diperbarui. Build/typecheck lulus,
axe tiga viewport terang/gelap lulus. Bukti final di `evidence/ux-dashboard/04/final/`.

## UX-05 — penyiapan dan Merchant

Onboarding dan editor menggunakan kelompok Identitas/kontak, QRIS/Koneksi
provider, serta Pengaturan lanjutan. Nilai lanjutan tetap dikirim saat tertutup;
kesalahan field membuka kelompok. Unggah gambar ditempatkan sebelum alternatif
teks, dan dekode bukan bukti kepemilikan. Bantuan token tidak mengarang prosedur
portal yang belum diverifikasi.

Merchant dapat dicari menurut nama/kode dan difilter aktif/arsip. Satu editor
menjaga filter dan fokus; simpan tidak lagi reload seluruh halaman. Konfigurasi
tersimpan menawarkan pembayaran terkontrol opsional, bukan syarat masuk dashboard.
Tes utama auth/QRIS/Merchant/dashboard 14/14 lulus. Screenshot awal penyiapan
historis ada di `evidence/30/onboarding-{360,1440}.png`; baseline Merchant di
`evidence/ux-dashboard/01/before/`. Verifikasi tambahan editor dicatat pada tiket.

Tambahan onboarding 3/3 dan Merchant/editor 2/2 lulus tanpa skip; build/typecheck
lulus. Bukti final tanpa secret di `evidence/ux-dashboard/05/final/`.

## UX-06 — Kredit

`/kredit` dan `#isi` membuka Beli Kredit, `#pembelian` Riwayat pembelian,
`#riwayat` Mutasi Kredit; hash lain memakai default. Saldo layanan selalu ada
di atas tab. Draf nominal dan intent pembelian tidak ikut unmount tab. Draf
nominal biasa dan intent belum pasti dipisah; reload memulihkan milik akun yang
sama. Nominal cepat melengkapi input manual, bukan menggantikan validasi server.
Riwayat pembelian memakai tabel/item dan detail kembali ke tab asal. Mutasi
menjelaskan perubahan saldo dan tetap menyebut batas 100 posting terbaru.

Regresi menemukan selector orientasi registry yang tidak sesuai Base UI terpasang
dan state hash tertinggal pada navigasi fragment native. Keduanya diperbaiki dan
dikunci dengan assertion panel width/arah dan tab terpilih. Final 2/2 lulus,
pembelian/navigasi juga lulus; rincian run gagal/rerun ada pada tiket. Bukti di
`evidence/ux-dashboard/06/complete/` dan `06/verified/purchases/`.

## UX-07 — koneksi dan API key

Kondisi koneksi menjelaskan dampak serta pengecekan terakhir, tanpa menganggap
simpan token sebagai pemulihan. Koneksi bersama dan AKUN SAMA tetap; identitas
kredensial berada di rincian. Tidak ada tes provider live baru.

API key menggunakan daftar ringkas dan form saat dibutuhkan. Secret baru tampil
terpisah dari form, sehingga menutup form tidak menghilangkannya. Peringatan
meninggalkan/reload aktif sampai diakui. Salin gagal tetap menyediakan kolom
manual; secret tidak masuk penyimpanan browser. Cabut tetap memakai konfirmasi.

Suite koneksi/key/notifikasi/retensi/Pengguna 7/7 lulus; build/typecheck dan axe
tiga viewport terang/gelap lulus. Bukti tanpa secret di `evidence/ux-dashboard/07/after/`.

## UX-08 — pesan dan kegagalan webhook

Menu Kegagalan webhook menunjukkan pengiriman gagal final, bukan seluruh
aktivitas webhook atau kegagalan pembayaran. Nama Merchant yang tidak disediakan
endpoint tidak ditebak; ID sumber dan tautan transaksi tetap tersedia. Rincian
run/upaya dapat dibuka, dan kembali dari transaksi memulihkan daftar asal.

Notifikasi panjang memiliki pratinjau dan Baca pesan lengkap melalui keyboard.
Membaca pesan tidak menyelesaikan insiden. Perbaikan konfigurasi maupun replay
tidak menghapus kegagalan historis. Replay tetap memakai intent yang sama ketika
respons hilang; aturan event dan status pembayaran tidak berubah.

14 tes utama lulus; rebuild final Admin/inbox 8/8 lulus. Satu skip visual dan
satu assertion/build antara dicatat pada tiket, bukan diabaikan. Bukti final
di `evidence/ux-dashboard/08/final/`; build/typecheck lulus.

## UX-09 — investigasi Admin

Transaksi, Pengguna, Audit dan daftar operasional memakai tabel desktop/item
mobile. Filter dan cursor disimpan dalam URL; Operasional memakai prefix per
kelompok agar filter koneksi/webhook/pekerjaan tidak saling menimpa. Cursor
tetap opaque. Reload pada cursor tunggal disebut halaman lanjutan, bukan nomor
halaman yang ditebak. Filter baru kembali ke awal.

Audit memiliki pilihan tindakan berbahasa Indonesia; kode tepat tetap tersedia
di lanjutan dan kode asli/alasan pada rincian. Kode baru yang belum dikenal
ditampilkan jujur. Tidak ada total global, sorting baru, atau janji heartbeat
provider dari daftar pekerjaan tersimpan.

Suite final 16/16 tanpa skip; build/typecheck dan axe lulus. Bukti tiga viewport
di `evidence/ux-dashboard/09/after/lists/`; Admin terang/gelap di `09/after/admin/`.

## UX-10 — tindakan Admin

Pemberian menampilkan penerima, jumlah dan pilihan pesan sebelum submit; alasan
internal tetap terpisah dari pesan inbox. Hasil tersimpan menyediakan tautan
Pengguna dengan rantai kembali. Batch menyebut lingkup dan jumlah per penerima,
sedangkan progres dan rincian hasil tetap dapat diperiksa setelah halaman ditutup.

Penyesuaian memisahkan penerima/perubahan saldo, dasar koreksi dan pemeriksaan
pembelian. Blokir transaksi dan pembekuan akses memiliki dampak berbeda serta
konfirmasi dengan identitas sasaran. Batal tidak mengirim mutasi. Membuka
pembekuan tidak memulihkan sesi lama.

Merchant Atlas dan pengaturan global memakai section tugas. Aturan koneksi
persisten/AKUN SAMA, kunci transaksi aktif, versi pengaturan dan pemulihan respons
hilang tetap memakai prosedur lama. Tidak mengubah posting atau finalitas.

Suite 8 file 16/16 lulus tanpa skip; build/typecheck dan axe lulus. Form/hasil
diambil pada 360/768/1440 terang/gelap di `evidence/ux-dashboard/10/after/`.

## UX-11 — gabungan dan penutupan

Regresi lintas fitur dijalankan dengan daftar file eksplisit pada stack terisolasi.
Review akhir menambah pengaman navigasi SPA untuk secret API key (di samping
reload), serta menyamakan batas cursor berprefix Admin dengan cursor biasa.
Run sesudah rebuild memeriksa perubahan terakhir dan dua skenario outage shell/
checkout. Runtime, inspeksi screenshot, dan uji kegunaan manusia tidak disamakan.

Konfirmasi pembatasan juga menutup dialog sebelum validasi supaya alasan kosong
terlihat pada form. Regresi akhir konfirmasi/key 4/4 lulus setelah rebuild;
`/tmp/opencode/ux-11-confirmed.log`. Build produksi dan typecheck terakhir lulus
(`ux-11-build-confirmed.log`). Regresi blocker/cursor/navigasi/Admin 18/18 dan
outage shell/checkout 2/2 tanpa skip lulus di `ux-11-verified.log`. Run luas awal
83 lulus/1 gagal karena tes blocker baru memakai build sebelum penambahannya.
Pengulangan sumber beku pertama berhenti pada startup DB fixture sebelum tes;
retry tanpa perubahan backend lulus **85/85 tanpa skip** dalam 6,5 menit.
Log akhir `/tmp/opencode/ux-11-complete-retry.log`; bukti gabungan final
`evidence/ux-dashboard/11/complete/`. Kegagalan startup tidak terulang pada retry;
penyebab persis belum dipastikan, bukan dianggap perubahan backend terselesaikan.

### Reproduksi gabungan

```sh
npm --prefix web run typecheck
npm --prefix web run build
UX_EVIDENCE_ROOT=../docs/evidence/ux-dashboard/11/complete \
  ADMIN_EVIDENCE_STAGE=after TEST_SINGLE_STAGE=1 \
  node web/scripts/test-stack.mjs \
  date-format.spec.ts navigation.spec.ts auth.spec.ts google.spec.ts \
  password-reset.spec.ts ui.spec.ts landing.spec.ts admin.spec.ts \
  admin-settings.spec.ts admin-operations.spec.ts dashboard.spec.ts \
  user-dashboard.spec.ts payment.spec.ts payment-history.spec.ts merchant.spec.ts \
  qris-image.spec.ts api-key.spec.ts webhook.spec.ts notification.spec.ts \
  retention.spec.ts credit-purchase.spec.ts credit-adjustment.spec.ts \
  admin-credit-grant.spec.ts account-restriction.spec.ts zz-admin-credit-batch.spec.ts
```

Untuk dua pemeriksaan outage tambahan, gunakan
`TEST_OUTAGE_GREP='session outage|checkout service errors'` pada harness yang sama. Daftar file selalu
eksplisit; suite backend penuh, restart/load/kapasitas bukan bagian tugas UX.

### Batas hasil

- Backend, migrasi, kontrak API, tarif, ledger, settlement dan otorisasi tidak
  diubah. Nilai dalam form uji hanya konfigurasi fixture terisolasi yang dipulihkan.
- Runtime memakai PostgreSQL/API/worker dengan provider sintetik. Fixture baca
  UI hanya untuk data panjang, paging dan keadaan loading/error, bukan memaksa
  saldo/status finansial menjadi sukses.
- Inspeksi visual/axe/keyboard tersedia pada 360/768/1440 dan tema terang/gelap;
  [indeks bukti](evidence/ux-dashboard/README.md) membedakan final dari percobaan
  antara yang gagal. Screenshot tidak mengukur kecepatan atau pemahaman manusia.
- Tidak ada uji kegunaan manusia, verifikasi provider live, load test, deployment,
  commit atau push pada pekerjaan ini. Tidak ada klaim persentase peningkatan.
- Batas 100 mutasi Kredit Pengguna, ketersediaan nama Merchant pada endpoint
  webhook, dan ketiadaan panduan portal token terverifikasi tetap dinyatakan jujur.
