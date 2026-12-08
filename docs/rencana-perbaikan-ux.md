# Rencana perbaikan UX Atlas Notipay

Status: **arah perbaikan disetujui; implementasi belum dimulai**.

Untuk pelaksanaan berikutnya, mulai dari
[tracker implementasi](../.scratch/ux-dashboard/implementation.md) dan
[spec implementasi](../.scratch/ux-dashboard/spec.md). Dokumen ini menyimpan
alasan/perbandingan; checklist pengerjaan berada di tiket yang ditautkan tracker.

## 1. Tujuan dan lingkup

Mengikuti cara Atlas Dashboard membantu pengguna menyelesaikan pekerjaan:
informasi mudah dipindai, pilihan mudah ditemukan, dan langkah berikutnya jelas.
**Bukan mengganti identitas visual Notipay**. Warna, font, tema, dan komponen yang
sudah ada tetap menjadi dasar.

Prioritas utama: dashboard Pengguna, Transaksi, Merchant, Kredit, dan penyiapan
akun. Koneksi provider, API key, Webhook, dan Notifikasi menjadi alur pendukung.
Dashboard Admin diperbaiki setelah pola Pengguna stabil. Checkout publik hanya
disentuh untuk konsistensi informasi dan petunjuk pembayaran; tetap terpisah dari
dashboard. Landing bukan sasaran redesign.

### Dasar pengamatan

- Kode Notipay pada commit `f08ab47`; kode Atlas Dashboard pada `3fadddb`.
- Audit kode komponen/route dan kontrak yang relevan, bukan uji kegunaan langsung
  dengan pengguna atau verifikasi koneksi provider live.
- Bukti visual Notipay yang sudah tersedia di `docs/evidence/31/after/` dan
  `docs/evidence/32/after/` membantu memahami komposisi, tetapi merupakan rekaman
  pengujian terdahulu, bukan screenshot runtime yang diambil dalam audit ini.
- Acuan istilah: [GLOSSARY.md](../GLOSSARY.md). Acuan batas keselamatan:
  [Dashboard Pengguna](user-dashboard.md), [navigasi](navigation.md), dan
  [dashboard Admin](admin-workspace-review.md).

Rencana ini tidak mengubah kode aplikasi, backend, kontrak, atau aturan keuangan.
Temuan tentang keterbacaan dan beban interaksi adalah penilaian audit; dampaknya
terhadap waktu pengerjaan perlu dibuktikan pada tahap validasi.

## 2. Perbandingan dengan Atlas Dashboard

Riset sumber Atlas dan batas validasinya tersedia di
[Referensi UX Atlas Dashboard](../research-docs/atlas-dashboard-ux-reference.md).
Path Atlas pada tabel berikut relatif terhadap `../atlas/atlas-dashboard/` dari
root Notipay; path Notipay relatif terhadap root Notipay.

