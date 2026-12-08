# GoPay satu-satunya provider aktif

Pada 2026-12-08 pemilik memilih menghapus ShopeePay, bukan menundanya. Keputusan
ini menggantikan dukungan ShopeePay pada ADR 0001–0003: adapter, autentikasi,
token manual, penghubung perangkat browser, dan pilihan UI dihapus. Atlas hanya
menawarkan GoPay dengan login nomor/OTP, scope eksplisit, dan sesi terenkripsi.

Migrasi lama dan dokumen bukti historis tidak ditulis ulang. Migrasi baru menolak
koneksi/attempt provider yang tidak didukung, tetapi tidak menghapus pembayaran,
ledger, atau byte webhook historis pada instalasi lain. Runtime tidak memakai
provider lama untuk transaksi baru, polling, refresh, atau autentikasi ulang.
Penghapusan penuh data uji lokal `invitsini` dilakukan terpisah dengan izin pemilik,
bukan efek samping migrasi. Format QRIS ala Midtrans, Bearer/HMAC Atlas, settlement
atomik, dan namespace deduplikasi persisten tetap berlaku. Pemulihan sesi GoPay
setelah logout sebenarnya belum disertifikasi lewat uji live.
