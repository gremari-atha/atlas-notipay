# 30: Navigasi konsisten dan pengalaman sesuai status login

**What to build:** Pengunjung/Pengguna mendapat navigasi yang sesuai konteks dan status login. Landing menunjukkan jalan kembali ke akun yang sudah aktif; dashboard Pengguna dan Admin mempunyai navigasi konsisten; login/onboarding terasa sederhana dan tidak bersaing dengan menu marketing.

**Blocked by:** 05 — Login Google dengan satu metode per email; 06 — Pemulihan password dan pengelolaan akun; 12 — Konfigurasi Merchant dari gambar QRIS; 29 — Payment page minimalis dan fokus pembayaran.

Status: ready-for-agent

**Acuan:** Revisi UI/UX 2026-11-16; spesifikasi pengalaman frontend dan autentikasi. Tiket 29 terlebih dahulu membentuk checkout mandiri; tiket ini menyusun shell/navigasi halaman lain sambil mempertahankan isolasi checkout. Tiket 31/32 kemudian menyederhanakan isi halaman dashboard.

- [x] Layout marketing, autentikasi/onboarding, dashboard Pengguna, dashboard Admin, dan pembayaran ditentukan oleh konteks halaman. Header/footer marketing tidak membungkus semua route secara universal.
- [x] Landing untuk tamu menyediakan Masuk/Daftar; sesi Pengguna yang valid dan selesai onboarding menampilkan Dashboard sebagai CTA akun. CTA utama landing dan header konsisten, tidak tetap menawarkan pendaftaran seolah pengguna belum login.
- [x] Akun terautentikasi yang belum verifikasi/onboarding mendapat Lanjutkan verifikasi atau Lanjutkan penyiapan menuju langkah sebenarnya. Landing tetap boleh dibaca tanpa dipaksa masuk dashboard.
- [x] Status login berasal dari pemeriksaan sesi yang sudah ada, bukan flag lokal buatan. Initial render/SSR dan navigasi client tidak menampilkan status login yang bertentangan atau sekejap menawarkan Masuk sebagai keadaan yang sudah pasti sebelum sesi diketahui.
- [x] Gangguan pemeriksaan sesi dibedakan dari tidak login. Gunakan keadaan loading/error yang tenang dengan pemulihan relevan, bukan mengubah tampilan menjadi tamu atau menganggap sesi tetap valid tanpa bukti.
- [x] Login/logout, callback Google, reload, serta kembali ke tab memperbarui CTA secara konsisten. Sesi Admin tidak dianggap sebagai sesi Pengguna; link Admin, jika ditampilkan berdasarkan sesi Admin, jelas menuju ruang Admin.
- [x] Halaman login/daftar untuk sesi Pengguna valid mengarahkan ke langkah akun yang benar. Kegagalan sesi atau pembatasan tidak menghasilkan redirect loop atau dashboard yang terbuka tanpa otorisasi.
- [x] Seluruh halaman dashboard Pengguna memakai shell/sidebar yang sama, lokasi akun/logout yang konsisten, penanda menu aktif, judul halaman, dan jalur kembali/breadcrumb bila diperlukan. Sidebar tidak hilang ketika membuka Merchant, Kredit, transaksi, atau akun.
- [x] Menu tidak menduplikasi tujuan sebagai Merchant dan Kelola Merchant atau mencampur anchor ringkasan dengan menu halaman yang membingungkan. Ringkasan, Transaksi, Merchant, Kredit, Integrasi, dan akun/notifikasi dikelompokkan sesuai tugas; koneksi dan pengaturan integrasi tetap mudah ditemukan dalam kelompok terkait.
- [x] Dashboard Admin memakai shell/navigasi tersendiri dengan menu aktif yang konsisten. Keberadaan token/TOTP tidak perlu dijelaskan berulang di header setiap halaman.
- [x] Login, verifikasi, reset password, dan onboarding memakai layout terpusat sederhana. Label, error, dan tindakan utama ringkas; petunjuk tambahan hanya muncul saat membantu langkah yang sedang dilakukan.
- [x] Landing dipadatkan menjadi proposisi produk, cara kerja ringkas, tarif, dan CTA yang jelas. Penjelasan teknis berulang, teks tahap implementasi, serta copy yang tidak lagi sesuai fitur dipindahkan ke bantuan/dokumentasi yang tepat atau diperbarui tanpa membuat klaim live yang belum terbukti.
- [x] Navigasi mobile mempunyai pola buka/tutup yang konsisten, fokus terkelola, serta target sentuh memadai. Desktop menggunakan sidebar yang stabil; font, warna, logo, dan pilihan tema tetap identitas Atlas.
- [x] URL lama/deep link yang sudah digunakan tetap mencapai tujuan yang setara bila susunan frontend berubah. Guard akun, callback, dan halaman publik tidak rusak oleh pemisahan shell.
- [x] Tidak ada notifikasi/identitas Pengguna atau tautan menuju platform yang kembali terpasang pada payment page, termasuk melalui shell error/loading dan ketika pengguna login.
- [x] Sertakan bukti visual landing tamu/login, login/onboarding, dua halaman dashboard Pengguna, dan dua halaman Admin pada mobile/desktop. Review menilai konsistensi perpindahan halaman, bukan hanya screenshot satu halaman awal.

## Pengujian terarah

