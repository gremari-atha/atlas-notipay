# 32: Penyederhanaan dashboard Admin dan informasi operasional

**What to build:** Admin memahami keadaan platform dan mencapai tindakan operasional dengan cepat melalui ringkasan yang bersih. Data audit, bukti provider, dan diagnostik tetap lengkap saat dibuka, tetapi tidak menutupi pekerjaan utama atau memenuhi halaman awal.

**Blocked by:** 26 — Ringkasan dan diagnostik operasional Admin; 27 — Retensi riwayat operasional; 30 — Navigasi konsisten dan pengalaman sesuai status login.

Status: ready-for-agent

Penyelesaian: selesai (2026-11-16); status di atas adalah label triage.

**Acuan:** Revisi UI/UX 2026-11-16; spesifikasi dashboard Admin, audit, pemberian/penyesuaian Kredit, dan operasi. Shell Admin berasal dari tiket 30; isi dashboard Pengguna tiket 31 bukan blocker sehingga dua area dapat diselesaikan independen.

- [x] Audit halaman ringkasan, Pengguna, transaksi, Kredit individual/massal, penyesuaian, Merchant Atlas, operasional, pengaturan, dan audit; tetapkan tindakan utama serta informasi primer setiap halaman.
- [x] Halaman awal memprioritaskan metrik penting dan masalah yang membutuhkan perhatian dengan tautan ke penyelesaian. Daftar audit panjang serta kartu generasi autentikasi, detail TOTP, dan mekanisme token tidak memenuhi dashboard utama.
- [x] Audit lengkap tetap tersedia pada halaman Audit dengan pencarian/filter/pagination yang ada. Ringkasan boleh menampilkan pratinjau pendek, bukan mengulang sampai 100 catatan pada halaman awal.
- [x] Daftar Pengguna/transaksi menampilkan kolom ringkas yang membantu pencarian dan tindakan; ID panjang, snapshot lengkap, dan referensi internal dibuka dalam detail. Navigasi antarobjek mempertahankan konteks pencarian yang relevan.
- [x] Detail transaksi mengutamakan status, jenis, pemilik/Merchant, nominal, dan hubungan pembelian/penyesuaian. Bukti provider, event, run webhook, dan diagnostik disusun dalam rincian terpisah yang dapat dibuka sesuai investigasi.
- [x] Blokir transaksi dan pembekuan akses tetap tindakan berbeda dengan label serta dampak yang jelas. Umpan balik berhasil/gagal tidak disamarkan demi tampilan minimal; sesi lama tidak tampak hidup kembali hanya karena UI memperbarui state lokal.
- [x] Pemberian Kredit memusatkan penerima, jumlah, alasan, serta submit. Pesan pengguna opsional tersedia melalui kontrol yang jelas; alasan internal tidak terkesan sebagai pesan yang otomatis dikirim kepada penerima.
- [x] Pemberian massal menampilkan lingkup penerima dan progres ringkas; daftar hasil/penerima gagal dapat dibuka tanpa memenuhi layar utama. UI mempertahankan identitas operasi sehingga retry atau perpindahan tampilan tidak membuat batch/pemberian ganda.
- [x] Penyesuaian Kredit menonjolkan pembelian/sumber, jumlah koreksi, alasan, dan hasil tertaut. UI tidak menyiratkan bahwa transaksi expired diubah menjadi sukses atau bahwa ledger lama diedit.
- [x] Merchant Atlas dan pengaturan tarif/expiry menggunakan form sederhana dengan field yang diperlukan dan penjelasan kontekstual. Perubahan global yang hanya berlaku untuk transaksi baru tetap dapat dipahami saat tindakan dilakukan.
- [x] Halaman Operasional memulai dari kondisi dan masalah aktual, bukan dump semua record. Respons tersanitasi, namespace, hash, generation, serta detail teknis lain berada dalam panel investigasi yang disengaja.
- [x] Log yang dibersihkan karena retensi tetap mempunyai keadaan yang jelas ketika detail diminta. Ringkasan kosong, tidak ada masalah, data belum dimuat, dan kegagalan baca tidak disatukan menjadi satu tampilan "aman" yang menyesatkan.
- [x] Copy menjelaskan apa yang harus dilakukan Admin, dengan istilah domain konsisten. Penjelasan implementasi yang berulang, teks tahap pengembangan lama, dan peringatan umum yang tidak relevan dipindahkan dari permukaan utama.
- [x] Tindakan primer/sekunder, pola simpan/batal, hasil operasi, breadcrumb, dan link kembali konsisten dengan shell tiket 30. Operasi berisiko mempertahankan mekanisme konfirmasi/otorisasi yang diperlukan oleh alur yang sudah ada tanpa menambah dialog untuk setiap tindakan biasa.
- [x] Tampilan mobile/desktop, keyboard/fokus, label form, tema, font, dan token mengikuti bahasa desain yang sama. Diagnostik tetap menyamarkan secret; penyederhanaan tidak membuat informasi sensitif menjadi judul/tooltip publik.
- [x] Sertakan bukti visual sebelum/sesudah untuk ringkasan, detail transaksi, pemberian Kredit/batch, dan operasional. Review alur menemukan pengguna, melakukan tindakan, memeriksa hasil, serta menelusuri audit dengan skenario representatif.

