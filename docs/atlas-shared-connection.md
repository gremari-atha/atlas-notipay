# Koneksi akun internal untuk Merchant Atlas

Merchant Atlas boleh memakai satu koneksi GoPay milik akun Pengguna internal yang
dikendalikan pengelola Atlas. Admin menunjuk hubungan itu; tidak ada sharing antar
Pengguna. Pemilik koneksi, sesi, ID polling, alokasi total, dan namespace konsumsi
bukti tetap satu. Dana pembelian Kredit menuju akun GoPay yang terhubung.

## Penggunaan

1. Pastikan akun internal sudah terverifikasi/onboarded dan koneksi GoPay siap.
2. Pada Admin → Merchant Atlas, pilih **Koneksi akun internal**.
3. Cari email, pilih akun, lalu pilih koneksi. Tidak ada hasil yang otomatis dipilih.
4. Periksa Merchant/outlet dan kondisi sesi. Konfirmasikan kendali akun dan
   kecocokan QRIS, isi alasan, lalu simpan.
5. Setelah simpan, kartu menunjukkan email pemilik dan sumber internal. Halaman
   koneksi pemilik menampilkan **Juga digunakan oleh Merchant Atlas**.

Memilih/batal belum mengubah konfigurasi. Jika respons simpan terputus, muat ulang
untuk memeriksa sumber tersimpan. Jangan login kembali untuk mengatasi respons
yang hilang. Sumber dedicated tetap tersedia; pilih koneksi khusus Atlas tersimpan
atau hubungkan akun khusus jika memang diperlukan.

QRIS Merchant Atlas dikonfigurasi terpisah, tidak disalin otomatis dari Merchant
Pengguna. Validasi lokal/CRC dan sesi ready **bukan** pembuktian kepemilikan QRIS.
Implementasi ini tidak memakai pemetaan identitas QRIS lintas issuer ke scope
GoPay sebagai bukti otomatis. Konfirmasi Admin dan uji penerimaan berizin tetap
diperlukan. Payload yang tidak sah ditolak; jangan mengganti nominal/identitas
QRIS secara manual atau menganggap nama toko membuktikan kesesuaian akun.

## Gangguan dan perubahan

- Reconnect/OTP untuk sumber internal harus melalui akun Pengguna pemilik,
  mempertahankan akun dan scope yang sama. Admin tidak memperoleh hak reconnect
  lintas akun. Refresh otomatis tetap satu, dan respons worker lama difencing.
- Pembekuan pemilik internal menutup pembelian Kredit baru. Blokir transaksi
  biasa pemilik saja tidak menutup pembelian Kredit Merchant Atlas. Pembayaran
  yang sudah diterima tetap diproses, dan retry key lama tetap membaca hasil asal.
- Gangguan sementara tidak memicu koneksi cadangan otomatis. Kondisi sesi dan
  kondisi feed ditampilkan terpisah; keduanya berdampak ke pemakaian bersama.
- Koneksi/QRIS/filter outlet Atlas tidak boleh diganti selama ada pembelian
  `pending`/`verifying`. Nama/kontak tetap dapat diperbarui; snapshot lama tidak berubah.
- Mengarsipkan Merchant Pengguna tidak menghapus koneksi atau hubungan Atlas.
- Diagnostik feed pada koneksi yang pernah dipakai bersama hanya memperlihatkan
  ringkasan kesehatan, bahkan sesudah dilepas. Bukti minimum per pembayaran tetap
  tersedia pada pembayaran masing-masing; daftar pembeli lain tidak dibuka.

## Kontrak Admin

- `GET /api/v1/admin/users/{id}/provider-connections?after=...`: kandidat internal,
  maksimal 50 koneksi dan pratinjau maksimal 10 kode Merchant per koneksi.
- `GET /api/v1/admin/atlas-connections?after=...`: koneksi dedicated tersimpan.
- Respons kandidat: `data.items`, `data.next_cursor`; kirim cursor berikut sebagai
  `after` tanpa perubahan. Pemilihan kandidat tidak memanggil provider.
- GET/PUT `/api/v1/admin/atlas-merchant`: `connection_source` berupa `dedicated`
  atau `internal_user`. Penunjukan internal baru memerlukan `connection_id`,
  `connection_owner_id` yang cocok, `internal_confirmed=true`, serta alasan.
- Pemilik/email hanya tersedia pada proyeksi Admin. API integrasi dan endpoint
  Merchant Pengguna tidak mendapat kemampuan sharing.
- Audit menyimpan sumber, koneksi, dan pemilik lama/baru dalam `details` untuk
  perubahan hubungan, tidak memasukkan token/OTP ke alasan atau log.

## Cutover dan rollback

1. Backup database **dan** kunci enkripsi. Deploy kode/migrasi 030; konfigurasi
   lama tetap dedicated sampai dipilih Admin.
2. Selesaikan transaksi aktif Merchant Atlas pada sumber lama.
3. Pilih koneksi internal yang sudah ada dan konfirmasikan QRIS/scope. Jangan
   menghapus koneksi lama, memindahkan pembayaran, atau menggabungkan ledger/event.
4. Konsumsi bukti historis tetap per connection ID. Dua koneksi lama untuk satu
   akun belum mendapat deduplikasi global; tinjau overlap pembayaran tertunda
   sebelum pemulihan manual. Sharing ke depan tidak membetulkan sejarah duplikat.
5. Uji satu pembayaran pelanggan dan satu pembelian Kredit dengan izin pemilik.
6. Untuk kembali dedicated, tunggu transaksi aktif final lalu pilih sumber
   dedicated yang valid. Jangan menjalankan aplikasi lama yang tidak memahami
   internal_user sebelum hubungan dikembalikan. Jangan menghapus migrasi/data
   untuk rollback.

## Batas bukti

Pengujian otomatis menggunakan database dan proses aplikasi nyata dengan provider
sintetis, bukan login atau pembayaran GoPay live. Pergantian sumber development/
produksi dan uji penerimaan riil harus dilakukan pengelola setelah backup serta
izin untuk interaksi provider. Hasil eksekusi dicatat pada tiket fitur di
`.scratch/atlas-shared-provider-connection/issues/`.