| Pola | Atlas Dashboard yang benar-benar ada | Notipay sekarang | Keputusan adaptasi |
| --- | --- | --- | --- |
| Tanggal | Helper dengan nama bulan Indonesia dan WIB; digunakan pada Transaksi. `src/lib/time-converter.ts:58–86`, `src/routes/_dashboard/transaction/index.tsx:340–345`. | Locale/WIB sudah benar, tetapi tanggal masih numerik dan formatter tersebar. | Ambil pola tanggal manusia dan pemusatan format; jangan menyalin fallback tanggal kosong. |
| Orientasi halaman | Transaksi memiliki judul, uraian tugas, dan aksi Transaksi Baru. `src/routes/_dashboard/transaction/index.tsx:224–241`. | Judul dan aksi ada; istilah aksi masih berganti antara pembayaran dan payment link. | Konsistenkan tujuan dan nama aksi, tanpa menambah uraian panjang pada setiap halaman. |
| Tabel/list | Transaksi memakai header ID, Tanggal, Item, Customer, Platform, Total, Aksi. Akun bisa grid/table. `src/routes/_dashboard/transaction/index.tsx:303–329`, `src/routes/_dashboard/account/index.tsx:183–202,241–277`. | Transaksi berupa baris ringkasan tanpa header; Merchant berupa kartu besar. | Ambil kolom dan aksi kontekstual; gunakan informasi domain Notipay. Toggle grid/table bukan kewajiban di setiap daftar. |
| Filter | Toolbar pencarian, Filter Tanggal, dan Urutkan dekat tabel; state daftar masuk URL. `src/routes/_dashboard/transaction/index.tsx:71–95,156–220,244–293`. | Filter URL sudah ada, tetapi Kode Merchant diketik dan periode cukup teknis. | Ambil kedekatan filter ke data dan pilihan periode. Jangan meniru pencarian bebas/sorting yang kontrak Notipay belum dukung. |
| Detail | Dialog detail membuka item tanpa meninggalkan daftar. `src/routes/_dashboard/transaction/index.tsx:480–569`. | Detail halaman tersendiri dengan URL dan tujuan kembali yang membawa filter. | Pertahankan deep link Notipay. Panel inspeksi ringan boleh dipakai untuk tugas singkat; bukan alasan mengganti semua detail menjadi dialog. |
| Ringkasan | Periode, Waktu Jakarta, dan waktu pembaruan membuat angka punya konteks. `src/routes/_dashboard/index.tsx:108–156`. | Metrik seluruh waktu dan tautan hasil terfilter sudah ada. | Pertahankan label cakupan dan jalur penelusuran. Waktu pembaruan hanya tampil jika sumbernya jelas; periode baru membutuhkan agregasi backend. |
| Penyiapan | Koneksi Email memandu provider → konfigurasi → menunggu → hasil yang dibaca dari status. `src/routes/_dashboard/email/connect.$id.tsx:321–371,459–536`. | Onboarding Merchant langsung memperlihatkan banyak pengaturan sekaligus. | Ambil panduan bertahap dan hasil yang jelas, bukan mekanisme OAuth email. Notipay tetap membedakan tersimpan, belum diuji, dan berhasil digunakan. |
| Mobile | Transaksi Atlas tetap tabel horizontal; grid responsif tersedia pada Akun. `src/routes/_dashboard/transaction/index.tsx:303–462`, `src/routes/_dashboard/account/index.tsx:241–277`. | Daftar Notipay sudah dapat membungkus pada layar sempit. | Perbaiki struktur ringkasan mobile Notipay; jangan mundur ke tabel lebar sebagai satu-satunya cara. |
| Error dan kembali | Beberapa query Atlas tidak punya cabang error lokal; create kembali ke daftar tanpa search asal. `src/routes/_dashboard/transaction/index.tsx:114–119,236–240,463–466`, `src/routes/_dashboard/transaction/create.tsx:29–34,55–59`. | Banyak alur Notipay membedakan gagal baca/hasil kosong dan mempertahankan konteks detail. | Pertahankan kelebihan Notipay. Jangan menyalin perilaku yang menyamarkan kegagalan sebagai data kosong. |

### Fondasi Notipay yang dipertahankan

Jangan mengulang perombakan yang sudah selesai hanya supaya terlihat berbeda:

- Sidebar sudah mengelompokkan Aktivitas, Integrasi, dan Akun. Pengguna dan Admin
  memiliki ruang terpisah. Menu mobile mengelola fokus saat panel ditutup dan
  setelah navigasi. Sumber: `web/src/lib/navigation.ts:3–13` dan
  `web/src/components/application-shell.tsx:22–110`.
- Filter dan halaman Transaksi sudah berada di URL; detail membawa tujuan kembali.
  Pertahankan ini sebagai standar, bukan fitur baru yang perlu dibangun ulang.
  Sumber: `web/src/components/payment-history.tsx:24–66,88–94`,
  `web/src/routes/transaksi.$id.tsx:7–20`, `web/src/lib/payment-search.ts:17–20`.
- Detail pembayaran sudah mengutamakan hasil, total, dan tautan pembayaran;
  rincian teknis dibuka saat dibutuhkan. Sumber:
  `web/src/components/payment.tsx:223–263`.
