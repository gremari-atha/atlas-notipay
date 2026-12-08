# Merchant Atlas memakai koneksi akun internal tanpa memindahkan kepemilikan

Pada 2026-12-09 pemilik menyetujui satu pengecualian aturan kepemilikan: Admin
dapat menunjuk koneksi GoPay Pengguna internal untuk Merchant Atlas. Koneksi,
sesi, alokasi nominal dan konsumsi bukti memakai satu ID asli, bukan token yang
disalin ke koneksi kedua. Sharing antar-Pengguna tetap dilarang; reconnect tetap
melalui pemilik, dan dana menuju akun provider terkait.

Penunjukan melalui simpan Merchant Atlas dengan konfirmasi/alasan Admin, bukan
ACL serbaguna atau role Pengguna baru. Riwayat penggunaan bersama dipertahankan
untuk menyamarkan body diagnostik setelah hubungan dilepas. Pembekuan pemilik
menghalangi pembelian baru tetapi tidak settlement aktif. Pergantian sumber
menunggu pembayaran Merchant Atlas final. Ini memperluas isolasi pemilik pada
ADR 0001/0002, tanpa mengubah namespace konsumsi, fencing, atau GoPay-only ADR 0004.
