# Atlas Notipay — Catatan keputusan Q1–Q55

Catatan historis sesi grilling yang telah dikonfirmasi pengguna. Spesifikasi implementasi kanonis diterbitkan dalam dokumen spec pada direktori yang sama; catatan ini mempertahankan asal keputusan dan temuan riset.

## Sumber dan cara membaca

- Konsep awal: `research-docs/README.md`.
- Riset provider: `research-docs/shopeepay-merchant-transaction.md`.
- Konversi QRIS: `research-docs/qris-static-to-dynamic.md`.
- Istilah kanonis: `GLOSSARY.md`.
- Keputusan putaran 1 berasal dari jawaban pengguna atas Q1–Q13.
- Keputusan putaran 2 berasal dari jawaban pengguna atas Q14–Q25.
- Keputusan putaran 3 berasal dari jawaban pengguna atas Q26–Q39, termasuk tambahan fitur notifikasi.
- Keputusan putaran 4 berasal dari persetujuan pengguna atas Q40–Q51, dengan PostgreSQL sebagai satu-satunya penyimpanan persisten data aplikasi pada fase awal.
- Keputusan putaran 5 berasal dari persetujuan pengguna atas Q52–Q55. Polling status halaman pembayaran menggunakan 10 detik, menggantikan rekomendasi 3 detik; pembaruan jumlah notifikasi tetap 30 detik.
- Jika bertentangan dengan konsep awal, keputusan eksplisit pengguna di bawah memperbarui konsep tersebut.
- Bagian terbuka bukan persetujuan terhadap rekomendasi agen.

## 1. Fondasi dari konsep awal

- Backend Go dan PostgreSQL 18.
- Satu source frontend TanStack Start SSR: landing page, dashboard pengguna, halaman pembayaran publik, dan dashboard admin.
- Tailwind CSS dengan shadcn/ui berbasis Base UI.
- Tidak menggunakan arbitrary value pada class kustom; nilai tambahan didefinisikan melalui tema CSS global. Arbitrary value bawaan komponen shadcn boleh dipertahankan, tetapi modifikasi tetap mengikuti aturan kustom.
- Referensi desain pada konsep awal ditulis sebagai `../../atlas/atlas-dashboard`. Pemeriksaan filesystem menemukan project di `/home/arrosa/projects/atlas/atlas-dashboard` (relatif dari root Atlas Notipay: `../atlas/atlas-dashboard`); lokasi relatif awal tidak ditemukan.
- Bahasa visual referensi disetujui untuk seluruh permukaan Atlas Notipay: palet cyan/teal, font Inter untuk teks dan Montserrat untuk heading, kartu membulat, serta tema light/dark/system (Q39).
- Dashboard pengguna dan admin memakai sidebar desktop yang menjadi panel pada mobile. Onboarding dan halaman pembayaran memakai layout terpusat yang diutamakan untuk layar ponsel.
- Logo tersedia di `research-docs/logo.svg`.
- Landing page menjelaskan produk, cara kerja, dan model kredit; tersedia syarat dan ketentuan serta kebijakan privasi.
- Provider pertama adalah ShopeePay merchant. Provider lain serta penerimaan notifikasi provider melalui webhook merupakan arah pengembangan, bukan integrasi versi awal.
- Pengguna dapat memiliki beberapa merchant; setiap transaksi pembayaran harus memilih satu merchant.
- Input QRIS statis dapat berupa payload teks atau gambar yang didekode.
- Konversi QRIS dilakukan sesuai dokumen teknis; input dinamis bukan format konfigurasi yang diterima untuk versi ini.
- Halaman pembayaran menampilkan QRIS, informasi transaksi, panduan, dan kontak WhatsApp milik pengguna yang dikonfigurasi pada merchant.
- API mendukung pembuatan transaksi dalam mode halaman pembayaran atau payload QRIS, serta pengecekan status.
- API key dapat dibuat lebih dari satu dengan nama, hanya ditampilkan utuh sekali, dan dapat dihapus/dicabut.
- Resend digunakan untuk email verifikasi, reset password, dan email layanan terkait.
- Satu merchant khusus admin digunakan untuk pembayaran pembelian kredit.
- Admin dapat memberikan kredit kepada satu pengguna, beberapa pengguna, atau semua pengguna.

## 2. Kapasitas dan efisiensi — Q2 disepakati

- Target uji awal: 1.000 transaksi aktif bersamaan; jumlah sumber pengecekan juga harus dicatat.
- Ini acuan pengembangan dan pengujian, bukan batas kapasitas produk yang mutlak atau klaim kapasitas yang sudah terbukti.
- Desain sejak awal harus efisien untuk banyak transaksi aktif.
- Skala ratusan ribu sampai jutaan transaksi memerlukan evaluasi arsitektur dan infrastruktur tersendiri.

### Polling — Q31 disepakati

- Satu penjadwal ringan menentukan koneksi provider yang perlu diperiksa; pekerjaan pengecekan dibagi per koneksi, bukan per transaksi.
- Pekerja memeriksa beberapa koneksi berbeda secara paralel dengan konkurensi terbatas.
- Target interval 10 detik per koneksi; waktu mulai disebar untuk menghindari semua koneksi mengirim permintaan bersamaan.
- Tidak boleh ada dua pekerjaan pengecekan berjalan bersamaan untuk koneksi yang sama.
- Pagination merupakan bagian dari satu pekerjaan pengecekan.
- Hasil daftar transaksi provider dipakai bersama untuk seluruh transaksi aktif pada koneksi tersebut.
- Koneksi tanpa transaksi aktif tidak dipoll.
- Jika provider lambat atau gagal, interval aktual dapat lebih panjang; retry memakai jeda bertambah.

