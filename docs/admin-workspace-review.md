# Dashboard Admin — tiket 32

## Pembaruan UX — 4 Desember 2026

Bagian berikut melanjutkan tiket 32 tanpa mengganti bukti historisnya. Hasil
runtime/visual baru dirangkum pada [catatan UX](ux-dashboard.md).

- Transaksi, Pengguna, Audit, Koneksi, Run webhook, pekerjaan dan daftar batch
  memakai tabel desktop/item mobile berlabel. Nominal rata kanan; identitas
  panjang membungkus. Snapshot/diagnostik tetap tersedia di rincian.
- Filter/cursor daftar investigasi disimpan dalam URL. Operasional menggunakan
  prefix `connection_`, `webhook_`, `job_`, `batch_` agar kelompok independen.
  Back/reload menyinkronkan kontrol. Filter baru menghapus cursor. Halaman yang
  dibuka langsung dari cursor disebut halaman lanjutan; tidak ada total/nomor
  global yang ditebak. Daftar batch masih semua batch, bukan filter gagal palsu.
- Audit menampilkan label Indonesia dan pilihan tindakan; kode tepat tersedia
  di **Filter audit lanjutan**, kode asli/hasil/alasan di **Kode dan alasan audit**.
  Tindakan baru yang belum dikenal memiliki fallback eksplisit.
- Form pemberian memisahkan jumlah/alasan internal dari pesan inbox opsional,
  menampilkan ringkasan sasaran, serta tautan Pengguna dari hasil tersimpan.
  Rantai Transaksi → Pengguna → pemberian nyata → Pengguna → hasil tetap utuh.
- Batch memperlihatkan lingkup dan jumlah per penerima sebelum mulai; jumlah
  semua-terverifikasi tidak diklaim final sebelum snapshot selesai. Progres tetap
  primer, hasil per penerima dan riwayat dibuka saat diperlukan.
- Penyesuaian dikelompokkan menjadi penerima/delta, dasar koreksi dan pemeriksaan
  pembayaran. Pembelian asal tetap final; posting baru bukan refund/edit ledger.
- Blokir transaksi dan pembekuan menjelaskan dampak berbeda. Dialog konfirmasi
  menyebut email sasaran; batal tidak bermutasi dan mengembalikan fokus. Membuka
  pembekuan tidak memulihkan sesi lama.
- Merchant Atlas dan pengaturan global dikelompokkan menurut tugas. Aturan akun
  sama, kunci transaksi aktif, konflik versi dan pemulihan key tidak diubah.
  Status pekerjaan bukan heartbeat; simpan token bukan pemeriksaan provider live.

## Audit informasi dan tindakan

| Halaman | Informasi primer | Tindakan utama | Rincian sekunder |
| --- | --- | --- | --- |
| Ringkasan | Pengguna, pembayaran aktif/sukses, pembelian Kredit, masalah aktual | Temukan Pengguna atau buka masalah | Rincian metrik; tiga aktivitas terbaru, tautan Audit lengkap |
| Pengguna | Email, saldo, verifikasi, blokir transaksi dan pembekuan terpisah | Cari, periksa, ubah pembatasan dengan alasan | Identitas internal, riwayat Kredit dan pembatasan |
| Transaksi | Jenis, Merchant, pemilik, status, total, waktu | Filter lalu buka detail | ID dan snapshot tidak memenuhi daftar |
| Detail transaksi | Status, jenis, pemilik/Merchant, nominal, posting dan koreksi tertaut | Periksa Pengguna, koneksi, atau sumber koreksi | Snapshot, bukti provider, event, run dan upaya webhook |
| Pemberian Kredit | Penerima, saldo, jumlah, alasan internal | Berikan Kredit / pulihkan tindakan yang sama | Pesan pengguna opsional, identitas dan riwayat penerima |
| Pemberian massal | Lingkup penerima, jumlah/alasan, progres total/selesai/gagal/sisa | Mulai / lanjutkan penerima gagal | Pesan opsional, hasil per penerima, riwayat batch |
| Penyesuaian Kredit | Pembelian/sumber, jumlah koreksi, alasan, hasil tertaut | Periksa lalu catat posting koreksi baru | Namespace dan referensi teknis; transaksi asal tetap final |
| Merchant Atlas | Nama, kontak, QRIS, rentang Kode unik | Simpan konfigurasi | Konfigurasi koneksi/token; konfirmasi rotasi tetap wajib |
| Operasional | Metrik masalah, koneksi bermasalah, webhook gagal final | Buka investigasi yang relevan | Diagnostik tersanitasi, pekerjaan, hasil batch dan upaya webhook |
| Pengaturan global | Tarif, durasi pembayaran, alasan perubahan | Simpan untuk transaksi baru | Versi, actor dan waktu perubahan |
| Audit | Tindakan, waktu, sasaran, hasil, alasan | Filter, pagination, buka sumber | Audit lengkap tidak diduplikasi di halaman awal |