- Empty state, kegagalan baca, hasil belum pasti, dan status final sudah dibedakan
  di banyak alur. Retry pembayaran/pembelian mempertahankan operasi yang sama.
  Jangan menukar pengaman ini dengan pesan sukses yang lebih pendek tetapi salah.
  Sumber: `web/src/components/payment.tsx:33–62`,
  `web/src/components/credit-purchase.tsx:22–51`,
  `web/src/components/operational-list.tsx:25–38,55–60`.
- API key sekali tampil, konfirmasi pencabutan/arsip, serta draf di panel rincian
  yang ditutup sudah ditangani. Sumber: `web/src/components/api-key.tsx:52–94`,
  `web/src/components/merchant-management.tsx:64–70`,
  `web/src/components/detail-section.tsx:6–12`.

## 3. Masalah Notipay yang perlu diselesaikan

| Area | Keadaan sekarang dan bukti | Arah perbaikan |
| --- | --- | --- |
| Tanggal | Pemanggilan `toLocaleString` hanya menentukan locale dan zona waktu, sehingga bulan masih numerik. Pola tersebar di daftar, detail, Kredit, API key, dan Admin. Contoh: `payment-list.tsx:10`, `payment.tsx:236`, `credit-history.tsx:13`, `api-key.tsx:14`, `lib/admin-operations.ts:24`. | Satu aturan tanggal yang terbaca manusia, konsisten di seluruh aplikasi. |
| Daftar Transaksi | Baris mencampur nama/referensi, Merchant+waktu, nominal, status, dan tautan; tidak ada header kolom untuk membandingkan atribut yang sama. `payment-list.tsx:6–13`. | Tabel berkolom pada desktop, ringkasan item yang terstruktur pada mobile. |
| Filter Transaksi | Pengguna mengetik Kode Merchant; rentang tanggal berada di filter lanjutan dengan istilah inklusif/eksklusif. Filter aktif menampilkan nilai waktu mentah. `payment-history.tsx:70–88`. | Pilih Merchant berdasarkan nama, filter periode yang mudah dimengerti, label filter aktif yang terbaca. |
| Penyiapan awal | Identitas usaha, QRIS, token, outlet, rentang Kode unik, kontak, dan webhook tampil dalam satu formulir. `routes/onboarding.tsx:44–79`. | Kelompokkan menurut tugas, pisahkan pilihan lanjutan, berikan panduan dan langkah berikutnya. |
| Merchant | Setiap Merchant adalah kartu besar dengan panel Webhook dan rincian; semua Merchant dirender tanpa pencarian/status filter di komponen. `merchant-management.tsx:38–77`. | Daftar yang mudah dipindai dan detail/edit kontekstual, bukan banyak kartu pengaturan terbuka. |
| Koneksi | Kartu bertingkat; identitas koneksi terutama berdasarkan daftar kode Merchant, tindakan ganti token berada dalam panel rincian. `merchant-management.tsx:184–206`, `provider-connection.tsx:11–36`. | Identitas Merchant pemakai yang jelas, kondisi+dampak+tindakan berdekatan; diagnostik tetap sekunder. |
| Kredit | Saldo, form beli, seluruh riwayat pembelian, lalu riwayat Kredit disusun vertikal. Pembelian memakai “muat berikutnya”, Transaksi memakai halaman. `routes/kredit.tsx:22–25`, `credit-purchase.tsx:75–98`. | Satu pusat Kredit dengan pemisahan tugas beli, riwayat pembelian, dan mutasi Kredit. |
| Istilah dan pesan | “Buat pembayaran”, “Payment link baru”, dan “Buat payment link” digunakan dalam satu alur; pesan kegagalan kadang menyebut key. `payment.tsx:57,66,86`, `routes/transaksi.baru.tsx:15`. | Satu nama aksi, bahasa manfaat untuk Pengguna, istilah teknis tetap di tempat yang tepat. |
| Webhook | Menu bernama “Webhook” menuju halaman berjudul “Webhook gagal”, dengan penjelasan run/deadline/replay dan konfigurasi di Merchant. `lib/navigation.ts:5`, `routes/webhook-gagal.tsx:13`. | Jelaskan bahwa permukaan ini adalah kegagalan pengiriman; tautkan konfigurasi dan pemulihan secara kontekstual. |
| Admin | Banyak hasil berupa kartu tinggi. Audit menampilkan kode `action`, `actor`, `target`, dan `result` secara langsung; filter meminta kode tindakan tepat. `admin-operations.tsx:42–60,129–139`. | Tabel ringkas, label manusia, detail teknis sesuai kebutuhan, investigasi tanpa kehilangan konteks. |