### Koneksi provider — Q18 disepakati

- Koneksi provider terpisah secara konsep dari merchant dan mewakili akses ke satu akun provider.
- Beberapa merchant dalam akun pengguna yang sama dapat menggunakan koneksi yang sama, dengan filter outlet masing-masing.
- Saat membuat merchant pertama, pengguna memasukkan token; merchant berikutnya dapat menggunakan koneksi yang sudah ada.
- Pergantian token dilakukan pada koneksi provider tersebut.
- Koneksi tidak dibagikan antarpengguna Atlas.
- Identitas akun provider dan cara mengenali koneksi yang menduplikasi sumber yang sama belum dibuktikan dari integrasi.

### Kegagalan provider — Q32 disepakati

- Koneksi yang belum pernah diuji tetap dapat digunakan membuat transaksi.
- Penolakan kredensial yang jelas dari provider menghentikan pembuatan transaksi baru pada merchant terkait sampai token diperbarui.
- Pembaruan token mengizinkan percobaan kembali tanpa kewajiban verifikasi onboarding.
- Gangguan sementara seperti timeout ditangani melalui retry, ditampilkan sebagai gangguan, dan tidak otomatis memblokir pembuatan transaksi.
- Transaksi aktif tetap mengikuti tenggat pembayaran dan jendela pengecekannya.
- Dashboard tetap dapat dibuka untuk memperbaiki konfigurasi.
- Kondisi seperti token invalid menjadi pemicu notifikasi pengguna, dengan pengendalian kejadian berulang sesuai Q40–Q42.

## 3. Expiry dan tarif — Q3 dan Q6 disepakati

- Expiry diatur global oleh admin; default 15 menit.
- Pengguna dan merchant tidak memiliki override expiry.
- Batas waktu disimpan ketika transaksi dibuat. Perubahan konfigurasi admin hanya berlaku untuk transaksi baru.
- QRIS disembunyikan pada halaman pembayaran setelah batas pembayaran berakhir; QRIS yang telah disalin tetap mungkin digunakan di luar Atlas.
- Tarif biaya layanan global, default 0,5%, tanpa tarif khusus per pengguna pada versi awal.
- Tarif disimpan ketika transaksi dibuat; perubahan admin tidak mengubah biaya transaksi yang sudah dibuat.
- Dasar biaya adalah nominal pokok, tidak termasuk kode unik.
- Nominal pembayaran menggunakan rupiah bulat dan biaya menggunakan kredit bulat.
- Biaya dihitung tepat lalu dibulatkan ke kredit terdekat: pecahan di bawah 0,5 turun, pecahan 0,5 atau lebih naik (Q15). Tidak menggunakan floating-point untuk perhitungan biaya.
- Tidak ada keputusan untuk menetapkan biaya minimum selain hasil pembulatan tersebut.

### Jendela penyelesaian pengecekan — Q19 disepakati

- Setelah tenggat pembayaran, QRIS disembunyikan dan tersedia jendela pengecekan tambahan 2 menit.
- Halaman menyatakan pembayaran sedang diperiksa selama jendela tersebut.
- Jendela ini bukan perpanjangan waktu pembayaran.
- Sukses hanya diakui jika bukti provider menunjukkan pembayaran terjadi dalam rentang waktu yang diperbolehkan.
- Pembayaran yang benar-benar dilakukan setelah tenggat tidak otomatis disukseskan.
- Setelah jendela berakhir, pengecekan otomatis untuk transaksi itu berhenti.
- Makna timestamp provider perlu dibuktikan sebelum dipakai untuk aturan ini.
- Batas waktu inklusif/eksklusif masih perlu ditetapkan.

### Status dan finalitas — Q30 disepakati

| Status | Arti |
| --- | --- |
| `pending` | Masih dalam waktu pembayaran |
| `verifying` | Waktu pembayaran berakhir dan pengecekan tambahan masih berlangsung |
| `success` | Pembayaran yang memenuhi ketentuan ditemukan |
| `expired` | Jendela pengecekan berakhir tanpa pembayaran yang dapat dikonfirmasi |

- `success` dan `expired` final, termasuk jika data provider baru muncul setelah jendela pengecekan selesai.
- Tidak ada pembatalan transaksi atau tombol paksa sukses pada versi awal.
- Halaman expired menyatakan pembayaran tidak terkonfirmasi dalam batas waktu, bukan memastikan bahwa uang tidak terkirim.
- Masalah pembayaran di luar ketentuan ditangani pengguna dengan pembayar.

## 4. Kredit — Q4 diperjelas oleh Q14; Q5, Q7, Q15–Q16 dan Q25 disepakati

### Sifat saldo

- Satu kredit membayar Rp1 biaya layanan.
- Kredit merupakan saldo layanan, tidak dapat ditransfer, dicairkan, atau direfund.
- Kredit bonus dan kredit berbayar memiliki kegunaan yang sama.
- Pembelian kredit dan pemberian kredit tampil pada riwayat kredit yang sama, dengan jenis yang dibedakan.

### Kelayakan membuat transaksi

