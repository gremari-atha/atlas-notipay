# 02: Buktikan kontrak data ShopeePay

**What to build:** Sediakan bukti integrasi yang dapat dijalankan ulang sehingga pencocokan pembayaran ShopeePay tidak bertumpu pada contoh ilustratif atau tebakan parser. Hasilnya menjadi kontrak adapter dan fixture yang dapat dipakai jalur pembayaran nyata.

**Blocked by:** None (can start immediately).

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Story 132; Implementation Decisions 4, 6–7, 17 dan Testing Decisions mengenai kontrak provider. Ini pekerjaan verifikasi eksternal, bukan pembuatan dashboard atau API produksi baru.

- [x] Catat provenance respons yang digunakan: bukti mentah dari pengujian berwenang, contoh dokumentasi, dan fixture sintetis harus dapat dibedakan. Kredensial serta data sensitif disanitasi tanpa merusak bentuk nilai yang diuji.
- [x] Sediakan pemeriksaan executable terhadap fixture untuk nominal bruto, separator/desimal, tipe nilai, status sukses/gagal/refund/unknown, unit waktu, presisi, dan makna timestamp.
- [x] Verifikasi apakah timestamp yang tersedia menandai pembuatan atau keberhasilan pembayaran; jangan menamai `createTime` sebagai waktu sukses tanpa bukti. Sertakan pengamatan waktu bayar dan waktu data muncul bila tersedia.
- [x] Catat observasi dan asumsi operasional identitas akun/outlet, cakupan token, rotasi, ID transaksi, dan namespace deduplikasi. Koneksi persisten mewakili satu akun; ID stabil/unik di dalam koneksi adalah asumsi diterima, bukan bukti keunikan global atau kestabilan nama outlet. Bukti lintas akun/rotasi tidak menjadi gate penyelesaian kontrak offline.
- [x] Dokumentasikan pagination, kondisi selesai, cursor yang masih ada pada halaman pendek, respons tidak lengkap, serta pola autentikasi ditolak dibanding gangguan sementara.
- [x] Parser percobaan tidak menghapus semua titik/koma tanpa aturan terbukti; kasus nominal ambigu tidak dinyatakan sebagai pembayaran valid. ID provider tetap string.
- [x] Hasil mendefinisikan interface data ternormalisasi yang diperlukan pembayaran: sumber/namespace, ID, nominal, status, waktu dengan semantik/presisi, outlet, dan provenance. Tidak membutuhkan struktur aplikasi dari tiket 01.
- [x] Fakta yang terbukti dan yang belum terbukti beserta implikasinya dicatat, termasuk keterkaitan QRIS dengan akun. Tidak perlu menjanjikan bukti yang memang tidak disediakan provider.
- [x] Bedakan capture, konfirmasi pemilik, fixture sintetis, dan risiko yang diterima. Ketiadaan bukti tambahan tidak memblokir pengerjaan platform; jangan menandai verifikasi live selesai dari replay offline. Adapter dan pembayaran nyata tetap tiket 10.
- [x] Output dapat diverifikasi mandiri tanpa menjalankan source pihak ketiga terobfuscasi atau memasukkan token ke log. Pembayaran nyata dari QRIS hasil Atlas diverifikasi pada tiket 10.

## Comments

Catatan di bawah kronologis. Keputusan terbaru pada bagian terakhir menggantikan
gate needs-info/identitas dan larangan cursor berulang dari komentar sebelumnya.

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

### 2026-11-13 — Hasil uji manual akun real pemilik

Pemilik memberikan [laporan asli](../../../research-docs/uji-manual-api-shopeepay.md)
tanpa token nyata, berisi body respons list 30 record, request halaman 1/2,
serta respons invalid token HTTP 200 + integer code 200020. Berkas dipertahankan
tanpa perubahan; tes membaca blok respons langsung dan memeriksa hash. Pola
200020 sekarang dikenali sebagai credential_rejected, menggantikan kesimpulan
awal yang hanya bersumber pada dokumentasi gateway. Error lain tidak ditebak.

Kontrak request disepakati: pageSize 30; QRIS paymentMethodList [80058001];
transactionTypeList [1] pembayaran masuk; serviceList [1,3] tanpa menebak arti;
sorter createTime descend; cursor berurutan; header Origin/Referer/User-Agent/
X-Timestamp-Ms; semua outlet diambil lalu filter storeName tepat di Atlas.
Jalur normal list-only, bukan memanggil detail untuk issuer/dekorasi.

InspectPage memungkinkan inspeksi capture satu halaman tanpa mengarang terminal
pagination. Replay tetap incomplete dan tidak mengembalikan kandidat parsial
karena respons halaman 2/terakhir belum diberikan. merchantId/storeId disimpan
sebagai observasi tepat, bukan langsung namespace permanen. Bruto pembayaran,
status sukses dibanding receipt, makna createTime, waktu data muncul, scope akun
dan kestabilan lintas rotasi masih memerlukan konfirmasi. Status tetap needs-info;
lihat [dokumen kontrak](../../../docs/shopeepay-contract.md) untuk bukti/unknown.

Review tambahan terhadap baseline `396ec19`: Standards menemukan satu tes yang
memeriksa beberapa perilaku independen dan satu duplikasi setup; tes dipisah
per perilaku dan setup capture disatukan. Spec tidak menemukan cacat dalam
scope bukti parsial ini. Setelah perapian, 14 tes manual-capture dan suite penuh
`make test` lulus (Go vet, TypeScript, Go/race + HTTP/PostgreSQL, browser 9+9+1).
Hash sumber pemilik tidak berubah; tidak ada shell contoh atau request provider
yang dijalankan agen.