Path komponen pada tabel relatif terhadap `web/src/components/`, kecuali disebut
`routes/` atau `lib/`.

## 4. Aturan pengalaman yang dituju

### 4.1 Tanggal, waktu, nominal, dan status

- Tanggal: **4 Desember 2026**; tanggal+waktu: **4 Desember 2026, 14.30 WIB**.
  Zona waktu tetap Asia/Jakarta, bukan mengikuti zona perangkat.
- Tanggal dan jam dapat dipisah dua baris dalam tabel/kartu agar mudah dipindai.
  Detik hanya ditampilkan untuk pemeriksaan teknis atau kejadian yang memang
  memerlukan presisi tersebut. Timestamp asli tidak diubah.
- Waktu relatif seperti “5 menit lalu” boleh menjadi tambahan, bukan pengganti
  tanggal pasti untuk catatan pembayaran. Countdown checkout tetap dipertahankan.
- Input tanggal native tidak selalu mengikuti format tampilan karena perilaku
  browser. Tampilkan ringkasan pilihan dalam bahasa Indonesia; jika memakai
  pemilih kalender, wajib tetap bisa dioperasikan dengan keyboard.
- Pilihan tanggal “4–6 Desember 2026” mencakup seluruh tiga hari WIB: backend
  menerima awal 4 Desember pukul 00.00 sampai **sebelum** 7 Desember pukul 00.00.
  Istilah inklusif/eksklusif tidak perlu menjadi beban pengguna.
- Filter waktu tetap berarti **waktu transaksi dibuat**, bukan waktu pembayaran
  diterima. Preset “Hari ini”, “7 hari terakhir”, dan “Bulan ini” menjelaskan
  rentang kalender WIB yang dipakai; 7 hari mencakup hari ini dan enam hari sebelumnya.
- Rupiah dibedakan dari Kredit. Nominal pokok, Kode unik, Total pembayaran, dan
  Biaya layanan tidak digabung menjadi satu angka yang ambigu.
- Status selalu memiliki teks; jangan hanya membedakan warna. Pilihan redaksi
  boleh diperjelas, tetapi `expired` tidak boleh diartikan uang pasti tidak masuk,
  `untested` tidak boleh menjadi “Terhubung”, dan webhook gagal bukan pembayaran gagal.
- Label teknis API tidak diubah. Contoh redaksi pengguna untuk hasil tidak pasti:
  “Hasil belum dapat dipastikan. Coba periksa lagi untuk membuka pembayaran yang
  sama.” Tidak perlu meminta Pengguna mengelola idempotency key.

### 4.2 Pola daftar dan tabel

**Desktop:** satu baris per objek, header jelas, nominal rata kanan, status pada
posisi tetap, identitas utama bisa membuka detail. Aksi sekunder di menu baris;
aksi yang sering dibutuhkan tetap terlihat. Hindari seluruh baris menjadi tombol
yang bertabrakan dengan tautan/aksi di dalamnya.

**Mobile:** susunan item, bukan memaksa tabel lebar bergeser ke samping. Urutan
utama: identitas → nominal/status → Merchant/tanggal → detail/aksi. Informasi inti
tidak boleh hilang hanya karena kolom desktop disembunyikan.

Contoh Transaksi:

| Pembayaran / referensi | Merchant | Dibuat | Total pembayaran | Status | Aksi |
| --- | --- | --- | --- | --- | --- |
| Pesanan #1042 | Toko Utama | 4 Desember 2026 · 14.30 WIB | Rp50.007 | Menunggu pembayaran | Lihat detail |

Jika referensi/deskripsi kosong, tampilkan identitas singkat yang membantu
membedakan item; ID lengkap tersedia di detail/salin, tidak memenuhi daftar.

