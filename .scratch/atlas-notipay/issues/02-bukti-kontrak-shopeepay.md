# 02: Buktikan kontrak data ShopeePay

**What to build:** Sediakan bukti integrasi yang dapat dijalankan ulang sehingga pencocokan pembayaran ShopeePay tidak bertumpu pada contoh ilustratif atau tebakan parser. Hasilnya menjadi kontrak adapter dan fixture yang dapat dipakai jalur pembayaran nyata.

**Blocked by:** None (can start immediately).

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Story 132; Implementation Decisions 4, 6–7, 17 dan Testing Decisions mengenai kontrak provider. Ini pekerjaan verifikasi eksternal, bukan pembuatan dashboard atau API produksi baru.

- [ ] Catat provenance respons yang digunakan: bukti mentah dari pengujian berwenang, contoh dokumentasi, dan fixture sintetis harus dapat dibedakan. Kredensial serta data sensitif disanitasi tanpa merusak bentuk nilai yang diuji.
- [ ] Sediakan pemeriksaan executable terhadap fixture untuk nominal bruto, separator/desimal, tipe nilai, status sukses/gagal/refund/unknown, unit waktu, presisi, dan makna timestamp.
- [ ] Verifikasi apakah timestamp yang tersedia menandai pembuatan atau keberhasilan pembayaran; jangan menamai `createTime` sebagai waktu sukses tanpa bukti. Sertakan pengamatan waktu bayar dan waktu data muncul bila tersedia.
- [ ] Teliti identitas akun/outlet, cakupan token, rotasi token, identitas transaksi, dan namespace deduplikasi. Keunikan ID global dan kestabilan nama outlet tidak boleh diasumsikan.
- [ ] Dokumentasikan pagination, kondisi selesai, cursor yang masih ada pada halaman pendek, respons tidak lengkap, serta pola autentikasi ditolak dibanding gangguan sementara.
- [ ] Parser percobaan tidak menghapus semua titik/koma tanpa aturan terbukti; kasus nominal ambigu tidak dinyatakan sebagai pembayaran valid. ID provider tetap string.
- [ ] Hasil mendefinisikan interface data ternormalisasi yang diperlukan pembayaran: sumber/namespace, ID, nominal, status, waktu dengan semantik/presisi, outlet, dan provenance. Tidak membutuhkan struktur aplikasi dari tiket 01.
- [ ] Fakta yang terbukti dan yang belum terbukti beserta implikasinya dicatat, termasuk keterkaitan QRIS dengan akun. Tidak perlu menjanjikan bukti yang memang tidak disediakan provider.
- [ ] Jika bukti atau akses berwenang belum tersedia, laporkan blocker spesifik dan jenis sampel yang diperlukan. Jangan menandai verifikasi selesai berdasarkan fixture sintetis saja; platform terkontrol tetap dapat berjalan lewat tiket 09.
- [ ] Output dapat diverifikasi mandiri tanpa menjalankan source pihak ketiga terobfuscasi atau memasukkan token ke log. Pembayaran nyata dari QRIS hasil Atlas diverifikasi pada tiket 10.