### 2026-11-13 — Konfirmasi semantik dan halaman setelah terakhir

[Klarifikasi lanjutan](../../../research-docs/uji-manual-api-shopeepay-lanjutan.md)
ditranskripsi dari jawaban pemilik, terpisah dari laporan awal yang tetap utuh.
Amount adalah nominal bruto Pembayar; kode 1 processing, 3 success, 5 failed;
2/4/kode lain unknown. createTime dikonfirmasi sebagai waktu diterima (berhasil
untuk status 3, gagal untuk status 5), bukan waktu dibuat. Semantik ini memiliki
referensi konfirmasi terpisah dari hash body, bukan dianggap terbukti oleh label
fixture. Pengamatan waktu pertama data muncul belum tersedia dan tetap dicatat.

Halaman terakhir yang berisi data tetap memiliki next_position. Terminal yang
diamati ada satu request sesudahnya: tidak ada list/next_position, ada backward
cursor last_position serta agregat string. Hipotesis terminal cursor kosong
diganti, bukan dipertahankan demi tes lama. Respons terpotong/null/missing tanpa
marker tidak dianggap selesai. Contoh lanjutan dengan list diganti kalimat
diberi label dokumentasi dan ditolak sebagai fixture transaksi lengkap.

Token akun ini belum berubah selama beberapa tahun, bukan API key resmi atau
Atlas. Invalid token diuji dengan sengaja memakai token salah, bukan expired.
Tidak ada janji permanen atau bukti rotasi yang dikarang. Status needs-info
dipertahankan khusus untuk pengikatan identitas akun/cakupan sumber/namespace
deduplikasi produksi yang belum terbukti. Tiket 09 tetap memakai provider uji;
QRIS hasil Atlas, pengamatan kemunculan data, dan adapter live adalah tiket 10.

Review pembaruan terhadap baseline `a113190`: Standards 0 temuan, Spec 0 cacat;
blocker bukti eksternal tetap dibedakan dari cacat implementasi. Tes provider
dengan race detector dan `make check` lulus. Saat `make test`, seluruh Go/race
termasuk HTTP/PostgreSQL serta typecheck lulus, tetapi tahap browser pertama
berhenti sebelum menjalankan tes karena API unhealthy: log menunjukkan migrasi
API gagal saat inisialisasi database PostgreSQL baru (`database notipay does
not exist` muncul sebelum CREATE DATABASE dan startup final). Percobaan ulang
`make test-browser` lulus 9+9+1 tes. Ini dicatat sebagai kegagalan startup yang
tidak berulang pada percobaan kedua, bukan klaim akar masalah sudah diperbaiki
atau suite penuh lulus tanpa gangguan. Deployment tidak diubah dalam tiket 02.

### 2026-11-13 — Kontrak offline selesai dengan risiko diterima

Pemilik mengonfirmasi cursor identik merupakan capture Network portal asli ketika
klik Next dan meminta HTTP langsung tetap dipakai tanpa mempermasalahkan ulang
pendekatan itu. [Capture berurutan](../../../research-docs/uji-manual-api-shopeepay-pagination.md)
disimpan sebagai 4 pasang request/response; tes membaca delapan blok dengan hash
dan cursor asli. pageSize sampel 10 tidak mengubah default client 30.

TDD pada seam replay: urutan 10+10+4+terminal awalnya gagal karena cursor berulang,
lalu lulus setelah progres diukur dengan identitas record baru. Cursor berulang
tanpa progres, perubahan status/nominal saja, ID invalid, sequence terpotong,
dan batas 100 halaman tetap incomplete tanpa kandidat parsial. Tuple progres
merchantId/storeId/transactionId bukan key konsumsi pembayaran. ID hanya whitespace
ditolak tanpa kehilangan RawID.

[ADR 0001](../../../docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md) mencatat
asumsi satu akun per koneksi persisten dan ID unik/stabil di dalam koneksi; token
bukan identitas permanen. Risiko koneksi duplikat, scope/rotasi/identitas yang belum
terbukti diterima untuk melanjutkan implementasi, bukan syarat bukti tambahan.
Status 1/5 berdasarkan konfirmasi pemilik tanpa capture nyata; unknown tetap tidak
sukses. Aturan waktu tidak diubah. Adapter HTTP, QRIS hasil Atlas, dan observasi
operasional tetap tiket 10; agen tidak melakukan request Shopee.

Seluruh kriteria artefak kontrak offline terpenuhi. Status ready-for-agent mengikuti
konvensi tracker (tidak ada label done); checkbox dan komentar ini mencatat
penyelesaian tiket 02, bukan kelulusan integrasi produksi. Gate needs-info dicabut.

Validasi akhir terhadap baseline `7327b5f`: dua review independen menghasilkan
Standards 0 pelanggaran/0 smell dan Spec 0 temuan. Tes fokus provider lulus
139 tes/subtes; `make test-provider` lulus dengan race detector. Suite penuh
`make test` lulus tanpa retry pada batch ini: Go vet, TypeScript, seluruh Go/race
termasuk HTTP/PostgreSQL nyata, serta browser 9+9+1 tes. Kegagalan startup pada
batch sebelumnya tidak muncul kali ini; tidak ada perubahan deployment atau
klaim akar masalahnya telah diperbaiki. `git diff --check` dan pemeriksaan 31
tautan Markdown lokal pada berkas yang berubah juga lulus.