- Toolbar: filter sering dipakai dekat daftar; filter teknis dalam “Filter lanjutan”.
- Pilihan Merchant menampilkan nama dan kode; Merchant arsip tetap bisa dipilih
  untuk penelusuran historis. Nilai yang dikirim tetap `merchant_code`.
- Filter aktif menampilkan nama Merchant dan tanggal manusia, dengan hapus per
  filter serta reset semua. Perubahan filter mengulang cursor dari awal.
- Tetap tampilkan jumlah **item yang sedang dimuat** dan sebelumnya/berikutnya.
  Jangan mengarang total data, total halaman, atau tombol lompat halaman terakhir.
- Pagination Transaksi tetap cursor. Urutan “terbaru dahulu” dijelaskan; jangan
  menawarkan sorting global yang sebenarnya hanya mengurutkan satu halaman.
- Status/filter/posisi kembali dipertahankan saat membuka detail, menekan Back,
  atau reload. Perluasan ke halaman lain dilakukan terukur, bukan menambah state
  browser tanpa sumber kebenaran yang jelas.

### 4.3 Navigasi dan struktur halaman

- Pertahankan kelompok menu Pengguna yang ada. Utamakan konsistensi nama menu,
  judul halaman, dan aksi; jangan memindahkan seluruh menu sekaligus.
- Pertimbangkan label “Kegagalan webhook” untuk menu yang memang hanya menampilkan
  kegagalan, bukan membuatnya seolah pusat semua aktivitas Webhook.
- Setiap halaman: judul+tujuan singkat, satu aksi utama bila relevan, toolbar,
  isi utama, lalu informasi lanjutan. Petunjuk tidak perlu mengulang seluruh kontrak.
- Hasil tindakan muncul dekat objek/form terkait. Toast singkat boleh melengkapi,
  tetapi tidak menjadi satu-satunya tempat menyimpan hasil penting.
- Skeleton/loading, belum ada data, tidak cocok filter, gagal baca, dan hasil
  operasi belum pasti harus tetap berbeda dan memberi langkah pemulihan yang tepat.

## 5. Rencana per halaman dan alur

### A. Ringkasan: “Apa yang perlu saya lakukan sekarang?”

1. Pertahankan Buat pembayaran dan tautan metrik menuju hasil terfilter.
2. Saat ada masalah yang menghambat kerja, letakkan kondisi dan tindakan pemulihan
   sebelum pengguna harus membaca seluruh angka. Contoh: koneksi perlu diperbarui
   → Perbaiki koneksi. Tidak perlu banner jika tidak ada kondisi yang relevan.
3. Saldo Kredit tetap mudah ditemukan tanpa mengambil ruang berlebihan sebelum
   aktivitas utama; tetap jelaskan bahwa ini saldo layanan, bukan dana pembayaran.
4. Gunakan pola daftar baru untuk lima pembayaran terbaru; jangan salin seluruh
   riwayat ke dashboard.
5. Metrik tetap berlabel “Seluruh waktu”. Filter periode ringkasan ditunda sampai
   tersedia agregasi backend yang benar, bukan dihitung dari lima transaksi terakhir.

### B. Transaksi: “Temukan pembayaran dan pahami hasilnya”

1. Toolbar Merchant, Status, dan Periode dibuat mudah ditemukan. Jenis transaksi
   tetap tersedia agar Pembayaran pelanggan dan Pembelian Kredit tidak tercampur
   tanpa penjelasan. Default awal tidak diam-diam mengubah cakupan lama.
2. Pencarian tepat tetap dilabeli ID transaksi / Reference ID. Jangan memasang
   placeholder “Cari apa saja” karena API tidak mendukung pencarian bebas.
3. Tabel desktop/kartu mobile mengikuti struktur di bagian 4.2.
4. Detail mempertahankan status, total, waktu, dan salin/buka tautan sebagai fokus.
   Tambahkan petunjuk singkat sesuai kondisi, bukan semua penjelasan setiap saat.
5. Batas pembayaran dan akhir pengecekan tetap berbeda. Setelah final, tautan
   historis bukan ajakan membayar lagi.
6. Buat pembayaran tetap singkat: Merchant, Nominal pokok, deskripsi opsional.
   Sesudah berhasil: “Pembayaran dibuat” → salin tautan → bagikan kepada Pembayar
   → pantau status. Tidak menambah langkah konfirmasi untuk aksi rutin tanpa alasan.
