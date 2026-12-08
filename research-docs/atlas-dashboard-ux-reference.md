# Referensi UX Atlas Dashboard untuk Atlas Notipay

Tanggal riset: 4 Desember 2026. Fokus: **alur kerja dan kejelasan informasi, bukan redesign visual**.

## Cakupan dan batas validasi

- Sumber primer: kode lokal `/home/arrosa/projects/atlas/atlas-dashboard/src/`, glossary workspace Atlas, dan ADR domain. Seluruh referensi `src/...:baris` di bawah relatif terhadap direktori dashboard tersebut.
- Pemeriksaan **statis**, tanpa menjalankan browser/aplikasi, menghubungi API, install, build, atau test. Kondisi render, label, pengelolaan state, dan tujuan navigasi dapat ditelusuri; kenyamanan nyata di perangkat, hasil API, ketepatan agregasi finansial, fokus keyboard, dan keberhasilan integrasi belum divalidasi.
- Ini bukan audit Notipay. Bagian penerapan adalah usulan untuk rencana induk, bukan pernyataan bahwa Notipay saat ini kekurangan fitur tersebut.
- Riset mencakup sampel mendalam Home/Overview, Transaksi, Akun, create Transaksi, edit Email, dan koneksi Email beserta komponen bersama. Jangan menggeneralisasi seluruh halaman memiliki perilaku identik.

## Ringkasan

Atlas menyediakan contoh berguna untuk memberi orientasi sebelum bertindak: judul + penjelasan tugas + aksi bernama jelas; ringkasan dengan periode dan waktu pembaruan; pencarian/filter terhubung URL; detail ringan tanpa meninggalkan daftar; formulir dengan field berlabel dan error lokal; serta setup integrasi bertahap dengan hasil akhir yang eksplisit. Namun Atlas **bukan standar sempurna**: konteks kembali dari halaman create/edit tidak diteruskan, daftar bisa menyamarkan kegagalan sebagai data kosong, tabel transaksi hanya digulir horizontal pada layar kecil, dan sinkronisasi filter URL tidak konsisten.

## 1. Navigasi dan orientasi

### Pola yang benar-benar ada

- Sidebar dibagi menurut kelompok domain: Atlas Portal, Produk, Akun, Transaksi, System; Home terpisah. Ini membuat menu bukan satu daftar datar (`src/routes/_dashboard.tsx:53-100`, `139-182`).
- Halaman Transaksi menjelaskan tugasnya sebelum daftar dan menyediakan aksi **Transaksi Baru** (`src/routes/_dashboard/transaction/index.tsx:224-241`). Halaman Akun menjelaskan pengelolaan akun/profil dan memisahkan **Generate User** dari **Buat Akun** (`src/routes/_dashboard/account/index.tsx:144-175`).
- Navigasi mobile memakai sheet, sedangkan desktop memakai sidebar; header menyertakan pemicu sidebar (`src/components/ui/sidebar.tsx:180-208`; `src/routes/_dashboard.tsx:195-202`). Ini bukti struktur responsif, bukan bukti sheet nyaman dipakai atau otomatis menutup setelah memilih menu.

### Yang jangan disalin mentah

- Menu aktif memakai `pathname === item.url`; halaman turunan seperti `/transaction/create` tidak memenuhi kondisi menu `/transaction` (`src/routes/_dashboard.tsx:165-175`). Untuk Notipay, posisi bagian aktif sebaiknya tetap jelas saat create/detail.
- Campuran label Inggris/Indonesia masih terlihat: Home, System, Overview, Generate User (`src/routes/_dashboard.tsx:91,151`; `src/routes/_dashboard/index.tsx:63-68`; `src/routes/_dashboard/account/index.tsx:163`). Ambil struktur pengelompokan, bukan istilah internalnya.

**Transfer ke Notipay:** kelompokkan berdasarkan tugas pengguna (menerima pembayaran, menelusuri transaksi pembayaran, mengelola merchant/koneksi provider, mengelola kredit), bukan menyalin domain produk/akun Atlas. Setiap halaman menjawab “ini untuk apa?” dan memberi aksi utama yang sesuai konteks.

## 2. Dashboard: angka diberi konteks

