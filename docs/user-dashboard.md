# Dashboard Pengguna minimalis — tiket 31

## Pembaruan UX — 4 Desember 2026

Perilaku ini melanjutkan tiket 31; hasil verifikasi lama di bawah tetap historis.
Penerimaan UX putaran tersebut ditolak pengguna. Arah yang disetujui dan progres
produksi lintas halaman dirangkum pada [dashboard kontekstual](dashboard-merchant-contextual.md).

- Tanggal menggunakan nama bulan Indonesia dan WIB eksplisit; detik untuk audit
  atau diagnostik. SSR/browser memakai zona sama, tanpa mengubah expiry/clock.
- Ringkasan menempatkan kondisi yang perlu tindakan sebelum metrik, dengan lima
  pembayaran terbaru dalam tabel desktop/item berlabel mobile. Metrik tetap
  seluruh waktu dari server, bukan penjumlahan lima baris.
- Transaksi memakai pilihan nama+kode Merchant termasuk arsip dan seluruh halaman
  konfigurasi. Periode dibuat: Hari ini, 7 hari terakhir, Bulan ini, atau rentang
  kalender WIB. Hari terakhir disertakan melalui batas akhir eksklusif. Filter
  tersimpan dengan jam khusus tetap utuh bila tidak diedit. Filter dapat dihapus
  satu per satu; perubahan filter kembali ke awal, bukan memakai cursor lama.
- Setelah **Buat pembayaran**, detail membantu salin/bagikan tautan lalu pantau
  status. Clipboard ditolak menyediakan salin manual. Respons hilang/reload
  memulihkan pembayaran yang sama; rincian teknis dan finalitas tetap tersedia.
- Penyiapan dan editor Merchant dikelompokkan menurut tugas, bukan wizard baru.
  Unggah gambar QRIS menjadi jalur utama dengan alternatif teks. Bantuan token
  menjelaskan fungsi/keamanan dan keterbatasan panduan portal yang belum teruji.
  Daftar Merchant dapat dicari/difilter; simpan/batal menjaga konteks dan fokus.
- Kredit dipisah menjadi tab **Beli Kredit**, **Riwayat pembelian**, **Mutasi
  Kredit**, dengan saldo layanan tetap di atas. `/kredit`/`#isi`, `#pembelian`,
  dan `#riwayat` menjadi tujuan langsung. Nominal cepat melengkapi input manual;
  draf dan intent bertahan saat tab/reload. Mutasi tetap dibatasi 100 posting.
- Koneksi menunjukkan kondisi, dampak, dan pengecekan terakhir. Simpan token
  bukan pemulihan insiden atau verifikasi kepemilikan. API key memakai tabel
  dan form saat diperlukan; secret sekali tampil terpisah dari form dan tidak
  disimpan ke storage. Pencabutan tetap dikonfirmasi.
- **Kegagalan webhook** menjelaskan gagal final pengiriman, bukan pembayaran.
  Riwayat run/upaya tetap dapat dibuka; kembali dari transaksi menjaga sumber.
  Notifikasi panjang memiliki pratinjau dan **Baca pesan lengkap** yang dapat
  dibuka lewat keyboard. Tandai dibaca tidak menyelesaikan masalah layanan.

## Komposisi

[Audit tugas dan informasi tiap halaman](../.scratch/atlas-notipay/dashboard-pengguna-implementation.md).

- Ringkasan: saldo/isi Kredit, aktivitas pembayaran pelanggan seluruh waktu,
  Buat pembayaran, dan maksimal lima transaksi terbaru. Angka tetap memakai
  `data.summary`, bukan menjumlah pratinjau. Pembelian Kredit tidak dihitung
  sebagai penerimaan pelanggan; Nominal pokok berbeda dari total berkode.
  Definisi metrik tersedia melalui **Tentang angka ringkasan**.
- Transaksi: daftar responsif berisi referensi/deskripsi, Merchant, total, status,
  dan waktu. Kode Merchant, jenis, dan status menjadi filter utama; ID/referensi
  tepat dan batas waktu WIB berada dalam **Filter lanjutan**. Bukan pencarian
  bebas atau substring. Filter aktif/reset dan pagination tetap tersedia.
- Filter dan cursor disimpan dalam search URL. Detail menerima tujuan kembali
  internal yang dibatasi ke halaman Pengguna, bukan redirect eksternal. Tombol
  kembali dan breadcrumb mempertahankan konteks pencarian; browser Back juga
  memulihkan filter dan halaman. Tidak ada perubahan filter/kontrak API.