- Pengguna menginginkan pemeriksaan kecukupan kredit saat membuat transaksi baru; jika tidak cukup, kembalikan error.
- Pengguna tidak menginginkan penahanan kredit sementara.
- Biaya layanan tetap dipotong ketika transaksi berhasil, sesuai konsep awal.
- Jika beberapa transaksi lolos menggunakan saldo yang sama lalu berhasil, semuanya tetap dicatat sukses dan seluruh biayanya dipotong, meskipun saldo menjadi negatif (Q14).
- Transaksi pembayaran baru ditolak sampai saldo kembali mencukupi biaya transaksi yang ingin dibuat.
- Penambahan saldo berikutnya terlebih dahulu menutup saldo negatif.

### Pembelian kredit — Q16 dan Q26

- Kredit yang diterima sama dengan nominal pokok pembelian; kode unik tidak menambah kredit.
- Contoh: pembelian 50.000 kredit dengan kode unik 7 dibayar Rp50.007 dan memberikan 50.000 kredit.
- Pembelian kredit tidak dikenai biaya layanan Atlas.
- Pengguna dapat membeli kredit ketika saldo kosong atau negatif.
- Minimum pembelian 10.000 kredit, dengan nominal dalam kelipatan 1.000.
- Pengguna memperbarui keputusan tanpa batas atas: maksimum nominal pokok pembelian kredit adalah Rp5.000.000 (Q26).
- Kode unik ditambahkan di luar nominal pokok; total pembayaran tetap harus memenuhi batas kanal QRIS.

### Penyelesaian pembelian kredit expired — Q44 disepakati

- Jika pembayaran pembelian kredit perlu ditangani setelah expired, status pembelian tetap `expired`.
- Setelah memeriksa pembayaran, admin dapat membuat penyesuaian kredit yang ditautkan ke pembelian, dengan alasan dan referensi pembayaran.
- Penyesuaian dicatat terpisah tanpa mengubah transaksi menjadi sukses.
- Penyelesaian yang sama tidak boleh diterapkan dua kali.
- Halaman pembelian kredit menampilkan kontak bantuan milik Atlas.

### Pemberian kredit massal — Q25

- Penerima ditentukan saat tindakan dimulai: daftar pengguna terpilih atau seluruh akun terverifikasi yang ada saat itu.
- Akun yang baru memenuhi syarat setelah proses dimulai tidak ikut tindakan tersebut.
- Setiap penerima memperoleh kredit tepat satu kali per tindakan, termasuk jika proses terputus dan dilanjutkan.
- Alasan pemberian wajib diisi admin.
- Admin dapat melihat progres dan hasil pemberian.
- Admin dapat menyertakan judul dan isi pesan opsional yang masuk ke notifikasi penerima, baik pada pemberian tunggal maupun massal (tambahan pengguna setelah Q39).

### Refund pembayaran pembeli

- Pengembalian uang kepada pembayar dilakukan langsung oleh pengguna.
- Atlas tidak menjalankan refund pembayaran pada versi awal.
- Biaya layanan tidak otomatis dikembalikan ketika pengguna melakukan refund kepada pembayar.
- Kesalahan pencatatan Atlas dapat dikoreksi melalui penyesuaian kredit yang tercatat; ini berbeda dari refund saldo kredit.

## 5. Pembatasan admin — Q8 disepakati

- Blokir transaksi menghentikan pembuatan transaksi pembayaran baru.
- Transaksi aktif tetap dipantau dan webhook-nya tetap dikirim.
- Pengguna yang diblokir transaksinya tetap dapat login dan melihat riwayat.
- Pembekuan akses akun adalah tindakan admin tersendiri (Q38).
- Pembekuan membatalkan sesi pengguna dan menolak API key selama akun dibekukan; pembuatan pembayaran dan pembelian kredit baru dihentikan.
- Transaksi aktif, halaman pembayaran terkait, pencatatan hasil, dan webhook tetap diproses.
- Riwayat serta saldo tidak dihapus. Admin dapat membuka pembekuan kembali.

## 6. Autentikasi pengguna dan bonus — Q9 disepakati dengan tambahan

- Tersedia pendaftaran/login email-password dan Google OAuth.
- Satu email hanya memiliki satu metode login. Tidak ada penggabungan atau penautan kedua metode pada versi ini.
- Login melalui metode berbeda untuk email yang sudah terdaftar harus ditolak dengan pesan bahwa akun menggunakan metode login lain.
- Email harus terverifikasi sebelum memperoleh bonus atau membuat transaksi pembayaran.
- Email Google memenuhi verifikasi jika Google menyatakannya terverifikasi.
- Bonus 1.000 kredit diberikan sekali per akun setelah email terverifikasi.
- Percobaan login/pendaftaran ulang terhadap akun yang sama tidak memberi bonus baru.

### Urutan dan masa berlaku autentikasi — Q48 disepakati

- Email/password: daftar, verifikasi email, bonus kredit, konfigurasi merchant, kemudian dashboard.
- Google dengan email terverifikasi: login pertama, bonus kredit, konfigurasi merchant, kemudian dashboard.
- Tautan verifikasi email berlaku 24 jam.
- Tautan reset password berlaku 1 jam dan hanya dapat digunakan sekali.
- Sesi pengguna berlaku maksimal 7 hari; reset password membatalkan sesi lama.

## 7. Onboarding wajib — Q13, Q21 dan Q22 mengikuti pilihan pengguna