- Jalankan typecheck/build frontend dan subset browser landing, sesi/login, onboarding, serta navigasi representatif. Sertakan smoke checkout dari tiket 29 karena shell bersama berubah; tidak perlu menjalankan seluruh skenario transaksi atau suite backend.
- Pakai pemeriksaan sesi/stack uji yang sudah ada. Jika harness memerlukan API/PostgreSQL hidup, jalankan sebagai pendukung browser tanpa menambahkan tahap tes backend penuh.
- Perbarui locator, landmark, judul, dan urutan navigasi tes browser lama sesuai UI baru. Pertahankan assertion metode login, onboarding wajib, guard, perbedaan sesi Admin/Pengguna, dan tujuan callback.
- Uji tamu, Pengguna selesai onboarding, Pengguna perlu verifikasi/setup, sesi habis, error pemeriksaan sesi, dan logout. Pastikan CTA berubah pada keadaan yang benar, bukan hanya setelah reload manual tertentu.
- Smoke header/sidebar pada satu route tiap konteks dan cek keyboard/mobile; lakukan pengujian terarah lebih luas hanya jika perubahan shell memang memengaruhi halaman tambahan.
- Tes backend tambahan hanya atas perubahan/temuan konkret terkait kontrak, bukan karena tiket menyentuh sesi di frontend. Catat pemilihan tes dan alasannya; full suite dijalankan pada tiket 28 setelah seluruh revisi UI selesai.

## Comments

### Implementasi — 2026-11-16

- Baseline `ee51de0df789d982d8278b10ec2478b09d48780c`, branch `main`. Perubahan pengguna pada tiket 28 serta tiket 31/32 tidak disertakan. Seam TDD disetujui: browser melalui API/sesi/PostgreSQL dan transport email/Google/provider terkontrol; kontrol jaringan/waktu hanya untuk gangguan/loading/expiry.
- Shell marketing, autentikasi/onboarding, Pengguna, Admin, dan checkout dipisah tanpa mengubah URL. Definisi navigasi tunggal dipakai shell dan notifikasi. Sidebar/Breadcrumb shadcn berbasis Base UI dan Sheet bersama menyediakan menu aktif, jalur kembali, fokus keyboard/mobile, dan lokasi logout konsisten. Pembuatan pembayaran ditemukan melalui halaman Transaksi menuju `/transaksi/baru`.
- CTA SSR/client berasal dari pemeriksaan sesi yang sama; hanya 401 berarti tamu. Verifikasi/setup mendapat langkah sebenarnya; kegagalan tidak dianggap login/tamu valid. Kembali ke tab memperbarui status tanpa menghapus draf. Guard, callback, pemisahan sesi Admin/Pengguna, dan isolasi `/pay/*` tetap dipertahankan.
- TDD red→green mengunci CTA SSR, navigasi workspace/mobile, error/pemulihan sesi, dan kontras tombol hover. Regresi expiry diuji tiga kali setelah memastikan hydration lewat interaksi tema. Respons yang terlambat tidak boleh mengganti hasil lebih baru. Hover primer sekarang memakai token solid, bukan opacity yang menurunkan kontras; aturan axe tidak dinonaktifkan.
- **Typecheck dan build frontend lulus.** Run luas terakhir: 57/58 lulus; satu pengambilan bukti membaca transisi sebelum halaman tujuan siap. Setelah tes menunggu tujuan/API/transisi, rerun navigasi/UI/checkout **26/26 lulus**, termasuk bukti visual tersebut. Seluruh 58 skenario normal telah lulus pada eksekusi relevannya, bukan klaim satu run luas tanpa gagal. Perintah dan log terperinci: [docs/navigation.md](../../../docs/navigation.md).
- **20 bukti visual** dari stack nyata disimpan di `docs/evidence/30/`; inspeksi manual membandingkan Merchant/Kredit dan Transaksi/Pengaturan Admin pada desktop/mobile, panel aktif, login/onboarding, serta CTA landing tamu/Pengguna. Sidebar dan lokasi akun stabil; panel mobile tidak memotong menu/logout dan menutup setelah navigasi. Setiap permukaan bukti lolos pemeriksaan overflow dan axe A/AA.
- **Dua skenario outage PostgreSQL nyata lulus**, mencakup SSR tanpa JavaScript/hydration, sesi Pengguna/Admin yang sesuai, serta checkout tamu/Pengguna/Admin tanpa navigasi platform. Cookie Admin ditambahkan pada fixture outage Admin: tanpa cookie tersebut backend memang benar mengembalikan login, bukan error layanan. Run akhir memakai satu smoke pemisahan Admin dan dua outage, semuanya lulus tanpa skip; log `/tmp/opencode/atlas-30-outage-final.log`.
- Full suite backend/lintas aplikasi, restart menyeluruh, dan kapasitas **ditunda ke tiket 28**. Penyederhanaan isi dashboard utama tetap tiket 31/32. Tidak ada perubahan kontrak/migrasi/backend; fixture sintetis tidak diklaim sebagai verifikasi Google/Shopee live.

#### Review Standards

- Dua temuan awal ditutup: komposisi Sidebar/Breadcrumb shadcn dan satu sumber klasifikasi route. Pemeriksaan ulang primitive dan perbaikan terakhir tidak menemukan pelanggaran atau smell signifikan tersisa.

#### Review Spec

- Review terpisah terhadap tiket 30 dan pemeriksaan ulang perbaikan terakhir tidak menemukan kekurangan konkret atau perluasan lingkup. Pengujian dan bukti visual melengkapi review kode.
