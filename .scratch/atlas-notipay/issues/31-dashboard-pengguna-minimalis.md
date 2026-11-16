# 31: Penyederhanaan dashboard Pengguna dan alur tugas utama

**What to build:** Pengguna dapat membuat pembayaran, memantau transaksi, dan mengisi Kredit melalui dashboard yang ringkas dan alur yang mudah dipahami. Konfigurasi serta informasi integrasi tetap tersedia ketika dibutuhkan, tanpa membanjiri ringkasan dan setiap detail transaksi.

**Blocked by:** 17 — Pemulihan pengiriman webhook; 25 — Ringkasan dashboard Pengguna; 27 — Retensi riwayat operasional; 30 — Navigasi konsisten dan pengalaman sesuai status login.

Status: ready-for-agent

**Acuan:** Revisi UI/UX 2026-11-16; spesifikasi dashboard Pengguna, Merchant, Kredit, transaksi, API key, dan notifikasi. Pengguna menyetujui perombakan komposisi besar dengan identitas visual Atlas tetap. Targetnya prioritas informasi dan kelancaran tugas, bukan sekadar memperkecil font atau menambahkan collapse ke semua teks.

- [x] Audit halaman Ringkasan, daftar/detail/buat transaksi, Merchant, koneksi, Kredit, API key, notifikasi, dan Akun; tetapkan satu tugas/tindakan utama serta informasi primer masing-masing dalam catatan implementasi.
- [x] Ringkasan memprioritaskan saldo Kredit dan tindakan isi Kredit, ringkasan aktivitas, Buat pembayaran, serta maksimal 5 transaksi terbaru dengan Lihat semua. Konfigurasi seluruh Merchant, respons diagnostik, dan seluruh ledger tidak ditumpuk di halaman ini.
- [x] Ringkasan angka tetap mengikuti data yang benar: pembayaran pelanggan dibedakan dari pembelian Kredit, Nominal pokok dibedakan dari total berkode. Penjelasan definisi metrik tersedia seperlunya tanpa paragraf panjang pada setiap kartu.
- [x] Daftar transaksi mengutamakan data ringkas seperti waktu, identitas/referensi yang membantu, Merchant, total, dan status. Tindakan buka detail jelas; ID panjang tidak menjadi judul utama setiap item.
- [x] Pencarian/filter yang umum mudah dipakai; filter ID, referensi, dan rentang rinci dapat dibuka sebagai filter lanjutan. Kemampuan pencocokan API tidak diam-diam diubah menjadi pencarian bebas yang tidak didukung. Filter aktif, reset, pagination, dan kembali dari detail mempertahankan konteks penelusuran.
- [x] Buat pembayaran memusatkan Merchant, nominal, dan tindakan submit. Deskripsi serta opsi tambahan muncul sesuai kebutuhan; formulir tidak dipenuhi penjelasan arsitektur server. Jika terjadi error/hasil belum pasti, tindakan retry tetap memakai intent yang sama dan memberi arahan singkat yang benar.
- [x] Detail transaksi mengutamakan status, nominal, Merchant, waktu penting, serta tindakan salin link/buka pembayaran yang relevan. Rincian biaya dan nomor referensi tetap tersedia tanpa menutupi hasil utama.
- [x] Payload QRIS panjang, versi status, bukti provider, hash/provenance, diagnostik koneksi, dan histori webhook berada dalam bagian teknis/integrasi yang dibuka secara sengaja. Data tidak dihapus dari fitur; tindakan copy/replay tetap dapat ditemukan dan diakses dengan keyboard.
- [x] Merchant menggunakan daftar ringkas nama, kode seperlunya, status, dan tindakan kelola. Form edit, token, webhook secret, rentang kode, serta detail outlet tidak selalu terbuka untuk semua Merchant sekaligus.
- [x] Koneksi ditampilkan dengan konteks provider/Merchant yang memakainya dan kondisi yang mudah dimengerti; ID internal tersedia dalam rincian. Perbaikan token menjadi tindakan pada koneksi yang tepat, dengan bantuan/error singkat serta perlindungan akun-sama yang sudah berlaku.
- [x] Pengaturan integrasi seperti API key dan webhook dikelompokkan secara konsisten dengan shell tiket 30. Secret sekali tampil, rotasi, dan replay tetap mempunyai umpan balik yang jelas tanpa paragraf teknis permanen pada daftar Merchant.
- [x] Halaman Kredit menjadi pusat saldo, isi Kredit, dan riwayat pembelian/pemberian/biaya/penyesuaian. Tautan riwayat dari ringkasan/menu tidak lagi mengarahkan ke ledger panjang yang disalin di dashboard; detail referensi dapat dibuka dari posting terkait.
- [x] Form pembelian Kredit dan hasilnya ringkas tetapi tetap menjelaskan jumlah yang dibeli, total bayar, serta status. Saldo negatif atau pembelian tidak tersedia memberi tindakan yang relevan, bukan menampilkan informasi operasional mentah.
- [x] Notifikasi dan Akun memakai gaya daftar/form yang sama. Empty state memberikan satu langkah berguna; loading, error, submit berhasil, dan keadaan dinonaktifkan dapat dibedakan tanpa penjelasan defensif berulang.
- [x] Peringatan yang membutuhkan tindakan, misalnya token ditolak atau saldo tidak cukup, tampil jelas dan menunjuk penyelesaian. Detail teknis umum, copy "server akan memeriksa", informasi yang sudah terlihat dari UI, serta teks tahap implementasi dibersihkan dari tampilan primer.
- [x] Tombol utama, sekunder, dan tindakan berisiko mempunyai hierarki visual konsisten. Setelah simpan/batal, pengguna kembali ke konteks yang wajar; tidak perlu menelusuri ulang dari beranda hanya karena selesai mengubah satu item.
- [x] Penyembunyian rincian bukan penghapusan kemampuan: riwayat arsip, koreksi pembelian, log yang melewati retensi, filter, copy payload, dan webhook replay tetap dapat diakses melalui alur yang dapat ditemukan.
- [x] Base UI, tema light/dark/system, semantic tokens, label form, fokus, dan responsivitas tetap diterapkan. Tooltip bukan satu-satunya tempat informasi penting; halaman panjang dan tabel tidak menyebabkan overflow horizontal seluruh layar mobile.
- [x] Sertakan bukti visual sebelum/sesudah untuk ringkasan berisi data, daftar/detail transaksi, Merchant, dan Kredit; review satu alur utuh buat pembayaran, temukan hasil, serta isi Kredit. Sertakan keadaan kosong dan error yang representatif.