7. Preview nominal yang terbaca boleh ditambahkan. Total/Kode unik final hanya
   ditampilkan dari hasil server; jangan mengarang Kode unik sebelum alokasi.

### C. Merchant dan penyiapan: “Siapkan penerimaan tanpa memahami semua teknis”

1. Penyiapan dikelompokkan: **Identitas dan kontak → QRIS dan Koneksi provider →
   pengaturan lanjutan → simpan dan langkah berikutnya**. Mulai dari section yang
   jelas; wizard multi-langkah hanya jika validasi menunjukkan form masih berat.
2. Rentang Kode unik, outlet, dan webhook ditempatkan pada kelompok yang tepat.
   Default tetap 0–999 sesuai perilaku sekarang; nilai wajib tetap dikirim/validasi
   walau kelompok lanjutan tidak dibuka.
3. Unggah gambar menjadi jalur QRIS utama yang mudah dipahami; tempel teks menjadi
   alternatif. Hasil dekode tetap dapat diperiksa. Dekode bukan validasi kepemilikan.
4. Berikan “Apa itu token dan bagaimana menyiapkannya?” di dekat input. Panduan
   provider harus diperiksa akurasinya sebelum diterbitkan, tidak boleh meminta
   pengguna membagikan token atau mengklaim metode tidak resmi sebagai resmi.
5. Merchant list: Nama, Kode, Kondisi, Koneksi, Aksi. Filter aktif/arsip dan
   pencarian nama/kode pada data konfigurasi yang sudah dimuat, dengan cakupan jelas.
6. Ubah Merchant dibuka pada permukaan kontekstual dengan section Identitas, QRIS,
   Koneksi, dan Webhook; jangan mengulang seluruh formulir di setiap item daftar.
   Pilih halaman detail/panel berdasarkan kebutuhan ruang, bukan menyalin modal
   Atlas tanpa menilai panjang isian. Draf dan fokus kembali harus aman.
7. Setelah simpan: “Konfigurasi tersimpan” dan langkah membuat pembayaran pertama
   secara terkontrol. Jangan menyebut “QRIS terverifikasi” atau “Koneksi berhasil”
   hanya karena penyimpanan sukses.
8. Pergantian token akun sama tetap menggunakan koneksi persisten yang sama dan
   konfirmasi **AKUN SAMA**. Akun provider berbeda bukan rotasi token.

### D. Kredit: “Pahami saldo, beli, dan telusuri perubahannya”

1. Judul halaman konsisten menjadi “Kredit”, bukan hanya “Pembelian Kredit”.
2. Saldo+penjelasan singkat tetap di atas. Pisahkan “Beli Kredit”, “Riwayat
   pembelian”, dan “Mutasi Kredit” dengan tab/section yang memiliki tautan langsung.
   Tab mutasi tetap menjelaskan bahwa isinya riwayat perubahan Kredit.
3. Pilihan nominal cepat dapat melengkapi input manual dalam batas yang sudah ada;
   tampilkan jumlah Kredit yang didapat dan bahwa total bayar ditambah Kode unik.
4. Riwayat pembelian menunjukkan jumlah Kredit, total bayar, tanggal, status, dan
   detail. Mutasi menunjukkan jenis, perubahan +/−, saldo sesudah, dan sumber.
   Keduanya tidak digabung menjadi riwayat yang menganggap Pemberian kredit sebagai
   Pembelian kredit.
5. Penyesuaian Kredit tetap terpisah dan tertaut ke pembelian asal; transaksi asal
   tetap final. Peringatan jangan membayar ulang tanpa kepastian harus mudah ditemukan.
6. Pertahankan tautan lama `/kredit#riwayat`, tujuan kembali, dan operasi pembelian
   belum pasti saat berpindah tab/menutup panel. Batas 100 posting terbaru dinyatakan
   jelas; UI tidak menjanjikan seluruh riwayat jika backend belum menyediakannya.

### E. Integrasi, Notifikasi, dan Admin