- Buat pembayaran: Merchant, Nominal pokok, submit. Deskripsi publik opsional.
  Retry hasil tidak pasti memakai intent yang sama, termasuk setelah reload;
  bukan membuat alokasi/Kode unik baru. Kredit yang tidak cukup menunjuk isi Kredit.
- Detail: hasil, total, Merchant, waktu dan salin/buka link terlebih dahulu.
  Biaya/referensi berada di **Rincian pembayaran**; payload QRIS, mode, versi,
  bukti/provenance, koneksi dan webhook/replay di **Teknis dan integrasi**.
- Merchant: kartu nama/kode/kondisi, Detail baca-saja dengan garis antarbagian,
  serta menu `⋮` untuk edit/arsip/secret. Tambah/edit memakai halaman khusus
  dengan empat kelompok ber-box. Simpan/batal menjaga filter dan fokus daftar.
- Koneksi: konteks ShopeePay dan Merchant pemakai, kondisi/insiden dan tindakan
  ganti token pada koneksi yang tepat. ID/diagnostik berada di rincian. Konfirmasi
  **AKUN SAMA** dan aturan namespace persisten tidak berubah (ADR 0001).
- Kredit: saldo, pembelian, riwayat pembelian dan semua jenis posting. Referensi
  penyesuaian/pembelian asal tetap ada. Tautan lama `/dashboard#kredit` diteruskan
  ke `/kredit#riwayat`; begitu pula `/dashboard#merchant` ke `/merchant`.
- API key tetap dalam kelompok Integrasi shell tiket 30. Secret sekali tampil,
  salin, tutup, dan pencabutan tetap jelas; panduan teknis dibuka saat diperlukan.
  Notifikasi dan Akun mengikuti komposisi daftar/form yang sama.

Detail/tugas singkat memakai dialog; filter di dalam form tetap disclosure lokal
agar input ikut submit yang sama. Label dan pemicu keyboard-native. Panel dipertahankan
terpasang ketika ditutup agar draf atau intent replay yang belum pasti tidak
hilang. Menutup panel bukan membatalkan operasi. Peringatan saldo/koneksi yang
membutuhkan tindakan tidak disembunyikan sebagai diagnostik umum.

## Batas yang tetap

Tidak ada backend, migrasi, kontrak, tarif, pengalokasian, atau otorisasi diubah.
Ledger masih dibatasi 100 posting terbaru oleh API yang ada; riwayat transaksi
dan pembelian tetap memakai pagination. Arsip, koreksi pembelian, dan penjelasan
log melewati retensi tetap dapat ditelusuri. Fixture bukan verifikasi Shopee live.

## Verifikasi

Seam disepakati dengan Pengguna: browser lewat API/PostgreSQL/worker fixture yang
ada. Network browser dikontrol untuk hasil hilang dan kegagalan baca; state
keuangan tidak dipaksa sukses oleh UI. Typecheck dijalankan berkala, satu file
browser dijalankan pada siklus red/green, lalu satu kumpulan terkait di akhir.

```sh
npm --prefix web run typecheck
npm --prefix web run build
UI_EVIDENCE_PHASE=after TEST_SINGLE_STAGE=1 node web/scripts/test-stack.mjs \
  dashboard.spec.ts user-dashboard.spec.ts payment-history.spec.ts merchant.spec.ts \
  payment.spec.ts credit-purchase.spec.ts webhook.spec.ts api-key.spec.ts \
  notification.spec.ts retention.spec.ts credit-adjustment.spec.ts \
  admin-credit-grant.spec.ts navigation.spec.ts auth.spec.ts password-reset.spec.ts
```

Backend hanya pendukung browser. Full suite backend, restart lintas aplikasi,
konkurensi/kapasitas dan pemeriksaan menyeluruh tetap ditunda ke tiket 28 sesuai
kesepakatan. Tidak menjalankan `make test` atau suite browser tanpa seleksi.

### Bukti visual

Fixture sintetis, viewport 360×1000 dan 1440×1000. Tampilan awal dibandingkan
dengan halaman yang sama setelah komposisi diubah, bukan mockup.

