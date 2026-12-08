# Matriks verifikasi UX dashboard

Matriks berikut disusun sebagai rencana; **hasil aktual** ada pada
`## Bukti verifikasi` setiap tiket, bukan disimpulkan dari matriks. UX-01–10
telah diverifikasi bertahap; [UX-11](issues/11-verifikasi-penutupan.md)
menggabungkan regresi akhir, kegagalan/rerun dan batas klaim.

## Matriks wajib

| Area | Skenario yang dibuktikan | Tiket pemilik | Tes awal yang diperluas |
| --- | --- | --- | --- |
| Waktu | Nama bulan; WIB pada perangkat zona UTC/Jakarta/Amerika; lintas hari/bulan/tahun; batas filter akhir eksklusif; waktu khusus dari URL lama tetap utuh; SSR/hydration konsisten. | 02, 03 | `payment-history.spec.ts`, `user-dashboard.spec.ts`, `payment.spec.ts` |
| Daftar | Banyak item/nama panjang/identitas mirip; header desktop; informasi inti mobile; kosong awal vs hasil filter kosong vs error; reset/hapus filter; Merchant arsip; >100 konfigurasi tetap bisa dipilih. | 03, 05 | `payment-history.spec.ts`, `merchant.spec.ts`, `user-dashboard.spec.ts` |
| Konteks | Filter → berikutnya → detail → kembali/Back → reload; hapus filter reset cursor; deep link kontrol=hasil; URL return eksternal ditolak. | 03, 06, 09 | `payment-history.spec.ts`, `navigation.spec.ts`, `admin-operations.spec.ts` |
| Pembayaran | Buat → salin → buka Pembayar → pantau; respons submit hilang/reload memakai intent sama; Kredit kurang/koneksi ditolak/blokir; status aktif vs final; countdown/QRIS tidak diperpanjang saat error. | 04 | `payment.spec.ts`, `user-dashboard.spec.ts`, `dashboard.spec.ts` |
| Penyiapan | Daftar/verifikasi → Merchant pertama → dashboard; input gambar/teks/multi-QR/error; default lanjutan tetap dikirim; cancel/save dan fokus edit; larangan ubah QRIS/koneksi/outlet saat transaksi aktif. | 05 | `auth.spec.ts`, `merchant.spec.ts`, `qris-image.spec.ts` |
| Kredit | Pilihan nominal/input manual; pembelian sukses/tidak tersedia/belum pasti; tab/hash/back/reload; draf tidak hilang; pembelian/pemberian/biaya/penyesuaian terpisah; saldo negatif dan batas 100 posting. | 06 | `credit-purchase.spec.ts`, `credit-adjustment.spec.ts`, `user-dashboard.spec.ts` |
| Koneksi/key | Koneksi bersama, akun sama, insiden belum pulih setelah simpan; secret sekali tampil, salin gagal, menutup lalu reload, cabut dengan konfirmasi. | 07 | `merchant.spec.ts`, `api-key.spec.ts`, `notification.spec.ts` |
| Webhook/pesan | Kegagalan pengiriman bukan gagal bayar; konfigurasi → transaksi/event → replay; respons hilang memulihkan run yang sama; belum dibaca/retensi/objek arsip/error. | 08 | `webhook.spec.ts`, `notification.spec.ts`, `retention.spec.ts` |
| Admin baca | Filter dan paging → transaksi → Pengguna → kembali; audit berlabel dengan kode asli; loading/error/kosong/retensi terpisah. | 09 | `admin-operations.spec.ts`, `account-restriction.spec.ts`, `retention.spec.ts` |
| Admin mutasi | Pemberian individual/massal/penyesuaian; respons hilang tanpa duplikasi; alasan internal bukan pesan; block vs freeze; sesi lama dicabut; pengaturan versi konflik dan hanya transaksi baru terpengaruh. | 10 | `admin-credit-grant.spec.ts`, `zz-admin-credit-batch.spec.ts`, `credit-adjustment.spec.ts`, `account-restriction.spec.ts`, `admin-settings.spec.ts`, `credit-purchase.spec.ts` |
| Shell | Menu aktif detail, menu mobile tutup/fokus, breadcrumb/kembali, sesi Pengguna/Admin terpisah; Akun/auth tetap dapat dibuka; checkout tanpa shell dashboard/sesi. | 02, 04, 08–11 | `navigation.spec.ts`, `auth.spec.ts`, `admin.spec.ts`, `payment.spec.ts` |

