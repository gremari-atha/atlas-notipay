# Penyesuaian kredit

Admin membuka **Penyesuaian Kredit** dari dashboard Admin. Koreksi adalah posting
baru, bukan pengubahan posting lama, refund Kredit, atau pemaksaan status sukses.

## Pembelian expired

1. Cari pembelian menggunakan email, ID Pengguna, atau ID pembelian.
2. Periksa snapshot Nominal pokok, Total pembayaran, tenggat, filter outlet, serta
   provider/koneksi historis. Bukti settlement yang tersedia ditampilkan; tidak
   adanya bukti bukan pernyataan bahwa uang tidak terkirim. Halaman ini tidak
   memanggil provider atau menganggap referensi yang diketik sebagai bukti valid.
3. Periksa pembayaran di sumber yang sesuai. Isi ID transaksi provider **asli**
   sebagai string (termasuk nol di depan), referensi pemeriksaan, dan alasan
   internal. Jangan menyimpan kredensial atau data pribadi yang tidak diperlukan.
4. Ketik `DIPERIKSA` untuk mencatat pemeriksaan Admin, kemudian catat penyesuaian.

Penerima dan jumlah dikunci ke pemilik serta Nominal pokok pembelian. Kode unik
tidak dikreditkan. Transaksi asal tetap `expired`, termasuk versi status dan event
historisnya. Riwayat pembelian/detail menampilkan penyelesaian tertaut; ledger
Pengguna menampilkan posting Penyesuaian Kredit dan tautan pembelian asal.
Kontak WhatsApp Atlas historis tetap tersedia untuk pembelian tidak terkonfirmasi.

Konsumsi bukti memakai tabel dan constraint yang sama dengan settlement otomatis:
`(provider, connection_id persisten, provider_id string)`. Koneksi diambil dari
transaksi asal, tidak dari konfigurasi Atlas terbaru, token, atau input Admin.
Satu pembelian hanya dapat mempunyai satu penyelesaian tertaut. Ini tidak
menghapus keterbatasan namespace lintas koneksi duplikat dalam ADR 0001.

## Koreksi pencatatan umum

Gunakan **Koreksi pencatatan umum / tindakan baru**, isi ID Pengguna, lalu periksa
identitas dan riwayat penerima. Delta integer boleh positif atau negatif, bukan
nol, dengan batas ±9.007.199.254.740.991 per operasi. Saldo hasil boleh negatif;
overflow/underflow int64 ditolak. Koreksi umum memerlukan alasan dan referensi
sumber, tetapi tidak mengonsumsi bukti pembayaran. Penyelesaian top-up expired
harus memakai alur pembelian tertaut, bukan koreksi umum sebagai pengganti.

Referensi sumber terlihat kepada Pengguna; alasan internal hanya untuk Admin.
Saldo yang melintasi dari tidak negatif menjadi negatif membuat notifikasi dalam
commit yang sama. Koreksi tidak mengubah verifikasi, onboarding, blokir, atau freeze.

## Retry, audit, dan atomisitas

Setiap operasi HTTP memerlukan `Idempotency-Key` dalam scope penyesuaian, sesi
Admin aktif, serta Origin yang tepat. Retry mengembalikan hasil historis yang sama;
perubahan intent menghasilkan konflik. Browser mempertahankan input/key di
`sessionStorage` sebelum submit, termasuk setelah respons hilang atau reload.
Jangan membuat operasi pengganti sebelum hasil operasi sebelumnya dipastikan.

Saldo, ledger, konsumsi bukti, hubungan penyelesaian, hasil operasi, notifikasi
yang relevan, dan audit `admin_credit_adjusted` commit bersama. Audit menyimpan
actor Admin, alasan internal, waktu, dan ID penyesuaian; hasil penyesuaian memuat
penerima, ledger, referensi sumber, serta pembelian/namespace bukti bila tertaut.
Lock mengikuti koneksi → pembayaran → konsumsi bukti → akun Kredit, sesuai worker
settlement. Record penyesuaian dan konsumsi bukti immutable di PostgreSQL.

Kontrak endpoint: [OpenAPI](openapi.yaml), `/api/v1/admin/credit-adjustments` dan
`/api/v1/admin/credit-purchases`. Ini pencatatan pemeriksaan manual Admin, bukan
verifikasi live Shopee atau jaminan keterkaitan invoice provider.