| Halaman | Sebelum mobile / desktop | Sesudah mobile / desktop |
| --- | --- | --- |
| Ringkasan berisi data | [360](evidence/31/before/ringkasan-360.png) / [1440](evidence/31/before/ringkasan-1440.png) | [360](evidence/31/after/ringkasan-360.png) / [1440](evidence/31/after/ringkasan-1440.png) |
| Daftar transaksi | [360](evidence/31/before/transaksi-360.png) / [1440](evidence/31/before/transaksi-1440.png) | [360](evidence/31/after/transaksi-360.png) / [1440](evidence/31/after/transaksi-1440.png) |
| Detail transaksi | [360](evidence/31/before/detail-360.png) / [1440](evidence/31/before/detail-1440.png) | [360](evidence/31/after/detail-360.png) / [1440](evidence/31/after/detail-1440.png) |
| Merchant | [360](evidence/31/before/merchant-360.png) / [1440](evidence/31/before/merchant-1440.png) | [360](evidence/31/after/merchant-360.png) / [1440](evidence/31/after/merchant-1440.png) |
| Kredit | [360](evidence/31/before/kredit-360.png) / [1440](evidence/31/before/kredit-1440.png) | [360](evidence/31/after/kredit-360.png) / [1440](evidence/31/after/kredit-1440.png) |

Keadaan representatif: [Ringkasan kosong](evidence/31/after/ringkasan-kosong-360.png),
[error dengan retry](evidence/31/after/ringkasan-error-360.png). Bukti tambahan
Koneksi, API key, notifikasi, Akun, dan formulir pembayaran berada di direktori
`evidence/31/after/`.

Inspeksi visual: Ringkasan desktop kini berhenti pada daftar lima baris, bukan
berlanjut ke semua Merchant dan ledger. Pada mobile, saldo/tindakan isi tetap
mendahului metrik; status dan link detail membungkus dalam baris yang sama tanpa
melebar ke luar layar. Detail menempatkan hasil/total/link di satu kartu, dengan
dua pemicu rincian yang jelas. Merchant menampilkan tindakan kelola tanpa form
token dan penjelasan secret permanen. Kredit menyajikan saldo dan form sebelum
riwayat; empty/error tidak menyerupai saldo nol atau hasil final palsu.

Audit axe dijalankan pada semua halaman yang berubah di viewport mobile/desktop
dengan tema terang dan gelap; pemeriksaan keyboard meliputi filter lanjutan,
rincian teknis, replay, fokus edit Merchant, serta menu mobile. Pemilih tema
sistem tetap milik shell bersama dan tidak diubah.

### Review kode

- **Standards:** tidak ada pelanggaran standar terdokumentasi. Regresi reset
  isian belum dikirim ditemukan, diperbaiki dengan reset form eksplisit, dan
  dikunci tes browser. Duplikasi kecil predikat perbaikan kredensial dinilai
  sebagai saran pemeliharaan, bukan blocker; tidak ditambah abstraksi baru.
- **Spec:** tiga temuan ditutup: batas cursor 100 halaman yang menghilangkan
  konteks; asal detail dari Ringkasan; serta referensi posting Kredit/tujuan
  kembali. Pemeriksaan ulang kedua reviewer tidak menemukan masalah konkret
  baru. Tes menambah halaman 101, kembali ke Ringkasan/Kredit, dan tutup/buka
  integrasi ketika replay belum pasti.

### Hasil eksekusi

Typecheck berkala dan build akhir lulus. Run luas awal **35/39 lulus**; empat
kegagalan berupa navigasi assertion onboarding yang belum disesuaikan, pemicu
disclosure diklik sebelum hydration siap, serta sinkronisasi listener sesi dan
fokus akhir Sheet. Pemicu rincian sekarang dinonaktifkan sampai siap; tes
menunggu hasil client bell/fokus Sheet, bukan hanya heading SSR. Rerun lima
skenario terkait (ditambah reset/page101) **5/5 lulus**, tanpa skip:
`/tmp/opencode/ticket-31-review-fixes.log`.

Run akhir kumpulan terpilih **39/39 lulus dalam 3,8 menit, tanpa skip**:
`/tmp/opencode/ticket-31-final-browser.log`. Mencakup alur membuat pembayaran dan
retry respons hilang, penelusuran hasil/filter/pagination dan copy snapshot,
pembelian Kredit dan settlement sintetis, penyesuaian/pemberian/biaya pada pusat
Kredit, webhook/replay/retensi, API key, notifikasi, akun/reset, serta navigasi
mobile/keyboard. Build akhir: `/tmp/opencode/ticket-31-final-build.log`.

Ringkasan review akhir: **Standards — 0 pelanggaran tersisa, 1 saran kecil
non-blocking**; **Spec — 0 temuan tersisa**. Saran Standards hanya duplikasi
predikat perbaikan koneksi, bukan kesalahan perilaku atau pelanggaran standar.
