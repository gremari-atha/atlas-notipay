# UX dashboard — spec implementasi

Status: ready-for-agent

Tanggal: 4 Desember 2026. Pengguna menyetujui arah perbaikan dan kemudian
meminta implementasi UX-01–11 berurutan. Otorisasi dan progres aktual dicatat di
tracker; label kesiapan bukan pernyataan pekerjaan sudah selesai.

## Mulai dari sini

1. Baca [tracker](implementation.md), pilih tiket dengan dependensi selesai.
2. Baca spec ini dan tiket yang dipilih. Gunakan [rencana UX](../../docs/rencana-perbaikan-ux.md)
   untuk alasan desain dan [riset Atlas](../../research-docs/atlas-dashboard-ux-reference.md)
   jika membutuhkan contoh sumber pembanding.
3. Saat implementasi sudah diminta, jalankan protokol pengerjaan di tracker.

Spec ini mengikat perilaku lintas halaman. Tiket memegang checklist penerimaan
per bagian; tracker hanya merangkum progres dan bukti. Perubahan lingkup dicatat
di tracker sebelum tiket diperbarui. Aturan domain tetap mengikuti
[glossary](../../GLOSSARY.md) dan kontrak backend yang ada.

## Sasaran

Pengguna dapat menyiapkan Merchant, membuat dan membagikan pembayaran, menemukan
hasil, serta memahami Kredit tanpa mempelajari istilah internal. Admin dapat
menemukan objek dan melakukan tindak lanjut tanpa menelusuri kartu panjang.

Ambil pola interaksi Atlas Dashboard: tanggal manusia, orientasi halaman, tabel
berkolom, filter dekat daftar, serta panduan tugas. Identitas visual Notipay,
Base UI, tema, dan struktur menu utamanya dipertahankan.

## Kontrak pengalaman

### Informasi yang terbaca

- Tanggal `4 Desember 2026`; tanggal+waktu `4 Desember 2026, 14.30 WIB`.
  Format bersama menggunakan Asia/Jakarta pada server dan browser; tanggal
  tanpa nol depan. Detik hanya untuk audit/diagnostik yang memerlukan presisi.
  Nilai tanggal kosong/tidak valid diberi keadaan yang jelas, bukan tanggal palsu.
- Timestamp, presisi bukti, countdown, dan clock server tidak diubah. Input native
  boleh mengikuti browser, tetapi ringkasan tanggal terpilih menggunakan format manusia.
- Aksi utama konsisten **Buat pembayaran**; hasilnya disebut **Tautan pembayaran**.
  `Reference ID`, API key, dan istilah teknis tetap tersedia pada integrasi/filter
  tepat, disertai keterangan yang diperlukan.
- Pemetaan status mempertahankan makna sekarang: menunggu pembayaran, pengecekan
  tambahan, pembayaran berhasil, dan tidak terkonfirmasi. Status koneksi belum
  diuji berbeda dari berhasil digunakan. Gagal webhook bukan gagal pembayaran.
- Nominal pokok, Kode unik, Total pembayaran, Biaya layanan, dan Kredit tetap
  dibedakan. Kredit bukan dana yang dapat dicairkan.
- Feedback lokal membedakan loading, kosong awal, tidak cocok filter, gagal baca,
  hasil mutasi belum pasti, dan sukses terkonfirmasi. Toast hanya pelengkap.

### Daftar dan konteks

- Desktop: tabel semantik dengan header, satu objek per baris, nominal rata kanan,
  status teks, serta detail/aksi yang jelas. Mobile: item terstruktur berisi
  identitas, nominal/status, Merchant/waktu, dan aksi. Informasi inti bukan hanya
  tooltip atau kolom yang hilang pada mobile.
- Filter umum dekat daftar; filter teknis berada pada bagian lanjutan. Semua
  kontrol mencerminkan filter efektif dari URL, termasuk setelah Back/reload.
- Default cakupan Transaksi tetap sama. Merchant dipilih melalui nama+kode;
  Merchant arsip tetap tersedia untuk riwayat, tetapi bukan pembayaran baru.
- Periode berarti **dibuat pada**, dengan awal inklusif dan akhir eksklusif WIB.
  Pilihan 4–6 Desember berarti `[4 Desember 00.00, 7 Desember 00.00)` WIB.
  Hari ini, 7 hari terakhir (hari ini+6 hari sebelumnya), dan Bulan ini dihitung
  menurut kalender WIB dan disimpan sebagai timestamp konkret dalam URL saat diterapkan.
- Deep link filter waktu lama tetap didukung: batas jam/menit khusus jangan diam-diam
  dibulatkan menjadi satu hari. Preset/custom hanya mengganti waktu jika diterapkan.
- Pagination tetap cursor/urutan yang didukung endpoint. Filter baru mengulang
  cursor; jumlah item saat ini tidak diberi label sebagai total global.
