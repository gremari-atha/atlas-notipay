# UX-04: Ringkasan dan alur pembayaran

Status: ready-for-agent
Progres: selesai
Blocked by: 03

## Hasil

Ringkasan menjawab apa yang perlu dilakukan; alur Buat pembayaran → bagikan tautan
→ pantau hasil jelas tanpa membuka panel teknis.

## Cakupan dan titik masuk

`web/src/routes/dashboard.tsx`, `transaksi.baru.tsx`, `transaksi.$id.tsx`,
`web/src/components/dashboard-summary.tsx`, `payment.tsx`, dan penggunaan
`payment-list.tsx` pada pratinjau. Checkout hanya informasi/petunjuk sesuai spec.

## Checklist penerimaan

- [x] Kondisi yang membutuhkan tindakan ditempatkan sebelum pengguna harus membaca seluruh metrik, dengan tautan pemulihan; tidak ada banner masalah palsu ketika sehat.
- [x] Saldo Kredit tetap mudah ditemukan dan jelas sebagai saldo layanan; metrik tetap seluruh waktu dari summary server, bukan hitungan pratinjau.
- [x] Buat pembayaran dan tautan metrik terfilter tetap tersedia; pembayaran terbaru maksimum lima memakai pola daftar UX-03.
- [x] Form Merchant+Nominal pokok+deskripsi opsional tetap singkat; tidak ada langkah konfirmasi rutin tambahan atau perkiraan Kode unik final sebelum server.
- [x] Hasil baru menuntun salin/bagikan tautan dan pantau; akses detail historis tidak menampilkan klaim “baru dibuat” palsu. Salin gagal memberi alternatif manual.
- [x] Retry respons hilang/reload memulihkan pembayaran yang sama, tanpa kehilangan isian atau menciptakan transaksi baru; Kredit kurang/blokir/koneksi ditolak tetap jelas.
- [x] Detail memprioritaskan status, total, Merchant/waktu, tautan; biaya/referensi/teknis/replay tetap dapat diakses. Pembayaran final tidak mengajak membayar QRIS historis.
- [x] Checkout tetap mandiri: status, batas pembayaran/akhir pengecekan, QRIS/countdown berbasis server, bantuan jangan membayar ulang, dan redirect tidak berubah.

## Verifikasi

Typecheck/build, `dashboard.spec.ts`, `user-dashboard.spec.ts`, `payment.spec.ts`,
dan `navigation.spec.ts` terarah. Uji alur utuh termasuk pending, final, network
error, salin gagal, dan kembali ke sumber. Ikuti [matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Buat/bagikan/pantau/retry dan isolasi checkout | 19/20 awal; final dashboard 1/1 tanpa skip | `/tmp/opencode/ux-04-browser.log`, `/tmp/opencode/ux-04-final.log` |
| Typecheck/build dan visual/keyboard | lulus; axe terang/gelap 360/768/1440; screenshot diperiksa | `/tmp/opencode/ux-04-final-build.log`; `docs/evidence/ux-dashboard/04/final/user/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-03 selesai dan tracker sinkron.

Kondisi butuh tindakan dipindah ke atas saldo/metrik; blokir transaksi diberi
jalur akun. Pratinjau lima pembayaran memakai tabel/item UX-03. Detail pending
menjelaskan bagikan/pantau tanpa klaim baru dibuat; final tetap historis.
Pemulihan intent menunggu storage selesai dan memakai aksi “Periksa pembayaran
yang sama”. Tes respons hilang kini reload sebelum retry dan tetap membandingkan
key. Salin gagal diuji melalui clipboard ditolak, dengan kolom manual tetap ada.
Checkout hanya menambahkan petunjuk status dan akhir pengecekan, tidak mengubah
clock, QRIS, atau redirect. Suite terarah sedang dijalankan.

Run pertama: 19/20 lulus, tanpa skip. Satu assertion pemulihan ringkasan masih
mencari `listitem` lama, sedangkan komposisi baru tabel. Assertion diubah ke enam
row (header + lima pembayaran), tidak mengurangi jumlah record yang diperiksa.
Inspeksi screenshot menunjukkan padding utility bawaan menimpa layer komponen
record-table; aturan dipindah ke layer utility dan sel mobile dibuat label/nilai
sebaris. Tes CSS padding ditambahkan. Rerun dan capture final sedang berjalan;
ini penyempurnaan pola UX-03 yang terdeteksi saat penerapan Ringkasan.

Selesai 4 Desember 2026. Rerun antara gagal pada assertion padding baru karena
build lama berjalan saat file tes telah diperbarui; bukan hasil sumber final.
Run final membangun ulang dan lulus 1/1, termasuk seluruh halaman Pengguna dan
axe tiga viewport. Tidak ada skip; provider tetap sintetis.