- Koneksi provider: ringkasan kondisi, Merchant pemakai, pengecekan terakhir,
  dampak, dan tindakan. Token/diagnostik tidak memenuhi ringkasan daftar.
- API key: tabel/list ringkas; form buat key dibuka saat dibutuhkan. Secret sekali
  tampil tetap menjadi keadaan khusus yang tidak bisa tertutup tanpa perhatian.
- Kegagalan webhook: mulai dari Merchant, pembayaran terkait, waktu, dan status
  pengiriman. Rincian run/upaya/HTTP dibuka saat investigasi. Jelaskan perbedaan
  perbaikan konfigurasi dan replay; replay tidak menghapus kegagalan historis.
- Notifikasi: daftar pesan ringkas dengan keadaan belum dibaca, waktu manusia,
  serta tautan kontekstual. Isi panjang dapat dibuka tanpa menghilangkan akses
  keyboard. Tandai dibaca tetap berbeda dari berhasil menyelesaikan masalah.
- Admin: gunakan pola tabel untuk Transaksi, Pengguna, Audit, dan hasil operasional.
  Tampilkan label tindakan/hasil berbahasa Indonesia; kode asli tetap tersedia.
  Pengguna dipilih berdasarkan email/identitas terbaca, bukan hanya ID internal.
- Alur Admin tetap: cari → periksa sumber → pilih tindakan → alasan/konfirmasi
  sesuai dampak → hasil tersimpan → kembali ke konteks pencarian. Blokir transaksi
  dan pembekuan akses akun tidak disatukan. Operasi massal tetap menunjukkan
  lingkup penerima dan progres; retry tidak membuat pemberian ganda.

## 6. Batas teknis dan keputusan yang tidak boleh terselip

**Dapat dimulai dengan kontrak sekarang:** format informasi, label, komposisi
halaman, tabel/kartu, pemilih Merchant dari daftar yang tersedia, preset waktu
Transaksi, dan pengelompokan form. Standarkan perilaku komponen pola, bukan hanya
menambah satu komponen generik dengan banyak opsi untuk seluruh halaman.

**Memerlukan lingkup tersendiri jika diinginkan:** pencarian bebas/substring
Transaksi, total hasil global, sorting global baru, agregasi ringkasan per periode,
riwayat Kredit Pengguna lengkap/berhalaman, dan tes koneksi provider sesuai tombol.
Jangan menjanjikan fitur-fitur tersebut sebagai perubahan UI saja.

Rujukan: `docs/openapi.yaml:784–812,2114–2162`,
`web/src/lib/merchant.ts:43–52,106–126`, `web/src/components/credit-history.tsx:17`.

Tidak perlu migrasi framework, mengganti Base UI dengan Radix, atau memperbarui
seluruh dependensi agar UX membaik. Atlas Dashboard adalah acuan pola interaksi,
bukan paket kode yang disalin utuh.

Rencana mempertahankan [ADR Koneksi provider](adr/0001-shopeepay-http-dengan-bukti-terbatas.md):
identitas koneksi persisten, keterbatasan verifikasi, dan hasil pencarian tidak
lengkap tetap dihormati. Tidak ada usulan membuka ulang ADR atau mengubah finalitas,
ledger, tarif, retensi, autentikasi, maupun isolasi checkout.

## 7. Urutan pengerjaan yang disarankan setelah disetujui