## Pengujian terarah

- Jalankan typecheck/build frontend dan subset tes browser Admin yang terdampak: navigasi ringkasan, pencarian/detail, pemberian/pesan/batch, penyesuaian, pembatasan, pengaturan, serta operasional sesuai halaman yang diubah.
- Skenario terpilih boleh memakai API/PostgreSQL/fixture yang sudah tersedia. Tidak menjalankan suite backend penuh atau seluruh suite lintas fitur sebagai default pekerjaan UI ini.
- Sesuaikan tes browser lama terhadap struktur DOM, menu, label, dan panel detail baru. Pertahankan bukti tindakan, perbedaan blokir/freeze, jenis posting Kredit, hasil batch, finalitas transaksi, dan audit yang dapat diakses; jangan sekadar menghapus assertion yang sebelumnya berada pada kartu panjang.
- Uji jalur kritis yang benar-benar disentuh dengan operasi nyata pada stack uji, ditambah review visual/keyboard. Tidak perlu mengulang seluruh matriks ledger, provider, atau load test sebelum tiket 28.
- Jika implementasi mengubah kontrak/backend atau menemukan regresi konkret, jalankan tes backend terdekat dan dokumentasikan alasannya. Full suite tetap pada tiket 28 setelah 29–32 selesai.
- Catat tes yang dipilih, hasil, bukti visual, dan pekerjaan verifikasi final yang ditunda. Tiket dapat selesai berdasarkan cakupan frontend terarah yang memadai tanpa menjalankan ulang semua tes backend yang sudah lulus sebelumnya.

## Comments

### Penyelesaian — 2026-11-16

- Implementasi: commit `5e3c68d` pada branch `main`.
- Audit informasi/tindakan, pemetaan cakupan pengujian, hasil review, dan bukti
  visual sebelum/sesudah: [catatan implementasi](../../../docs/admin-workspace-review.md).
- **Typecheck dan build produksi lulus.** Verifikasi gabungan menghasilkan
  **17 tes perilaku lulus**; pengambilan visual awal menangkap transisi opacity
  setelah hidrasi. Setelah menunggu kontrol aktif dan animasi selesai,
  tes visual **lulus 3/3 pengulangan**, tanpa menonaktifkan aturan kontras.
  Ini bukan klaim satu run gabungan 18/18 tanpa gagal.
- Cakupan mencakup navigasi/filter/kembali, pemberian individual/massal dan
  pemulihan respons hilang, penyesuaian tertaut dengan transaksi tetap final,
  blokir versus pembekuan dan pencabutan sesi lama, pengaturan, audit,
  kondisi baca operasional, retensi, keyboard, mobile/desktop, dan tema gelap.
- Review Standards dan Spec terpisah menemukan dua bug konteks navigasi;
  keduanya diperbaiki dan diverifikasi ulang. **0 temuan tersisa** pada kedua sumbu.
- Tidak ada perubahan kontrak/backend. Suite backend penuh, suite browser
  lintas fitur, matriks ledger/provider, restart/outage menyeluruh, dan load test
  tetap ditunda ke tiket 28 sesuai batas pekerjaan tiket ini. Tidak ada klaim
  verifikasi provider live atau kapasitas baru.
- Checklist dan catatan penyelesaian ini baru disinkronkan setelah pengguna
  menunjukkan bahwa tiket masih belum tercentang; implementasi sebelumnya sudah
  tercatat dalam commit di atas, tetapi administrasi tiket sempat tertinggal.
