# Ringkasan dashboard Pengguna

`GET /api/v1/dashboard` memakai sesi Pengguna terverifikasi, onboarding selesai,
dan akses tidak dibekukan. API key atau sesi Admin bukan pengganti sesi Pengguna.
Identitas pemilik selalu dari sesi, bukan query parameter. Blokir transaksi,
saldo negatif, atau arsip Merchant terakhir tidak menutup dashboard/riwayat.

## Angka dan rekonsiliasi

`data.summary` dihitung backend untuk **seluruh waktu**, tanpa filter periode:

| Field | Sumber |
| --- | --- |
| `balance_exact` | Saldo Kredit bertanda terkini; termasuk bonus/pemberian, pembelian, biaya, dan penyesuaian |
| `payment_count` | Semua transaksi `kind=payment` milik Pengguna, semua status |
| `active_count` | Pembayaran pelanggan `pending` + `verifying` |
| `success_count` | Pembayaran pelanggan `success` |
| `success_amount_exact` | Jumlah Nominal pokok pembayaran pelanggan sukses, tanpa Kode unik |
| `success_total_exact` | Jumlah Total pembayaran pelanggan sukses, termasuk Kode unik |
| `problem_connection_count` | Koneksi milik Pengguna berstatus gangguan sementara/kredensial ditolak atau memiliki insiden kredensial belum pulih |
| `active_merchant_count` | Merchant milik Pengguna yang belum diarsipkan, bukan klaim akses provider berhasil |

Pembelian Kredit (`credit_purchase`) tidak menjadi penerimaan pembayaran
pelanggan. Merchant arsip tetap menyumbang transaksi historis maupun aktif.
Koneksi bersama dihitung sekali, bukan per Merchant; koneksi Merchant Atlas
tidak masuk masalah koneksi Pengguna. Token baru berstatus `untested` dengan
insiden terbuka tetap membutuhkan perhatian. `untested` tanpa insiden bukan
masalah terkonfirmasi dan bukan bukti provider berhasil.

Uang dikirim sebagai string decimal dan diformat lewat `BigInt`, tanpa
pembulatan JavaScript atau batas integer penjumlahan bigint PostgreSQL.
Saldo dan seluruh angka summary dibaca dalam satu statement/snapshot MVCC.
Pratinjau Merchant (100), pembayaran terbaru (50, termasuk pembelian Kredit),
dan ledger (100) tetap terbatas dan **bukan** sumber agregasi.
Pratinjau/daftar dapat berubah karena settlement setelah snapshot dibaca.

Tautan dashboard membuka `/transaksi?kind=payment&status=active` atau
`/transaksi?kind=payment&status=success`. `active` adalah filter gabungan, bukan
status baru. Filter jenis/status terlihat di formulir dan badge; reset membuka
semua jenis/status. Waktu di riwayat tetap WIB dengan batas waktu yang sudah ada.
Masalah koneksi menuju `/koneksi`. Mulai tiket 31, konfigurasi Merchant berada
di `/merchant`, Kredit dan ledger berada di `/kredit#riwayat`; tautan lama
`/dashboard#kredit` tetap diarahkan ke pusat Kredit.

## Query dan tampilan

Migrasi `023_dashboard_summary.sql` menambah covering index parsial
`(user_id,status) INCLUDE (amount,total) WHERE kind='payment'`. Agregat membaca
kolom nominal/status milik satu Pengguna, tanpa snapshot JSON atau bukti provider.
Index pemilik koneksi/Merchant dan insiden terbuka mendukung query konfigurasi.
Agregat seluruh waktu tetap memerlukan penelusuran riwayat milik Pengguna;
tidak ada unduhan seluruh riwayat ke browser atau panggilan provider saat render.

SSR memuat data nyata dengan `private, no-store`. Tombol **Perbarui dashboard**
membaca endpoint yang sama; loading dan kegagalan meniadakan angka lama, bukan
menggantinya dengan nol/empty. **Coba muat dashboard lagi** mencoba ulang baca
tanpa membuat transaksi. Empty, tidak ada Merchant aktif, dan saldo nol/negatif
memiliki arahan tersendiri. Tampilan menggunakan komponen/tema Atlas dan tautan
keyboard-native, termasuk mobile.

Tes `tests/dashboard_test.go` menggunakan HTTP/PostgreSQL nyata dan worker
produksi dengan provider sintetis terkontrol: campuran status, Merchant bersama/
arsip, pembelian Kredit, biaya, isolasi, guard, presisi saldo negatif, dan ukuran
melebihi pratinjau. `web/tests/dashboard.spec.ts` membuktikan navigasi/filter,
nominal/total, saldo negatif, loading/error/retry, keyboard, tema, Axe, dan layout
360/1440px. Bukti provider sintetis bukan verifikasi pembayaran Shopee live.