## Batas keselamatan

- Tidak mengubah API, ledger, finalitas, retensi, atau otorisasi backend.
- Blokir transaksi tidak membekukan akses. Membuka pembekuan memerlukan login baru;
  pembaruan UI tidak memulihkan sesi lama.
- Alasan internal tidak dikirim sebagai pesan. Pesan harus mempunyai judul dan isi.
- Identitas pemberian/batch/penyesuaian dipertahankan untuk pemulihan respons hilang.
- Status kosong, belum dimuat, gagal baca, dan detail yang dibersihkan oleh retensi
  tetap berbeda. Tidak menyimpulkan sistem sehat dari kegagalan baca.

## Verifikasi

Seam disetujui pengguna: browser Admin dengan stack nyata, serta fixture respons
browser untuk keadaan baca operasional. Suite backend penuh dan matriks lintas
fitur ditunda ke tiket 28 sesuai cakupan tiket 32.

### TDD dan pengujian terarah

Setiap perubahan perilaku diuji merah → hijau pada file browser yang relevan:

- `admin-operations.spec.ts`: ringkasan tanpa kartu autentikasi/panjang audit;
  transaksi → Pengguna → kembali ke hasil dengan filter tetap; panel investigasi
  dan keadaan memuat/gagal/kosong/diagnostik dibersihkan.
- `admin-credit-grant.spec.ts`: pesan tersembunyi sampai diminta, validasi pasangan
  judul/isi, pemberian tanpa pesan, pemulihan respons hilang, saldo presisi besar.
- `zz-admin-credit-batch.spec.ts`: lingkup tetap, pesan opsional, hasil/riwayat
  terpisah, pemulihan operasi, paging penerima dan riwayat tanpa duplikasi request.
- `account-restriction.spec.ts`: identitas/riwayat sekunder, pemberian langsung
  dari Pengguna, blokir berbeda dari pembekuan, serta sesi lama tetap dicabut.
- `admin-settings.spec.ts`: pembatalan draf lokal, validasi, konflik versi,
  pemulihan hasil simpan tidak pasti, audit dan tarif publik.
- `credit-purchase.spec.ts`: konfigurasi Merchant Atlas dengan rincian koneksi
  terpisah; pembelian Kredit nyata melalui worker sintetik.
- `credit-adjustment.spec.ts`: sumber pembelian, konfirmasi pemeriksaan,
  pemulihan respons hilang, tautan hasil → transaksi final → penyesuaian.
- `retention.spec.ts`: marker retensi nyata tetap tersedia setelah membuka panel.

`npm run typecheck` dijalankan berulang selama perubahan; `npm run build` lulus.
Tidak ada kontrak/backend yang diubah sehingga suite backend tidak diulang.

Satu percobaan gabungan terhenti oleh timeout perintah saat fixture request sengaja
ditahan. Test kemudian memakai `domcontentloaded` dan pelepasan gate dalam `finally`;
stack uji yang tertinggal dibersihkan. Satu assertion lama halaman webhook Pengguna
juga diperbarui untuk membuka panel **Teknis dan integrasi**, bukan dihapus.

### Bukti visual

Data berasal dari stack uji terisolasi dengan provider sintetik, bukan provider live.
Sesi/token/secret tidak disertakan dalam trace atau screenshot.

| Halaman | Sebelum (1440 / 360) | Sesudah (1440 / 360) |
| --- | --- | --- |
| Ringkasan | [desktop](evidence/32/before/ringkasan-1440.png) / [mobile](evidence/32/before/ringkasan-360.png) | [desktop](evidence/32/after/ringkasan-1440.png) / [mobile](evidence/32/after/ringkasan-360.png) |
| Detail transaksi | [desktop](evidence/32/before/transaksi-1440.png) / [mobile](evidence/32/before/transaksi-360.png) | [desktop](evidence/32/after/transaksi-1440.png) / [mobile](evidence/32/after/transaksi-360.png) |
| Pemberian Kredit | [desktop](evidence/32/before/kredit-1440.png) / [mobile](evidence/32/before/kredit-360.png) | [desktop](evidence/32/after/kredit-1440.png) / [mobile](evidence/32/after/kredit-360.png) |
| Pemberian massal | [desktop](evidence/32/before/batch-1440.png) / [mobile](evidence/32/before/batch-360.png) | [desktop](evidence/32/after/batch-1440.png) / [mobile](evidence/32/after/batch-360.png) |
| Operasional | [desktop](evidence/32/before/operasional-1440.png) / [mobile](evidence/32/before/operasional-360.png) | [desktop](evidence/32/after/operasional-1440.png) / [mobile](evidence/32/after/operasional-360.png) |