## Pengujian terarah

- Jalankan typecheck/build frontend dan tes browser terpilih untuk alur yang komponen/route-nya berubah. Pilih dari skenario ringkasan, transaksi, Merchant/koneksi, Kredit, integrasi, dan notifikasi; jangan otomatis memanggil seluruh suite browser maupun backend.
- Tes browser lama boleh disesuaikan dengan tabel/list, label, disclosure, menu, dan tujuan navigasi baru. Untuk informasi yang kini berada di rincian, buka bagian itu lalu pertahankan assertion perilaku/data; jangan menghapus cakupan fitur hanya karena elemen tidak lagi terlihat pada render awal.
- Periksa terutama alokasi/retry dari sisi interaksi, salin link/payload, konteks filter saat kembali dari detail, pembelian Kredit, akses rincian webhook, serta feedback error/pending/sukses. Gunakan fixture dan backend pendukung yang sudah ada tanpa menjalankan suite backend penuh.
- State transaksi dan saldo diuji melalui hasil yang terlihat pada alur terkait; pengujian seluruh ledger/konkurensi/backend diulang pada tiket 28. Jika perubahan konkret menyentuh kontrak/backend, tambahkan tes terarah yang sesuai dan catat alasannya.
- Setelah tes relevan lulus, lakukan review visual mobile/desktop dan keyboard pada halaman yang benar-benar diubah. Catat coverage terpilih, screenshot, hasil, serta pemeriksaan menyeluruh yang ditunda ke tiket 28.

## Comments

Implementasi 2026-11-16 selesai. Audit tugas/informasi ada di
`../dashboard-pengguna-implementation.md`; dokumentasi dan bukti visual
sebelum/sesudah ada di `docs/user-dashboard.md` dan `docs/evidence/31/`.
Typecheck/build lulus; run akhir kumpulan browser terpilih **39/39 lulus**, tanpa
skip (`/tmp/opencode/ticket-31-final-browser.log`). Review Standards dan Spec
terpisah beserta pemeriksaan ulang perbaikan tidak menyisakan masalah konkret.
Tidak ada perubahan backend/kontrak. Suite backend/browser menyeluruh,
restart lintas aplikasi, dan kapasitas tetap ditunda ke tiket 28.
