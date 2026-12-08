# Pembelian Kredit melalui Merchant Atlas

## Tampilan UX Desember 2026

Pusat Kredit memakai tab Beli Kredit (`/kredit` atau `#isi`), Riwayat pembelian
(`#pembelian`) dan Mutasi Kredit (`#riwayat`). Saldo layanan tetap terlihat di
atas. Nominal cepat Rp10.000/Rp25.000/Rp50.000/Rp100.000 melengkapi input manual;
validasi nominal tetap. Draf biasa dan intent belum pasti disimpan terpisah,
dibatasi pemilik akun, dan bertahan saat berpindah tab atau reload. Hasil belum
pasti mengunci nominal untuk memulihkan pembelian yang sama.

Riwayat pembelian menggunakan tabel/item mobile dan detail kembali ke tab asal.
Mutasi memakai tabel dengan referensi posting dalam dialog; menjelaskan pembelian,
pemberian, biaya dan penyesuaian sebagai jenis
terpisah; batas 100 posting bukan riwayat lengkap. Kontrak/settlement berikut
tidak berubah. Lihat [catatan UX](dashboard-merchant-contextual.md) untuk bukti terkini.

Admin mengatur satu Merchant Atlas di `/admin/merchant-atlas`. Koneksi provider
dimiliki platform (`owner_kind=atlas`, tanpa `user_id`), bukan Pengguna. QRIS dan
sesi GoPay memakai enkripsi AES-GCM yang sama dengan Merchant Pengguna. Hubungkan
akun platform melalui nomor/OTP dan pilih scope terlebih dahulu. Menyimpan
konfigurasi Merchant tidak menghubungi provider; sesi tidak dapat dibaca ulang.
Setiap penyimpanan memerlukan alasan internal dan menulis audit dalam commit yang
sama. Sesi Admin/generasi TOTP diperiksa hingga commit perubahan.

- Kode Merchant tetap. Nama, kontak, dan rentang kode dapat diperbarui; transaksi
  lama mempertahankan snapshot.
- QRIS, filter outlet, dan koneksi tidak boleh diganti selama ada pembayaran
  `pending`/`verifying`. Akun provider berbeda memerlukan koneksi baru setelah
  transaksi aktif selesai. Koneksi lama/bukti historis tidak dipindahkan.
- Rotasi token akun yang sama memerlukan konfirmasi, mempertahankan namespace
  koneksi dan konsumsi bukti, serta memagari hasil worker sebelum rotasi.
- Merchant/koneksi platform tidak muncul sebagai pilihan penerimaan Pengguna,
  tidak dapat dibaca/diubah melalui endpoint Merchant Pengguna, dan tidak dipakai
  sebagai fallback ke Merchant Pengguna.

## Kontrak dashboard

`GET /api/v1/dashboard/credit-purchases` mengembalikan:

```json
{"data":{"available":true,"merchant_name":"Merchant Atlas","whatsapp":"+6289876543210","history":{"items":[],"next_cursor":""}}}
```

Riwayat hanya milik sesi Pengguna, dibatasi/paginasi seperti daftar transaksi.
`available=false` berarti sumber belum dikonfigurasi atau kredensial ditolak.
Endpoint ini tidak mengungkap konfigurasi/rahasia platform dan tidak memanggil
provider. `limit`, `cursor`, serta filter riwayat transaksi yang sama didukung;
jenis selalu dibatasi ke `credit_purchase`.

`POST /api/v1/dashboard/credit-purchases` memakai sesi Pengguna, Origin aplikasi,
header `Idempotency-Key` dan body `{"amount":50000}`. Nominal pokok harus
Rp10.000–Rp5.000.000 inklusif, kelipatan Rp1.000. Respons berupa snapshot transaksi
yang sama dengan pembayaran biasa, dengan `kind=credit_purchase`, tarif dan biaya
nol. Status 201 untuk baru dan 200 untuk retry. Scope key adalah pemilik + operasi
`credit_purchase`, terpisah dari `create_payment`. Retry mengembalikan status
terbaru meskipun konfigurasi/kesiapan berubah; nominal berbeda menghasilkan 409
`idempotency_conflict`.

Saldo kosong/negatif dan blokir pembayaran biasa tidak mencegah pembelian.
Freeze, verifikasi, dan onboarding tetap diperiksa backend. Merchant Atlas belum
siap menghasilkan 409 `credit_purchase_unavailable`; tidak ada transaksi parsial.
Rentang habis/batas kanal menghasilkan 409 `amount_unavailable`.

## Settlement dan tampilan

Pembelian memakai allocator per koneksi, konversi QRIS, expiry, pencocokan bukti,
lease/fencing, dan pelepasan nominal yang sama dengan pembayaran biasa. Batas
kanal Rp10.000.000 termasuk kode tetap berlaku. Satu commit sukses mengonsumsi
bukti, memposting ledger `credit_purchase/<payment_id>` sebesar pokok, menambah
saldo pemilik pembayaran, membuat notifikasi, event, dan melepas alokasi. Ini
tidak memakai pemilik koneksi (platform tidak punya saldo Pengguna), tidak
menunggu webhook atau browser, serta tidak membuat dompet utang terpisah.

Contoh saldo -500 + pembelian 50.000 dengan total 50.007: saldo sesudah 49.500;
hanya 50.000 Kredit ditambahkan, tidak ada posting biaya tambahan. Kegagalan
notifikasi membatalkan seluruh commit, termasuk bukti dan posting. Restart/retry
tidak menggandakan efek. Pembelian expired tetap final; [Penyesuaian kredit
tertaut](credit-adjustments.md) mencatat pemeriksaan Admin dan posting terpisah,
bukan paksa sukses.

Halaman `/kredit` menampilkan saldo, form, riwayat pembelian, serta ledger seluruh
jenis Kredit. Referensi penyesuaian dan pembelian asal dapat dibuka per posting.
Detail transaksi dan inbox menunjukkan hasil tersimpan. Halaman QRIS publik
memakai kontak bantuan Atlas serta polling status lokal 10 detik, menyembunyikan
QRIS saat expiry, dan membedakan pengecekan tambahan dari hasil final.

Pembuktian memakai PostgreSQL nyata, worker produksi dan provider terkontrol.
Hanya adapter GoPay yang aktif (ADR 0004); tes sintetis bukan
bukti pembayaran live atau verifikasi kepemilikan QRIS (ADR 0001).
