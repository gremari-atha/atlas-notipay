# Bukti UX dashboard — 4 Desember 2026

Gabungan akhir: **85/85 lulus**, tanpa skip; outage tambahan **2/2 lulus**.
Build/typecheck lulus. Sumber akhir dan riwayat kegagalan/rerun tercatat pada tiket.

Seluruh gambar memakai data/QRIS sintetis di stack uji terisolasi. Tidak ada
token, secret sekali tampil, cookie, QRIS live, atau kredensial nyata yang sengaja
ditampilkan. Screenshot bukan bukti provider live atau uji kegunaan manusia.

## Pilihan bukti

| Tahap | Lokasi | Isi |
| --- | --- | --- |
| Baseline `f08ab47` | `01/before/` | Pengguna/Admin sebelum perubahan |
| Tanggal dan istilah | `02/after/` | tanggal manusia, daftar/detail |
| Transaksi | `03/after/` | tabel/item/filter |
| Ringkasan dan pembayaran | `04/final/` | peringatan, lima pembayaran, detail |
| Penyiapan/Merchant | `05/final/` | section dan editor |
| Kredit | `06/complete/user/`, `06/verified/purchases/` | tiga tab, pembelian dan mutasi |
| Koneksi/key | `07/after/` | kondisi/dampak, daftar key setelah dicabut |
| Notifikasi/webhook | `08/final/` | pesan lengkap, kegagalan final |
| Investigasi Admin | `09/after/lists/`, `09/after/admin/` | Transaksi/Pengguna/Audit/Operasional |
| Tindakan Admin | `10/after/` | form/hasil/pengaturan, terang dan gelap |
| Gabungan | `11/complete/`, `11/verified/`, `11/confirmed/` | capture rebuild gabungan dan regresi tepi |

Nama `360`, `768`, `1440` menunjukkan lebar viewport, bukan ukuran seluruh
gambar (halaman panjang dipotret penuh). Pada layar di bawah breakpoint desktop,
tabel menjadi item berlabel dengan satu DOM record agar tidak menggandakan aksi.

## Cara membaca hasil

Hasil lulus/gagal/rerun/skip ada di
[tiket dan tracker](../../../.scratch/ux-dashboard/implementation.md) dan
[catatan implementasi](../../ux-dashboard.md), bukan disimpulkan dari keberadaan
gambar. Folder antara seperti `06/after/` memuat layout yang diketahui gagal;
gunakan pilihan final di tabel, bukan menganggap seluruh folder sebagai hasil
akhir. `11/final/` adalah run gabungan awal (83 lulus/1 gagal karena build
sebelum pengaman navigasi key), bukan sumber gabungan terakhir. Log sementara
tidak disalin ke bukti permanen; ringkasan tersimpan pada
tiket agar tidak bergantung pada `/tmp/opencode`.