- Setelah identitas email terverifikasi sesuai Q48, pengguna diarahkan ke form konfigurasi merchant pertama.
- Dashboard tidak dapat dibuka sebelum satu merchant selesai dikonfigurasi.
- Jika setup belum selesai dan pengguna membuka browser lain, tampilkan form setup kembali.
- Tidak perlu menyinkronkan atau menyimpan draf isian dari browser sebelumnya.
- Dashboard baru dapat dibuka setelah konfigurasi merchant selesai.
- Pengguna menetapkan bahwa setup selesai cukup dengan memiliki minimal satu data merchant. Tidak diperlukan keberhasilan mengambil data transaksi provider untuk membuka dashboard (Q21).
- Kesalahan konfigurasi menjadi tanggung jawab pengguna; validasi bentuk input lokal tetap dilakukan sesuai Q33 di bawah.
- Kewajiban onboarding berlaku sampai merchant pertama dibuat. Setelah itu dashboard tetap dapat diakses meskipun token provider tidak valid atau merchant terakhir diarsipkan (Q22).
- Jika tidak ada merchant yang siap menerima pembayaran, pembuatan transaksi dinonaktifkan sampai diperbaiki; definisi kesiapan tidak boleh diasumsikan mensyaratkan pengujian provider sebelum onboarding selesai.
- Urutan layar verifikasi email mengikuti Q48. Gangguan provider mengikuti Q32.

### Validasi merchant — Q33 disepakati

- Nama, kode, QRIS statis, pilihan koneksi/provider, dan konfigurasi kode unik wajib valid.
- Koneksi baru membutuhkan token yang tidak kosong.
- Kode merchant unik dalam akun pengguna dan tidak mengandung spasi; karakter yang diperbolehkan mengikuti konsep awal (huruf/angka, `-`, `_`).
- Kontak WhatsApp wajib diisi dengan format nomor valid.
- URL webhook opsional; jika diisi, bentuk URL harus valid.
- Payload QRIS diperiksa secara lokal, termasuk struktur dan CRC sesuai dokumen konversi.
- Tidak ada panggilan provider atau pembayaran percobaan sebagai syarat penyimpanan merchant.
- Merchant pertama yang berhasil disimpan langsung memenuhi onboarding.

### Perubahan dan pengarsipan merchant — Q34 disepakati

- Kode merchant tetap setelah dibuat agar referensi API stabil.
- Nama dan kontak dapat diubah; transaksi lama mempertahankan informasi saat dibuat.
- QRIS, koneksi, dan filter outlet tidak boleh diubah selama masih ada transaksi aktif yang perlu diperiksa.
- Token dapat diperbarui untuk akun provider yang sama.
- Pengarsipan menghentikan transaksi baru, tetapi transaksi aktif tetap diproses.
- Merchant yang pernah digunakan tidak dihapus permanen; riwayat tetap tersedia.

## 8. Redirect dan webhook — Q10 disepakati

- Callback URL adalah alamat kembali browser setelah hasil pembayaran tersedia, ketika halaman masih terbuka.
- Redirect tidak dijamin terjadi apabila pembayar menutup halaman.
- Query URL membawa referensi transaksi dan petunjuk status untuk tampilan, bukan bukti pembayaran.
- Aplikasi pengguna memastikan status melalui API Atlas atau webhook tervalidasi.
- Webhook dikirim terlepas dari keadaan browser pembayar.

### Perilaku halaman pembayaran — Q37 disepakati

- Setelah `success` atau `expired`, hasil ditampilkan selama 5 detik sebelum redirect ke callback URL, jika tersedia.
- Tersedia tombol kembali sekarang.
- Tidak melakukan redirect saat `verifying`.
- Transaksi dari dashboard boleh tanpa callback; pembayar tetap melihat hasil di halaman Atlas.
- Callback wajib untuk mode halaman pembayaran yang dibuat melalui API, mengikuti konsep awal.

### Pembaruan status frontend — Q54 disepakati dengan perubahan interval

- Halaman pembayaran meminta status tersimpan dari API Atlas setiap 10 detik selama transaksi aktif.
- Polling browser berhenti ketika status final.
- Saat tab tersembunyi, polling browser dijeda. Saat tab kembali terlihat, status segera diperbarui.
- Jumlah notifikasi diperbarui setiap 30 detik saat dashboard aktif, serta ketika pengguna kembali ke tab.
- API pengecekan status membaca hasil tersimpan; tidak memicu permintaan provider tersendiri.
- Pengecekan provider tetap dilakukan worker per koneksi dan tidak bergantung pada keberadaan browser pembayar.
- Interval polling provider dan browser masing-masing 10 detik. Tambahan latensi dari kedua jadwal dapat mendekati 20 detik, di luar waktu respons jaringan, antrean, serta keterlambatan data provider; interval bukan jaminan latensi deteksi maksimum.
- Tenggat QRIS tetap mengikuti waktu expiry transaksi; interval polling browser tidak memperpanjang waktu pembayaran atau jendela pengecekan.

### Kontrak pengiriman — Q23