- Overview memiliki pilihan periode Minggu Ini/Bulan Ini/3 Bulan/1 Tahun; periode masuk query key dan parameter permintaan statistik (`src/routes/_dashboard/index.tsx:32-40`, `61-92`).
- **Penghasilan Hari Ini** menyebut **Waktu Jakarta**, nominal, dan jumlah transaksi; ringkasan periode menyebut periode serta **Update:** (`src/routes/_dashboard/index.tsx:108-156`). Pengeluaran menjelaskan “Biaya operasional & global” (`166-186`).
- Loading menampilkan skeleton, bukan angka nol sementara (`src/routes/_dashboard/index.tsx:96-104`).
- Grafik keuangan, jam sibuk, transaksi per platform, dan produk terlaris ada setelah ringkasan (`src/routes/_dashboard/index.tsx:196-240`). Ini orientasi analitis, bukan onboarding atau panduan langkah awal.

**Kelemahan:** query hanya mengambil `data` dan `isLoading`; render data bergantung `allStatistic?.revenue`. Tidak ada cabang error/retry lokal sehingga kegagalan dapat meninggalkan area ringkasan kosong (`src/routes/_dashboard/index.tsx:37-40`, `96-106`, `243-246`). Pada bagian yang diperiksa, kartu ringkasan juga tidak menyediakan tautan untuk menelusuri transaksi penyusunnya (`108-194`).

**Transfer ke Notipay:** tampilkan batas cakupan angka (merchant/periode/zona waktu) dan waktu pembaruan. Bedakan total pembayaran, nominal pokok, biaya layanan, dan kredit. Jangan memakai “penghasilan bersih” Atlas sebagai sinonim saldo kredit atau dana yang dapat dicairkan. Tambahkan jalur dari ringkasan ke daftar yang sudah terfilter sebagai **peningkatan atas Atlas**, bukan fitur Atlas yang sudah terbukti.

## 3. Daftar, pencarian, filter, detail, dan konteks kembali

### Transaksi

- State pencarian, sort, pagination, dan rentang tanggal menggunakan search URL yang divalidasi; query memakai keseluruhan search (`src/routes/_dashboard/transaction/index.tsx:71-95`, `114-119`).
- Pencarian berlabel placeholder **Cari Customer / ID Transaksi...**, debounce 500 ms; mengubah pencarian/sort/filter mengembalikan halaman ke 1 (`156-185`, `197-220`, `248-256`).
- Filter tanggal punya tahap memilih lalu **Terapkan**, serta **Clear**; indikator titik menunjukkan ada filter tanggal aktif (`259-272`, `573-621`). Belum ada ringkasan rentang aktif di toolbar: rentang terbaca dalam dialog (`591-595`).
- Tabel menampilkan ID, tanggal, preview item, customer, platform, total harga, dan aksi. Detail menyertakan jumlah item (`303-329`, `434-446`).
- **Detail (n)** membuka dialog dari item yang dipilih; menutup dialog tidak menavigasikan daftar sehingga search/filter/page yang sama tetap tersedia (`151-154`, `480-569`). Dialog tidak punya URL detail tersendiri: refresh/deep link tidak merekonstruksi item terpilih (`97-101`).
- Pagination memakai nomor halaman, ellipsis, serta tombol sebelumnya/berikutnya yang dinonaktifkan pada batas (`src/components/custom/pagination.tsx:18-67`, `69-107`).

### Desktop/mobile dan alternatif di Akun

- Transaksi tetap satu tabel dalam `overflow-x-auto`; tidak ditemukan cabang kartu mobile pada render daftar tersebut (`src/routes/_dashboard/transaction/index.tsx:303-462`). Jangan menyebut Atlas memiliki kartu transaksi mobile otomatis.
- Akun menyediakan pilihan grid/table, default grid; grid satu kolom lalu bertambah sesuai lebar layar, sedangkan table dapat digulir horizontal (`src/routes/_dashboard/account/index.tsx:81`, `183-202`, `241-277`). Pilihan mode hanya state lokal pada kode ini, bukan preferensi yang disimpan.
- Akun menawarkan detail/edit/profil melalui dialog dari item yang dipilih (`src/routes/_dashboard/account/index.tsx:67-80`, `241-269`). Ini contoh aksi kontekstual tanpa pindah halaman.

### Batas dan masalah konteks