- Detail pembayaran tetap halaman dengan URL. Konteks kembali Pengguna/Admin
  memakai tujuan internal yang divalidasi; tidak menerima redirect bebas.

### Komposisi tugas

| Permukaan | Kontrak hasil |
| --- | --- |
| Ringkasan | Aksi buat pembayaran, kondisi yang perlu tindakan, saldo layanan, metrik seluruh waktu, maksimum lima pembayaran terbaru; tidak ada agregasi palsu dari pratinjau. |
| Buat/detail pembayaran | Merchant+Nominal pokok, deskripsi opsional; setelah berhasil bantu salin/bagikan tautan dan pantau hasil. Rincian teknis tetap tersedia. |
| Penyiapan | Section Identitas dan kontak → QRIS dan Koneksi provider → Pengaturan lanjutan → simpan/langkah berikutnya; bukan wizard baru pada iterasi ini. |
| Merchant | Daftar/filter nama/kode dan arsip, satu editor kontekstual di halaman yang sama. Filter, draf, dan fokus tetap aman saat simpan/batal. |
| QRIS | Unggah gambar menjadi jalur utama, teks tetap alternatif dan dapat diperiksa; dekode bukan validasi kepemilikan. |
| Kredit | Saldo tetap terlihat; Beli Kredit, Riwayat pembelian, dan Mutasi Kredit dipisah dengan tab/section bertautan langsung. Mutasi adalah riwayat perubahan Kredit. |
| Koneksi/API key | Kondisi+dampak+tindakan terlihat; ID/diagnostik sekunder. API key baru sekali tampil tetap mendapat perhatian khusus. |
| Webhook/Notifikasi | Label Kegagalan webhook sesuai cakupan aktual; pesan ringkas dan tautan tindak lanjut yang relevan. |
| Admin | Ringkasan dan daftar investigasi mudah dipindai; tindakan finansial/pembatasan menunjukkan sasaran, dampak, hasil, dan jalur kembali. |
| Akun/auth | Tidak dirombak; smoke navigasi/sesi bila komponen bersama berubah. |
| Checkout | Hanya konsistensi tanggal, istilah, dan petunjuk sesuai status; shell, QRIS, expiry, dan redirect tetap. |

Konvensi Kredit: `/kredit#isi` membuka Beli Kredit, `/kredit#pembelian` membuka
Riwayat pembelian, dan `/kredit#riwayat` membuka Mutasi Kredit. `/kredit` membuka
Beli Kredit. Hash tidak dikenal kembali ke default. Tujuan kembali detail boleh
ditambah dengan **nilai internal eksplisit** tersebut bila dibutuhkan; pembatasan
URL tetap ketat. Draf/intent pembelian hidup pada pemilik state yang bertahan saat
tab berubah, bukan mengikuti mount tab.

## Batas keselamatan dan lingkup

- Backend, migrasi, kontrak, otorisasi, ledger, tarif, retensi, settlement, dan
  idempotensi tetap. Respons server adalah sumber total/status dan hasil mutasi.
- Retry hasil belum pasti memulihkan operasi yang sama, termasuk setelah reload;
  menutup panel atau mengganti tab bukan membatalkan operasi.
- Penyimpanan konfigurasi/token tidak membuktikan koneksi pulih/kepemilikan QRIS.
  Ikuti [ADR koneksi persisten](../../docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md),
  termasuk **AKUN SAMA**, penggunaan ulang koneksi, dan larangan akun berbeda
  diperlakukan sebagai rotasi akun lama.
- Kedaluwarsa logis tidak membatalkan QRIS provider. Riwayat dan akhir pengecekan
  tetap dapat ditelusuri; jangan mengajak pembayaran dari QRIS historis.
- Secret sekali tampil, konfirmasi aksi berisiko, retensi diagnostik, blokir
  transaksi vs pembekuan akses, serta pemisahan alasan internal/pesan pengguna tetap.
- Tidak termasuk: pencarian bebas Transaksi, sorting global baru, total hasil
  global, grafik/periode ringkasan baru, riwayat Kredit Pengguna lengkap/berhalaman,
  tombol tes provider live, migrasi library, dan redesign landing.
- Perubahan kontrak yang ternyata diperlukan menjadi usulan terpisah; jangan
  menyelipkannya untuk menyelesaikan checklist UI. Kekurangan data ditampilkan
  jujur dan diberi fallback, bukan ditebak.

## Penerimaan lintas fitur

Semua tiket mengikuti [matriks verifikasi](verification.md). Kebutuhan spesifik
berada pada tiket; seluruhnya baru dianggap selesai setelah bukti dicatat,
regresi relevan diperiksa, dan tracker disinkronkan. Tidak ada klaim provider
live, kapasitas, atau hasil uji kegunaan manusia berdasarkan fixture/screenshot.