- Pengiriman diulang dengan jeda bertambah, maksimal selama 1 jam; pengguna mengganti rekomendasi awal 24 jam.
- Satu perubahan status memiliki `event_id` tetap meskipun pengiriman diulang.
- Penerima menangani duplikasi; urutan kedatangan tidak dijamin.
- Event menyertakan versi status agar event lama dapat dikenali dan tidak menimpa status baru.
- Signature menggunakan HMAC-SHA256 dengan secret merchant, atas timestamp pengiriman dan body mentah.
- Setiap percobaan pengiriman memakai timestamp/signature baru dengan `event_id` tetap.
- Dashboard menyediakan riwayat pengiriman dan tindakan kirim ulang.
- Jadwal retry tepatnya dan format signature masih perlu dirinci dalam kontrak teknis.

### Pembuatan event dan URL opsional — Q45 disepakati

- Event dibuat pada pembuatan transaksi (`pending`) dan setiap perubahan status berikutnya.
- Jika URL tersedia saat event terjadi, pengiriman otomatis dimulai.
- Jika URL belum tersedia, event disimpan tanpa pengiriman otomatis.
- Penambahan URL kemudian tidak otomatis mengirim seluruh event lama.
- Pengguna dapat mengirim ulang event lama secara manual menggunakan URL dan secret terbaru.

### Perubahan konfigurasi pengiriman — Q35 disepakati

- Isi event dan `event_id` tetap; setiap percobaan pengiriman menggunakan URL serta secret merchant terbaru.
- Rotasi secret berlaku untuk pengiriman berikutnya; permintaan yang telah dikirim tidak dapat ditarik kembali.
- Retry otomatis tetap berhenti setelah jendela 1 jam.
- Kirim ulang manual memulai jendela pengiriman baru dengan `event_id` yang sama.

## 9. API dan idempotensi — Q11, Q17 dan Q24 disepakati

- API pembuatan transaksi harus mendukung pengulangan aman menggunakan idempotency key.
- Permintaan identik dengan key yang sama mengembalikan transaksi sebelumnya.
- Key sama dengan isi permintaan berbeda ditolak.
- Dashboard juga harus terlindungi dari klik ganda.
- Aplikasi pemanggil membuat key sebelum mengirim permintaan dan menggunakan key yang sama untuk retry dari maksud pembuatan pembayaran yang sama.
- Header yang dipakai adalah `Idempotency-Key`.
- Format key adalah string, tidak wajib UUID. Dashboard Atlas boleh menggunakan UUID.
- Key berlaku dalam lingkup akun pengguna dan operasi pembuatan transaksi, bukan per API key; rotasi API key tidak membuat retry menjadi pembayaran baru.
- Key yang telah menghasilkan transaksi tetap terikat selama catatan transaksi disimpan.
- Retry identik mengembalikan transaksi yang sama tanpa efek tambahan.

### Perilaku retry — Q46 disepakati

- Key tidak kosong, maksimal 128 karakter, dan case-sensitive.
- Permintaan bersamaan dengan key sama hanya menghasilkan satu transaksi.
- Jika transaksi telah terbentuk, retry mengembalikan transaksi tersebut dengan status terbaru, tanpa pemeriksaan ulang kelayakan saldo atau efek tambahan.
- Autentikasi dan pembekuan akun tetap diperiksa.
- Jika validasi gagal sebelum transaksi terbentuk, key belum terikat; permintaan dapat diperbaiki dan dicoba ulang.
- Setelah terikat, key dengan isi berbeda ditolak.
- Masa penyimpanan ikatan mengikuti riwayat transaksi sesuai Q47.

### Cakupan API awal — Q24

- Buat transaksi pembayaran.
- Ambil detail/status transaksi pembayaran.
- Daftar transaksi dengan filter dan pagination.
- Daftar merchant beserta kode dan kesiapan menerima pembayaran.
- Lihat saldo kredit.
- Semua API key memiliki cakupan yang sama untuk seluruh merchant milik pengguna tersebut; belum ada izin granular per key.
- Pengaturan kredensial provider, API key, dan konfigurasi akun dilakukan melalui dashboard.

### Data integrasi transaksi — Q36 disepakati

- `reference_id` opsional menghubungkan transaksi dengan pesanan aplikasi pengguna.
- Deskripsi singkat dan metadata berukuran terbatas bersifat opsional.
- Referensi dan metadata dikembalikan melalui API serta webhook.
- `reference_id` tidak wajib unik: satu pesanan dapat mempunyai beberapa percobaan pembayaran dengan idempotency key berbeda.
- Metadata tidak otomatis ditampilkan pada halaman publik.

## 10. Autentikasi dan pemulihan admin — Q12 disepakati dengan tambahan

- Satu admin dengan akses penuh.
- Login menggunakan token admin dari environment dan TOTP.
- Setelah login, browser menggunakan sesi maksimal 1 jam (Q48); token admin bukan kredensial yang dikirim terus pada setiap tindakan.
- Pemulihan dijalankan manual oleh admin melalui akses server, menggunakan program/script Go yang tersedia bersama server Go.
- Pemulihan mengubah konfigurasi autentikasi dan membatalkan semua sesi admin lama.

### Inisialisasi dan pemulihan TOTP — Q55 disepakati

- Token admin tetap berasal dari environment.
- Konfigurasi TOTP disimpan terenkripsi di PostgreSQL; kunci enkripsi berasal dari environment.
- CLI Go menyediakan inisialisasi dan reset TOTP.
- Reset mengganti konfigurasi TOTP dan membatalkan seluruh sesi admin lama.
- Pemulihan perangkat TOTP menggunakan CLI tersebut.
- Jika token admin juga perlu diganti, nilainya diubah pada environment dan proses aplikasi dimuat ulang.