- Perubahan filter/page memakai `replace: true`: URL mencerminkan state terkini, tetapi riwayat browser bukan histori setiap pilihan filter (`src/routes/_dashboard/transaction/index.tsx:156-220`). Jangan menjanjikan tombol Back menelusuri tiap filter sebelumnya.
- Aksi menuju create hanya `to="/transaction/create"`; selesai dan tombol kembali menuju `/transaction` tanpa membawa search asal (`src/routes/_dashboard/transaction/index.tsx:236-240`; `src/routes/_dashboard/transaction/create.tsx:29-34`, `55-59`). Ini tidak menjamin konteks filter/page kembali seperti semula.
- Filter tanggal draft diinisialisasi dari URL sekali, tidak terlihat sinkronisasi lanjutan seperti pada pencarian teks (`src/routes/_dashboard/transaction/index.tsx:93-112`). Sort memakai `defaultValue`, bukan nilai terkontrol (`275`). Ini risiko ketidaksinkronan saat URL berubah; belum direproduksi runtime.
- Pada Akun, komponen pencarian memulai email/user/billing sebagai string kosong dan memakai `defaultValue`; parent tidak meneruskan nilai pencarian URL ke komponen (`src/routes/_dashboard/account/-components/account-search.tsx:18-32`, `65-85`; `src/routes/_dashboard/account/index.tsx:204-209`). Link dengan filter URL dapat menghasilkan daftar terfilter tetapi field terlihat kosong; mengedit satu filter juga mengirim state lokal filter lainnya yang kosong (`34-55`).

**Transfer ke Notipay:** simpan pencarian, merchant, status, periode, sort, dan halaman di URL serta sinkronkan kontrolnya dua arah. Gunakan detail ringan bila tugasnya sekadar memeriksa, tetapi pertimbangkan URL detail untuk dibagikan. Pertahankan konteks asal saat kembali dari create/detail. Pada mobile, prioritaskan identitas transaksi pembayaran, total pembayaran, status, dan waktu; jangan menganggap scroll tabel sudah menyelesaikan kebutuhan mobile.

## 4. Format rupiah, tanggal, dan status

- Helper rupiah menggunakan `Rp ` + `toLocaleString("id-ID")` (`src/lib/currency.ts:1-3`); digunakan pada total harga transaksi (`src/routes/_dashboard/transaction/index.tsx:434-435`). Ini format presentasi, bukan bukti validasi nominal atau kebijakan pembulatan.
- Helper tanggal menampilkan hari dua digit, nama bulan Indonesia, tahun, dan jam 24 jam **Asia/Jakarta**, dengan suffix **WIB**; nilai kosong/tidak valid menjadi string kosong (`src/lib/time-converter.ts:58-86`). Contoh penggunaan pada tanggal transaksi dan waktu pembaruan statistik (`src/routes/_dashboard/transaction/index.tsx:340-345`; `src/routes/_dashboard/index.tsx:141-145`).
- Status akun bukan warna saja: label Kosong/Tersedia/Penuh, serta gabungan Penuh + Manual (`src/components/account-status.tsx:31-69`). Namun ada label Disable/Freeze dan fallback `???` (`13-28`, `72-76`). Ini bukan contoh bahasa status yang sepenuhnya jelas.

**Transfer ke Notipay:** pakai format rupiah/tanggal terpusat dan zona waktu eksplisit. Status transaksi pembayaran harus bermakna operasional dan punya teks, bukan warna saja. Jangan menyalin status akun Atlas menjadi status pembayaran. Untuk data tidak tersedia, tampilkan penjelasan/placeholder yang jelas, bukan waktu kosong atau `???`.

## 5. Create/edit dan validasi

- Create Transaksi menjelaskan tujuan dan data yang dibutuhkan; tombol submit bernama **Buat Transaksi** (`src/routes/_dashboard/transaction/create.tsx:61-84`).
- Schema mewajibkan customer, platform, varian produk, dan minimal satu item; validasi terpasang saat submit (`src/components/forms/transaction-create.form.tsx:6-15`, `28-42`). Field dibagi menjadi customer/platform lalu item bernomor yang dapat ditambah; item terakhir tidak punya tombol hapus (`55-75`, `77-143`).
- Field **Harga Khusus (opsional)** menjelaskan bahwa kosong berarti memakai harga dasar varian (`116-124`). Ini contoh baik menjelaskan konsekuensi default, bukan sekadar “opsional”.
- Komponen field menyalurkan error ke input berlabel, dan input menempatkan `ErrorDisplay` di bawahnya (`src/components/forms/common/fields/text-field.tsx:14-25`; `src/components/forms/common/inputs/text-input.tsx:17-21`).
- Submit dinonaktifkan ketika tidak bisa submit atau request pending, dengan spinner; label aksi tetap tersedia (`src/components/forms/common/form-components/subscribe-button.tsx:14-26`).
- Edit Email menggunakan data awal, label “Ubah Email”, skeleton saat mengambil data, serta toast sukses/gagal setelah mutation (`src/routes/_dashboard/email/$id.tsx:27-40`, `65-86`; `src/components/forms/email.form.tsx:23-35`).