| Tahap | Hasil yang diharapkan | Ketergantungan / pemeriksaan |
| --- | --- | --- |
| 0 — Blueprint | Sepakati aturan tanggal, istilah, kolom Transaksi/Merchant/Kredit, dan sketsa desktop+mobile dari data representatif. | Rencana ini menjadi bahan review; bukan langsung mengubah semua halaman. |
| 1 — Keterbacaan | Tanggal manusia, label/status konsisten, filter aktif terbaca, pesan hasil belum pasti tanpa jargon yang tidak perlu. | Uji WIB lintas zona perangkat, pergantian hari/bulan/tahun, serta presisi waktu teknis. |
| 2 — Pencarian dan daftar | Transaksi sebagai pola pertama: toolbar, pemilih Merchant, periode, tabel desktop/kartu mobile, pagination dan kembali ke hasil. | Kontrak cursor tetap; tidak ada total/sorting/pencarian palsu. |
| 3 — Pekerjaan Pengguna | Ringkasan berorientasi tindakan; Merchant/penyiapan, buat pembayaran, dan Kredit ditata mengikuti pola yang sudah tervalidasi. | Tahap 1–2; draf/intent tidak hilang saat perpindahan permukaan. |
| 4 — Integrasi dan Admin | Daftar/feedback konsisten pada Koneksi, API key, Webhook, Notifikasi, lalu investigasi Admin. | Jangan membiarkan semua halaman menjadi kartu/form teknis yang panjang lagi. |
| 5 — Validasi akhir | Pengujian alur lintas halaman, keyboard, mobile, tema, dan pemeriksaan informasi keuangan/status. | Dijalankan bertahap selama pengerjaan, lalu verifikasi gabungan sebelum rilis. |

Urutan paling bernilai untuk mulai: **tanggal dan istilah → Transaksi → Merchant
dan penyiapan → Kredit → Admin**. Bukan redesign seluruh aplikasi sekaligus.

## 8. Kriteria penerimaan dan cara membuktikannya

### Alur Pengguna

- Dari Ringkasan, pengguna dapat membuat pembayaran, menyalin tautan, dan memahami
  statusnya tanpa membuka rincian teknis.
- Pengguna dapat mencari transaksi satu Merchant dalam periode tertentu tanpa
  harus mengingat Kode Merchant; Merchant arsip tetap bisa ditelusuri.
- Filter → halaman berikutnya → detail → kembali/Back/reload mempertahankan
  konteks. Filter baru tidak memakai cursor pencarian sebelumnya.
- Tanggal 4 Desember 2026 terbaca sama meskipun perangkat berada di zona waktu
  berbeda; filter sehari tidak mengecualikan transaksi malam hari WIB.
- Daftar banyak Merchant bisa dipindai tanpa membuka setiap panel. Pengguna dapat
  mengubah Merchant yang benar, membatalkan, dan kembali ke konteks sebelumnya.
- Pembelian Kredit dan Mutasi Kredit mudah dibedakan; sumber penyesuaian tetap
  bisa dibuka dan transaksi asal tidak tampak berubah menjadi sukses.
- Network error sesudah submit dapat dipulihkan sebagai operasi yang sama;
  berpindah tab/menutup panel tidak menciptakan pembayaran atau posting baru.

### Aksesibilitas dan keadaan khusus

- Periksa viewport 360, 768, dan 1440 piksel; tidak ada overflow halaman atau
  informasi inti yang hanya tersedia lewat hover. Tabel punya header semantik.
- Keyboard dapat mengoperasikan filter, detail, tab, panel, dan konfirmasi; fokus
  kembali ke pemicu/objek yang masuk akal. Status/error bukan dibedakan warna saja.
- Periksa terang/gelap, teks panjang, nama duplikat, data kosong, filter kosong,
  loading, gagal baca, data retensi, kredensial ditolak, dan pembayaran final.
- Secret tidak masuk URL/log/screenshot; perilaku sekali tampil dan konfirmasi
  pencabutan/rotasi/arsip tetap terjaga.

### Bukti implementasi nanti

- Perluas tes yang sudah ada, bukan mengganti seluruhnya: `payment-history.spec.ts`,
  `user-dashboard.spec.ts`, `merchant.spec.ts`, `credit-purchase.spec.ts`,
  `navigation.spec.ts`, dan `admin-operations.spec.ts`; tambah suite relevan sesuai
  halaman yang disentuh. Jalankan typecheck/build dan tes browser terarah.
- Rekam sebelum/sesudah pada **tugas dan data yang sama**, bukan membandingkan
  halaman kosong dengan halaman berisi data.
- Jika pengguna uji tersedia, amati tugas cari pembayaran, buat tautan, ubah
  Merchant, dan telusuri Kredit. Catat keberhasilan, salah pilih, kebingungan,
  kebutuhan bantuan, serta waktu penyelesaian sebelum/sesudah. Jangan mengklaim
  perbaikan persentase sebelum baseline dan pengamatan benar-benar tersedia.