## 11. Fakta provider dan ketidakpastian teknis

- Pengguna menyatakan telah menguji ShopeePay merchant dan memperoleh hasil yang konsisten.
- Dokumen teknis yang tersedia adalah analisis implementasi pihak ketiga; contoh respons di dalamnya disebut ilustratif.
- Normalisasi nominal dengan menghapus semua tanda titik/koma tidak aman untuk semua kemungkinan format desimal; kontrak aktual perlu dibuktikan sebelum digunakan untuk keputusan pembayaran.
- Arti timestamp provider, cakupan kredensial, identitas outlet yang stabil, identitas transaksi untuk deduplikasi, dan perilaku pagination perlu dikonfirmasi dari bukti integrasi.
- QRIS hasil konversi tidak membawa identitas transaksi Atlas ataupun expiry yang ditegakkan provider.
- Nominal, waktu, dan status sukses saja tidak membuktikan pembayaran berasal dari permintaan tertentu apabila terdapat pembayaran lain yang tidak dapat dibedakan.

### Pemeriksaan tambahan repo referensi

- Repo publik diperiksa pada commit [`4fbcbd0ad380cc232890e563bcabfec0ad313faa`](https://github.com/ahmadzakiyox/shoppepay-api-gateway/tree/4fbcbd0ad380cc232890e563bcabfec0ad313faa).
- README berisi contoh keluaran gateway, bukan bukti respons mentah provider. Tidak ditemukan fixture, pengujian, rekaman respons mentah, atau `server.readable.js` dalam tree commit tersebut.
- Source publik `server.js` terobfuscasi; pemeriksaan dilakukan dengan membaca teks tanpa menjalankannya.
- Deduplikasi berdasarkan `transactionId` dalam Map pada gateway adalah pilihan implementasi penulis, bukan bukti keunikan ID lintas akun provider.
- Token yang berbeda digunakan untuk memilih akses akun, tetapi repo tidak mendokumentasikan identitas akun/outlet permanen yang stabil setelah pergantian token.
- Parser nominal menghapus titik dan koma; format mentah nominal per transaksi tetap belum terbukti.
- Arti `createTime` sebagai waktu keberhasilan pembayaran tetap belum terbukti. Field tersebut tidak boleh diberi makna `paidAt` hanya berdasarkan referensi ini.
- Ketidakpastian tersebut merupakan pekerjaan verifikasi integrasi, bukan pertanyaan preferensi produk atau alasan untuk meminta pengguna menebak perilaku provider.

### Batas pencocokan yang diterima — Q20

- Pengguna menyetujui rekomendasi penggunaan QRIS khusus pembayaran melalui Atlas, tidak digunakan bersamaan oleh kasir atau sistem pencocokan lain.
- Pengguna menerima bahwa integrasi tidak resmi bekerja berdasarkan ketentuan validasi yang ditetapkan, bukan keterikatan resmi transaksi provider dengan permintaan Atlas.
- ID transaksi provider harus digunakan untuk mencegah pemakaian ulang transaksi provider yang sudah dikaitkan.
- Waktu transaksi provider dibandingkan dengan waktu transaksi Atlas dibuat; rentang pembayaran juga harus mengikuti keputusan Q19.
- Pengguna menerima risiko bahwa pembayaran lain yang memenuhi ketentuan validasi tetap dapat diakui. Atlas tidak mengambil tanggung jawab atas salah kait yang timbul dari kondisi tersebut; penjelasan risiko harus tercakup dalam informasi produk/ketentuannya.
- Pengguna menyebut `createTime` sebagai contoh waktu transaksi berhasil. Dokumen riset yang tersedia baru menunjukkan penggunaan field tersebut, belum membuktikan semantiknya sebagai waktu keberhasilan; verifikasi makna field tetap terbuka.

### Alokasi nominal — Q27 dan Q28 disepakati

- Yang harus unik adalah total pembayaran, bukan nilai kode unik saja.
- Tidak boleh ada dua transaksi aktif dalam koneksi provider yang sama dengan total pembayaran sama, termasuk lintas merchant dan selama jendela pengecekan.
- Pemilihan dan penyimpanan nominal harus aman terhadap permintaan bersamaan.
- Jika seluruh pilihan nominal dalam rentang kode unik bentrok, pembuatan transaksi ditolak dengan error nominal tersedia habis.
- Default rentang kode unik per merchant adalah 0–999 inklusif.
- Minimum boleh 0; minimum dan maksimum boleh sama.
- Pengguna dapat memperbesar rentang, tetapi maksimum harus berupa bilangan bulat konkret dan hasil total pembayaran tetap valid untuk QRIS.
- Total pembayaran boleh langsung digunakan kembali setelah `success` atau `expired`, tanpa masa tunggu tambahan (Q43).
- Selama `pending` dan `verifying`, nominal tetap terkunci.
- ID provider yang sudah digunakan tetap tidak boleh dipakai kembali. Risiko pembayaran baru melalui salinan QRIS lama tetap termasuk risiko pencocokan yang diterima pengguna.

### Pemilihan kandidat pembayaran — Q29 disepakati

- Jika hasil pengecekan lengkap berisi beberapa kandidat provider yang memenuhi ketentuan, pilih kandidat dengan waktu pembayaran terawal; waktu sama dibedakan dengan urutan ID provider.
- Satu transaksi Atlas hanya memakai satu transaksi provider.
- Kandidat lainnya tidak menghasilkan pemotongan biaya atau penambahan kredit kedua pada transaksi Atlas yang sama.
- Nominal harus cocok tepat; tidak menggabungkan pembayaran kurang, lebih, atau beberapa pembayaran kecil.
- ID transaksi provider yang sudah digunakan tidak boleh digunakan kembali; cakupan identitas provider untuk deduplikasi masih perlu dibuktikan dari integrasi.

### Batas kanal dari sumber primer

- [PADG 24/1/PADG/2022](https://www.bi.go.id/id/publikasi/peraturan/Pages/PADG_240122.aspx), diterbitkan 25 Februari 2022 dan berlaku 1 Maret 2022, menaikkan batas QRIS menjadi Rp10.000.000 per transaksi.
- [Halaman QRIS Bank Indonesia](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/kanal-layanan/QRIS/default.aspx) yang diperiksa pada sesi ini masih menyatakan batas tersebut dan kemungkinan batas kumulatif harian/bulanan dari penerbit berdasarkan manajemen risiko. Tanggal pembaruan halaman tidak ditampilkan.
- Fakta ini digunakan untuk pembayaran QRIS MPM domestik; limit aktual akun/provider Atlas belum diuji.
- Batas kanal berlaku pada total pembayaran, termasuk kode unik, bukan hanya nominal pokok.
- Panjang/format nominal tag 54 dari dokumen EMVCo primer belum berhasil diverifikasi dalam penelusuran ini.

## 12. Notifikasi pengguna — Q40–Q42 disepakati

- Halaman notifikasi menampilkan judul, isi, waktu, status dibaca, dan tautan ke objek terkait.
- Header dashboard memiliki ikon lonceng dan jumlah notifikasi belum dibaca.
- Tersedia filter belum dibaca, tandai dibaca, dan tandai semua dibaca.
- Notifikasi operasional berada di dashboard; belum ada pengiriman email tambahan untuk notifikasi ini.

### Pemicu

- Token provider ditolak.
- Koneksi yang bermasalah berhasil digunakan kembali.
- Webhook tetap gagal setelah jendela retry 1 jam.
- Pembelian kredit berhasil.
- Saldo berubah dari tidak negatif menjadi negatif.
- Admin memblokir/membuka blokir transaksi atau membekukan/membuka pembekuan akun.
- Pesan pemberian kredit dari admin.

### Pengendalian pesan berulang

- Token invalid menghasilkan satu notifikasi per kejadian, bukan per tick polling.
- Pembaruan token belum dianggap pemulihan; akses provider harus benar-benar berhasil sebelum notifikasi pulih dibuat.
- Kegagalan webhook diringkas per merchant.
- Pembayaran pelanggan yang sukses tidak menghasilkan notifikasi individual; hasil tetap terlihat pada riwayat transaksi.

### Pesan pemberian kredit

- Pesan opsional; jika digunakan, judul dan isi wajib terisi keduanya dan berupa teks biasa.
- Alasan internal admin terpisah dari pesan pengguna.
- Notifikasi dibuat setelah kredit benar-benar berhasil ditambahkan.
- Pemberian massal menggunakan pesan sama untuk seluruh penerima.
- Proses yang dilanjutkan setelah terputus tidak boleh menggandakan kredit maupun notifikasi.
- Tanpa pesan, pemberian hanya muncul pada riwayat kredit dan tidak menghasilkan notifikasi pemberian.

## 13. Retensi — Q47 disepakati

| Data | Retensi |
| --- | --- |
| Transaksi, riwayat kredit, penyesuaian admin, bukti minimum pencocokan | Tanpa penghapusan otomatis |
| Ikatan idempotency key dan ID provider yang sudah digunakan | Mengikuti riwayat transaksi |
| Isi event webhook | Dipertahankan bersama transaksi untuk kirim ulang |
| Log percobaan pengiriman webhook | 30 hari |
| Notifikasi pengguna | 90 hari |
| Respons mentah provider untuk diagnostik | 7 hari; bukti minimum pembayaran terkait tetap disimpan bersama transaksi |

- Ini kebijakan produk awal, bukan klaim kewajiban hukum.

## 14. Deployment dan persistensi — Q49, Q52 dan Q53 disepakati

- Target awal satu server untuk frontend SSR, backend Go, pekerja background, dan PostgreSQL.
- Backend serta pekerja dapat dijalankan sebagai proses terpisah dari codebase Go yang sama.
- Status pekerjaan disimpan secara persisten agar restart tidak menggandakan pemotongan atau menghilangkan pekerjaan.
- Frontend dan API diakses melalui satu domain dengan pembagian path.
- Kapasitas ditingkatkan berdasarkan pengujian dan penggunaan nyata.
- Tambahan pengguna: seluruh penyimpanan persisten data aplikasi menggunakan PostgreSQL; belum ada rencana menambah Redis atau database in-memory lain.
- Reverse proxy menggunakan Caddy dan pengoperasian service menggunakan Docker Compose.

### Reverse proxy dan kepemilikan API — Q52

- Caddy menangani satu origin publik: `/api` dan `/api/*` diteruskan ke Go; semua path lain diteruskan ke frontend SSR.
- Prefix `/api` dipertahankan sampai backend; routing Go menggunakan prefix yang sama.
- API merupakan sumber otorisasi dan data aplikasi; frontend tidak mengakses PostgreSQL secara langsung.
- Browser menggunakan URL API relatif terhadap origin publik. SSR dapat mengakses Go melalui alamat internal, dengan meneruskan konteks sesi yang diperlukan.
- Sesi, antrean pekerjaan, jadwal polling, idempotensi, dan pengiriman webhook persisten berada di PostgreSQL.
- Sertifikat dan state TLS Caddy menggunakan penyimpanan operasional tersendiri; ini bukan database data aplikasi.
- Rujukan: [Caddy handle](https://caddyserver.com/docs/caddyfile/directives/handle), [reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy), dan [Automatic HTTPS](https://caddyserver.com/docs/automatic-https).

### Pembagian path

| Path | Penanggung jawab |
| --- | --- |
| `/` | TanStack Start: landing page |
| `/dashboard/*` | TanStack Start: dashboard pengguna |
| `/admin/*` | TanStack Start: dashboard admin |
| `/pay/*` | TanStack Start: halaman pembayaran |
| `/api/auth/*` | Go: autentikasi |
| `/api/dashboard/*` | Go: kebutuhan dashboard pengguna |
| `/api/admin/*` | Go: kebutuhan dashboard admin |
| `/api/v1/*` | Go: API integrasi pengguna |
| `/api` dan path `/api/*` lainnya | Go: routing API, termasuk respons untuk endpoint tidak dikenal |
| Aset dan path frontend lainnya | TanStack Start |

- Browser menggunakan URL API relatif pada origin yang sama; komunikasi frontend/API ini tidak membutuhkan CORS lintas domain.
- Saat SSR, frontend dapat mengakses Go melalui jaringan internal dengan meneruskan konteks sesi yang diperlukan.
- Cookie sesi pengguna dan admin berbeda. Otorisasi tetap diperiksa oleh backend pada endpoint terkait.

### Pengoperasian service — Q53

- Lima service Docker Compose: `caddy`, `web`, `api`, `worker`, dan `postgres`.
- API dan worker menggunakan image Go yang sama dengan perintah proses berbeda.
- Caddy menjadi pintu masuk publik; service lain berkomunikasi melalui jaringan internal menggunakan nama service.
- Seluruh state persisten aplikasi, termasuk sesi dan antrean pekerjaan, berada di PostgreSQL.
- Penyimpanan operasional sertifikat TLS Caddy menggunakan volume persisten.
- Contoh domain berikut adalah placeholder, bukan domain produksi yang telah ditetapkan.

```caddyfile
notipay.example.com {
    encode zstd gzip

    @api path /api /api/*
    handle @api {
        reverse_proxy api:8080
    }

    handle {
        reverse_proxy web:3000
    }
}
```

- Rujukan jaringan service: [Docker Compose networking](https://docs.docker.com/compose/how-tos/networking).

## 15. Dashboard pengguna — Q50 disepakati

1. Ringkasan: saldo kredit, transaksi aktif, transaksi sukses, nominal pokok berhasil, dan masalah koneksi.
2. Transaksi: daftar, filter, detail, pembuatan, salin payment link/payload, riwayat webhook, dan kirim ulang.
3. Merchant: konfigurasi dan pengarsipan.
4. Koneksi provider: token dan kondisi koneksi yang digunakan beberapa merchant.
5. Kredit: pembelian, riwayat pembelian/pemberian, biaya layanan, dan penyesuaian.
6. API key: buat, beri nama, dan cabut.
7. Notifikasi.
8. Akun: email/metode login dan pengelolaan password bagi akun email/password.

- Filter transaksi minimal: merchant, status, rentang waktu, ID transaksi, dan `reference_id`.
- Angka nominal pokok pada ringkasan dipisahkan dari total pembayaran termasuk kode unik.

## 16. Dashboard admin — Q51 disepakati

1. Ringkasan: pengguna, transaksi, pembelian kredit, biaya layanan, dan masalah operasional.
2. Pengguna: detail akun, saldo/riwayat, blokir transaksi, dan pembekuan akses.
3. Transaksi: pencarian transaksi pengguna dan pembelian kredit beserta hasil pencocokan.
4. Kredit: pemberian tunggal/massal, pesan opsional, progres pekerjaan, dan penyesuaian tercatat.
5. Merchant Atlas: konfigurasi merchant pembelian kredit dan kontak bantuan.
6. Operasional: kondisi koneksi, pekerjaan pengecekan, dan kegagalan webhook.
7. Pengaturan: tarif biaya layanan dan expiry global.
8. Audit aktivitas: waktu, alasan, sasaran, dan hasil tindakan admin.

- Informasi diagnostik tersedia tanpa menampilkan token provider atau secret secara utuh.

## 17. Kelanjutan pembahasan

- Konfirmasikan pemahaman akhir atas keputusan produk dan deployment sebelum menutup sesi grilling.
- Turunkan keputusan yang sudah disepakati menjadi kontrak teknis: skema API, format signature dan jadwal retry webhook, batas waktu pencocokan, model data, transaksi database, serta kriteria penerimaan.
- Verifikasi fakta akun/koneksi provider, format nominal, ID transaksi, timestamp, dan pagination sebagai pekerjaan integrasi. Jangan mengubah hal yang belum terbukti menjadi asumsi kontrak provider.
- Pertimbangkan ADR untuk trade-off pencocokan pembayaran tidak resmi/finalitas expiry serta biaya layanan tanpa penahanan kredit; keputusan deployment sederhana tidak otomatis memerlukan ADR.