Path tes relatif terhadap `web/tests/`. Nama file di atas adalah titik awal;
pilih skenario yang benar-benar menyentuh perubahan. Bila menambah file baru,
perbarui daftar `testMatch` pada konfigurasi browser agar tes tersebut dijalankan.

## Cara verifikasi

- Gunakan stack uji terisolasi API/PostgreSQL/worker dan fixture yang sudah ada.
  Kontrol jaringan/waktu hanya untuk menguji loading, respons hilang, dan batas
  waktu; status sukses/saldo finansial tidak dipaksa oleh UI.
- Untuk setiap permukaan yang berubah, inspeksi lebar 360, 768, 1440 piksel.
  Simpan bukti sebelum/sesudah 360 dan 1440 pada data/tugas sama; 768 wajib
  diperiksa dan hasilnya dicatat. Periksa tema terang/gelap, keyboard, fokus,
  nama panjang, serta overflow. Gunakan axe A/AA tanpa mengabaikan aturan agar lolos.
- Tunggu hidrasi, font, dan transisi selesai sebelum screenshot/kontras. Uji
  keadaan pending secara terpisah; jangan menganggap frame transisi sebagai siap.
- Bukti visual tetap sintetis dan tanpa token, QRIS live, secret, cookie, atau
  kredensial nyata. Log/trace diperiksa sebelum ditautkan/disimpan.

Contoh perintah **untuk nanti**, dari root repository:

```sh
npm --prefix web run typecheck
npm --prefix web run build
TEST_SINGLE_STAGE=1 node web/scripts/test-stack.mjs payment-history.spec.ts user-dashboard.spec.ts
```

Ganti daftar tes sesuai tiket. Harness menjalankan stack terisolasi dan
membersihkan volume miliknya; jangan menggantinya dengan reset data lingkungan
pengguna. `TEST_SINGLE_STAGE=1` melewati restart/outage menyeluruh. Jika perubahan
konkret memerlukan pengujian outage, gunakan seleksi `TEST_OUTAGE_GREP` yang relevan
setelah membaca harness terkini dan catat cakupannya.

Suite backend penuh, load test, dan verifikasi provider live bukan syarat default
tiket UX. Tugas ini tidak menyatakan pekerjaan verifikasi platform lama selesai.
Jika ditemukan regresi backend konkret, catat blocker dan tes terarah yang diperlukan.

## Format bukti pada tiket

Isi tabel placeholder tiket saat eksekusi. Setiap baris minimal memuat:

- perintah/skenario, tanggal, dan revisi kode yang diuji;
- hasil aktual (lulus/gagal/skip beserta jumlah dan alasan), termasuk rerun;
- path log, screenshot, atau catatan inspeksi yang mendukung;
- keterbatasan dan tindak lanjut bila belum dapat dibuktikan.

Simpan bukti nonrahasia yang perlu dipertahankan di
`docs/evidence/ux-dashboard/<NN>/before/` dan `after/` saat implementasi.
Log sementara boleh di `/tmp/opencode/`, tetapi ringkasan hasil harus tersimpan
di tiket agar tidak bergantung pada keberadaan file sementara.

Uji kegunaan dengan manusia bersifat tambahan bila peserta tersedia. Catat
baseline keberhasilan/waktu/kebingungan sebelum membandingkan; tidak ada target
persentase atau klaim “lebih cepat” dari audit statis saja.