**Kelemahan spesifik:** harga khusus hanya `z.string().optional()` meski input number, kemudian dikonversi `parseInt`; tidak ada batas positif/integer di schema ini (`src/components/forms/transaction-create.form.tsx:6-9`, `116-124`; `src/routes/_dashboard/transaction/create.tsx:41-48`). Password pada form Email tidak diberi `type="password"` sehingga komponen default-nya text (`src/components/forms/email.form.tsx:53-58`; `src/components/forms/common/fields/text-field.tsx:20`). Jangan menyalin pola penyajian kredensial tersebut ke koneksi provider Notipay.

**Transfer ke Notipay:** label sesuai tugas, error dekat field, default dijelaskan dampaknya, pending mencegah submit ulang, dan konfirmasi sukses menyebut objek/hasil. Nominal pokok perlu validasi nominal yang eksplisit, bukan sekadar input number; kredensial wajib diperlakukan sebagai rahasia. Jangan menerapkan form transaksi penyewaan akun sebagai template domain pembayaran.

## 6. Loading, gagal, kosong, dan aksi berisiko

- Daftar Transaksi memiliki skeleton dan empty state **Transaksi tidak ditemukan** (`src/routes/_dashboard/transaction/index.tsx:295-303`, `463-466`).
- Hapus transaksi membuka konfirmasi yang menyebut ID, permanen, dan tidak dapat dibatalkan; sukses/gagal memberi toast dan memperbarui query (`src/routes/_dashboard/transaction/index.tsx:121-148`). Ambil prinsip konfirmasi konsekuensi, bukan menyarankan penghapusan catatan finansial Notipay.
- Root memiliki layar error dengan pesan dan loading **Memuat halaman...**, serta toaster global (`src/routes/__root.tsx:16-42`). Layar error ini tidak menyediakan tombol coba lagi; bukan pengganti penanganan error query lokal.
- Daftar Transaksi hanya membaca `data`/`isLoading`; cabang selain loading/data langsung empty state (`src/routes/_dashboard/transaction/index.tsx:114-119`, `295-303`, `463-466`). Karena itu kode berpotensi menyatakan “tidak ditemukan” ketika request gagal tanpa data. Edit Email juga tetap merender form dengan `initialData={email}` setelah loading selesai tanpa cabang gagal/tidak ditemukan (`src/routes/_dashboard/email/$id.tsx:75-87`).

**Transfer ke Notipay:** pisahkan minimal loading, gagal mengambil data + coba lagi, belum ada data + langkah awal, dan tidak ada hasil filter + reset filter. Untuk mutasi finansial, hasil dan langkah pemulihan harus bertahan di halaman bila penting; toast saja tidak cukup sebagai rekam hasil.

## 7. Panduan workflow dan integrasi

Contoh terkuat adalah **Hubungkan ke Agregator**, bukan Home:

1. Pengguna memilih provider, baru melihat konfigurasi yang sesuai (`src/routes/_dashboard/email/connect.$id.tsx:321-340`, `375-451`).
2. OAuth menjelaskan konteks eksternal: buka konfirmasi di profil browser tempat akun email masuk; tersedia tautan read-only, salin dengan label berubah **Tersalin**, dan **Otorisasi Sekarang** (`459-492`, `523-536`).
3. Sambil menunggu, halaman menjelaskan apa yang sedang ditunggu dan bahwa status akan berubah otomatis (`496-506`). Kode mendengarkan event, memeriksa ulang status tersimpan, dan melakukan refetch berkala saat menunggu (`153-198`). Jadi keberhasilan tidak hanya diasumsikan setelah tombol otorisasi diklik.
4. Berhasil menampilkan **Koneksi Berhasil!**, alamat email, kemampuan memproses email, dan aksi kembali ke daftar (`353-371`).
5. Untuk IMAP, kegagalan menyimpan pesan error dan ada UI konfigurasi ulang; provider lain juga memiliki cabang gagal/coba lagi (`231-236`; `554-577`; `706-729`; `824-847`).

**Batas:** ini wizard koneksi provider email, bukan dokumentasi integrasi pembayaran. State step/provider sebagian lokal dan sebagian dipulihkan dari `email.provider` (`67-75`, `121-141`). OAuth menampilkan menunggu dan polling tanpa batas waktu eksplisit pada effect yang diperiksa (`187-198`, `496-506`); clipboard juga langsung menyatakan sukses tanpa menunggu hasil write (`200-204`). Jangan meniru feedback sukses sebelum operasi benar-benar terkonfirmasi. Tidak ditemukan onboarding lintas fitur pada Home yang diperiksa; Home berisi analitik (`src/routes/_dashboard/index.tsx:55-249`).

