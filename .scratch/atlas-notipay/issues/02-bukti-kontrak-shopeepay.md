# 02: Buktikan kontrak data ShopeePay

**What to build:** Sediakan bukti integrasi yang dapat dijalankan ulang sehingga pencocokan pembayaran ShopeePay tidak bertumpu pada contoh ilustratif atau tebakan parser. Hasilnya menjadi kontrak adapter dan fixture yang dapat dipakai jalur pembayaran nyata.

**Blocked by:** None (can start immediately).

Status: needs-info

**Acuan:** Spesifikasi Atlas Notipay; User Story 132; Implementation Decisions 4, 6–7, 17 dan Testing Decisions mengenai kontrak provider. Ini pekerjaan verifikasi eksternal, bukan pembuatan dashboard atau API produksi baru.

- [x] Catat provenance respons yang digunakan: bukti mentah dari pengujian berwenang, contoh dokumentasi, dan fixture sintetis harus dapat dibedakan. Kredensial serta data sensitif disanitasi tanpa merusak bentuk nilai yang diuji.
- [x] Sediakan pemeriksaan executable terhadap fixture untuk nominal bruto, separator/desimal, tipe nilai, status sukses/gagal/refund/unknown, unit waktu, presisi, dan makna timestamp.
- [ ] Verifikasi apakah timestamp yang tersedia menandai pembuatan atau keberhasilan pembayaran; jangan menamai `createTime` sebagai waktu sukses tanpa bukti. Sertakan pengamatan waktu bayar dan waktu data muncul bila tersedia.
- [ ] Teliti identitas akun/outlet, cakupan token, rotasi token, identitas transaksi, dan namespace deduplikasi. Keunikan ID global dan kestabilan nama outlet tidak boleh diasumsikan.
- [ ] Dokumentasikan pagination, kondisi selesai, cursor yang masih ada pada halaman pendek, respons tidak lengkap, serta pola autentikasi ditolak dibanding gangguan sementara.
- [x] Parser percobaan tidak menghapus semua titik/koma tanpa aturan terbukti; kasus nominal ambigu tidak dinyatakan sebagai pembayaran valid. ID provider tetap string.
- [x] Hasil mendefinisikan interface data ternormalisasi yang diperlukan pembayaran: sumber/namespace, ID, nominal, status, waktu dengan semantik/presisi, outlet, dan provenance. Tidak membutuhkan struktur aplikasi dari tiket 01.
- [x] Fakta yang terbukti dan yang belum terbukti beserta implikasinya dicatat, termasuk keterkaitan QRIS dengan akun. Tidak perlu menjanjikan bukti yang memang tidak disediakan provider.
- [x] Jika bukti atau akses berwenang belum tersedia, laporkan blocker spesifik dan jenis sampel yang diperlukan. Jangan menandai verifikasi selesai berdasarkan fixture sintetis saja; platform terkontrol tetap dapat berjalan lewat tiket 09.
- [x] Output dapat diverifikasi mandiri tanpa menjalankan source pihak ketiga terobfuscasi atau memasukkan token ke log. Pembayaran nyata dari QRIS hasil Atlas diverifikasi pada tiket 10.

## Comments

### 2026-11-13 — Pemeriksaan offline; verifikasi eksternal masih terblokir

Hasil dan daftar sampel yang diperlukan: [docs/shopeepay-contract.md](../../../docs/shopeepay-contract.md).
Jalankan `make test-provider` untuk replay fixture melalui parser percobaan nyata,
bukan fake yang sudah mengembalikan data ideal. Seam disetujui pengguna:
fixture → data ternormalisasi dan replay pagination/error.

Belum ada capture berwenang atau pengamatan waktu bayar/data muncul. Checked
items di atas menyatakan artefak pemeriksaan tersedia, **bukan** format bruto,
timestamp, identitas akun, enum status, terminal pagination, atau error auth
Shopee telah terbukti. Aturan separator adalah hipotesis eksplisit offline;
semua record tetap mempunyai blocker verifikasi dan tidak dipakai API/worker.
Kode `200020` dari dokumentasi gateway tidak diklasifikasikan sebagai penolakan
token terverifikasi. Status needs-info menunggu bundle tersanitasi yang dirinci
di dokumen; tiket ini tidak selesai, tiket 10 tetap terblokir, dan tiket 09 dapat
berjalan dengan provider uji terkontrol.

### 2026-11-13 — Review dan validasi

- Review terhadap baseline `ac37db7`: Standards tidak menemukan pelanggaran
  terdokumentasi; 2 temuan heuristik duplikasi (decoding record dan setup
  fixture) dirapikan. Spec tidak menemukan cacat dalam scope offline yang
  disetujui; kekurangan bukti eksternal tetap blocker, bukan kelulusan live.
- `make test-provider` lulus dengan race detector sesudah perapian.
- Suite penuh `make test` lulus: Go vet, TypeScript, seluruh tes Go/race termasuk
  HTTP/PostgreSQL nyata, dan browser 9 tes awal + 9 setelah restart/perubahan
  fixture + 1 ketika database berhenti.
- Tidak ada kredensial diberikan atau request Shopee dijalankan. Status tetap
  needs-info sampai bukti berwenang tersedia.