Pengambilan sesudah memakai pemeriksaan overflow dan axe WCAG A/AA pada setiap
halaman, serta screenshot tema gelap mobile untuk ringkasan/transaksi/operasional.
Uji keyboard membuka panel bukti dengan Enter; tes navigasi memeriksa fokus menu.
Tema gelap: [ringkasan](evidence/32/after/ringkasan-dark-360.png),
[transaksi](evidence/32/after/transaksi-dark-360.png),
[operasional](evidence/32/after/operasional-dark-360.png).

Perintah reproduksi bukti sesudah:

```sh
TEST_SINGLE_STAGE=1 ADMIN_EVIDENCE_STAGE=after node web/scripts/test-stack.mjs admin-operations.spec.ts
```

### Review dua sumbu

Baseline: `8d4604bfb342120c7429bb9fc21e1b314738dc83`, perubahan kerja pada `web/`
dan `docs/`. Dua reviewer independen; perubahan lokal tiket 28/32 tidak termasuk.

#### Standards

Tidak ada pelanggaran standar terdokumentasi yang material. Reviewer menemukan
cursor lama terbawa pada tautan kembali setelah perubahan filter (P2), serta
heuristik duplikasi penyusunan konteks URL. Diperbaiki dengan menghapus cursor
kosong dari konteks efektif dan memusatkan encoding di `transactionLink`/`userLink`.
Tes reproduksi merah memperlihatkan `old-page` pada href; tes sesudah perbaikan hijau.
Pemeriksaan ulang reviewer: **0 temuan tersisa**.

#### Spec

Reviewer menemukan konteks transaksi/pencarian hilang ketika melalui pemberian
Kredit dari detail Pengguna (P2; kriteria navigasi antarobjek tiket 32). Tautan kini
membawa rantai kembali serta query Pengguna; saat kembali, hasil pencarian dibaca
ulang melalui API. Tes gabungan transaksi → Pengguna → pemberian → Pengguna →
transaksi → hasil pencarian, serta pemulihan pencarian Pengguna, lulus.
Pemeriksaan ulang reviewer: **0 temuan tersisa**; tidak ada scope creep ditemukan.

Ringkasan review: Standards 1 bug + 1 heuristik terselesaikan; Spec 1 bug
terselesaikan. Temuan final: **Standards 0; Spec 0**.

### Verifikasi gabungan final

```sh
cd web && npm run typecheck && npm run build
# Dari root repositori:
TEST_SINGLE_STAGE=1 ADMIN_EVIDENCE_STAGE=after node web/scripts/test-stack.mjs \
  navigation.spec.ts admin.spec.ts admin-settings.spec.ts admin-operations.spec.ts \
  admin-credit-grant.spec.ts account-restriction.spec.ts credit-purchase.spec.ts \
  credit-adjustment.spec.ts retention.spec.ts zz-admin-credit-batch.spec.ts \
  --grep 'Admin|Account restriction|Operational investigation|Changing a transaction filter|retained inbox|mobile menus'
```

Pemilihan nama pada file navigasi membatasi pengujian ke navigasi Admin dan fokus
menu bersama. File Admin/operasional lain pada perintah dijalankan lengkap,
termasuk pengambilan bukti visual.

Hasil gabungan pertama: **17 lulus, 1 gagal**. Seluruh alur operasional lulus;
pengambilan visual menangkap tombol ringkasan saat transisi opacity setelah
hidrasi (kontras terukur 3,69:1 pada frame sementara). Tes visual diperbaiki untuk
menunggu kontrol aktif, opacity 1, font dan animasi selesai sebelum menjalankan
axe; aturan kontras tidak dinonaktifkan. Pengulangan terarah tiga kali dilakukan
untuk memeriksa stabilitas perbaikan, tanpa mengulang seluruh suite backend.

Hasil akhir: **17 tes perilaku lulus; tes visual lulus 3/3 pengulangan** (54,4 detik
untuk pengulangan visual). Typecheck dan build produksi final lulus. Pemeriksaan
visual manual mencakup semua lima halaman utama, mobile/desktop, dan tema gelap;
tidak ditemukan overflow atau informasi diagnostik yang memenuhi permukaan utama.
Hipotesis transisi hidrasi terkonfirmasi: setelah kontrol aktif dan opacity akhir
ditunggu, semua pemeriksaan kontras asli tetap lulus tanpa perubahan token warna.

Ditunda ke tiket 28: suite backend penuh, seluruh suite browser lintas fitur,
matriks ledger/provider, restart/outage menyeluruh, dan load test. Tidak membuat
klaim verifikasi provider live atau kapasitas baru.