**Transfer ke Notipay:** setup koneksi provider dapat memandu pilih provider → kredensial/otorisasi yang relevan → verifikasi koneksi → hasil dan langkah berikut. Bedakan “data tersimpan” dari “koneksi terverifikasi” dan dari “merchant siap menerima pembayaran”. Sediakan pemulihan saat gagal, kedaluwarsa menunggu, dan status yang bisa dibuka kembali. Ini adaptasi pola alur Atlas, bukan klaim bahwa Atlas sudah mencakup seluruh tahapan Notipay tersebut.

## Daftar pola transferable untuk rencana utama

| Prioritas usulan | Pola | Contoh Atlas yang terbukti | Adaptasi Notipay |
|---|---|---|---|
| Tinggi | Orientasi sebelum aksi | Transaksi: judul, deskripsi, Transaksi Baru (`transaction/index.tsx:224-241`) | Jelaskan tujuan halaman dan aksi utama sesuai tugas pengguna |
| Tinggi | Filter URL dan reset halaman | Transaksi (`transaction/index.tsx:156-220`) | Merchant/status/periode/search dapat dibagikan; sinkronkan kontrol dan pertahankan konteks kembali |
| Tinggi | Angka dengan cakupan/waktu | Overview (`index.tsx:108-156`) | Pisahkan nominal pokok, total pembayaran, biaya layanan, kredit; sebut cakupan dan zona waktu |
| Tinggi | Setup bertahap dan hasil terverifikasi | Koneksi Email (`email/connect.$id.tsx:321-371`, `459-536`) | Pandu koneksi provider; tampilkan apa yang selesai dan apa yang masih perlu dilakukan |
| Tinggi | Form berlabel, error lokal, pending | Form Transaksi (`transaction-create.form.tsx:6-15`, `55-75`); input/button bersama | Validasi sebelum request, jelaskan nominal/default, cegah submit ganda |
| Menengah | Detail tanpa kehilangan daftar | Dialog detail Transaksi (`transaction/index.tsx:480-569`) | Inspeksi singkat tanpa reset filter; tambahkan deep link bila dibutuhkan |
| Menengah | Ringkas mobile sesuai tugas | Grid/table Akun (`account/index.tsx:183-202`, `241-277`) | Pilih informasi terpenting pada layar sempit; jangan hanya mengecilkan tabel |
| Menengah | Konsekuensi aksi dinyatakan | Konfirmasi hapus (`transaction/index.tsx:135-148`) | Konfirmasi aksi berisiko sesuai aturan domain, tanpa menyalin penghapusan finansial |

Pada tabel ini path singkat halaman relatif terhadap `src/routes/_dashboard/`; nama form relatif terhadap `src/components/forms/`.

## Pengaman istilah dan keputusan domain

- Atlas membedakan **Payment**, **Voucher**, dan **Transaksi pemberian akses akun** (`/home/arrosa/projects/atlas/GLOSSARY.md:22-32`; `/home/arrosa/projects/atlas/docs/adr/0001-separate-payment-voucher-and-transaction.md:3-7`). Tampilan “Transaksi” di dashboard bukan model yang boleh diterjemahkan otomatis menjadi transaksi pembayaran Notipay. Bagian portal ADR lama sudah dinyatakan digantikan; riset ini tidak memakai riwayat model voucher sebagai persyaratan baru.
- Notipay membedakan **pengguna**, **merchant**, dan **koneksi provider** (`/home/arrosa/projects/atlas-notipay/GLOSSARY.md:7-21`), serta **transaksi pembayaran** vs **transaksi provider** (`27-33`). Rekomendasi UI harus mempertahankan batas tersebut.
- **Kredit** adalah saldo layanan, bukan uang yang bisa ditarik; **kedaluwarsa pembayaran** tidak menonaktifkan QRIS provider (`/home/arrosa/projects/atlas-notipay/GLOSSARY.md:47-49`, `63-67`). Label ringkasan dan bantuan harus menjelaskan konsekuensi ini; tidak ada alasan menyalin istilah penghasilan/akun Atlas ke Notipay.

## Validasi lanjutan yang diperlukan sebelum implementasi

1. Uji alur pengguna baru: memahami pengguna → koneksi provider → merchant → transaksi pembayaran, tanpa bantuan istilah internal.
2. Uji mobile, keyboard, fokus modal, dan kemampuan mengenali nominal/status tanpa membuka banyak layar.
3. Uji kembali dari detail/create dengan filter aktif; reload dan bagikan URL; pastikan kontrol dan hasil daftar selalu konsisten.
4. Uji jaringan gagal, data kosong, pending lama, otorisasi ditinggalkan, dan salin clipboard gagal. Semua ini belum diverifikasi runtime dalam riset read-only ini.
