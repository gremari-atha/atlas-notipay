# Uji manual ShopeePay — konfirmasi pemilik dan akhir pagination

Dicatat 2026-11-13 dari klarifikasi pengguna dalam percakapan tiket 02.
Ini transkripsi pernyataan dan respons yang diberikan pemilik akun berwenang,
bukan hasil request agen atau dokumentasi resmi Shopee. Laporan awal di
[uji-manual-api-shopeepay.md](uji-manual-api-shopeepay.md) tetap tidak diubah.
Tanggal/jam capture respons lanjutan serta HTTP statusnya tidak disertakan.

## Konfirmasi pemilik

- `amount` adalah nominal bruto yang benar-benar dibayarkan Pembayar. `"5.000"`
  berarti Rp5.000, bukan penerimaan neto sesudah potongan. Transaksi pada laporan
  awal berasal dari bisnis pemilik yang menerima pembayaran manual tanpa Kode
  unik Atlas. Nilai seperti `"5.023"` adalah **contoh ilustratif** Total pembayaran
  saat Atlas menambahkan Kode unik, bukan capture pembayaran Atlas yang sudah
  dilakukan.
- Kode status yang dikonfirmasi: `1` sedang diproses (belum berhasil, bukan
  gagal), `3` berhasil, `5` gagal. Hanya `3` menjadi status kandidat pembayaran
  valid. Pemetaan lama dari pihak ketiga (`5=expired`, `2=failed`, `4=refunded`)
  tidak dijadikan acuan. Kode selain 1/3/5 tetap unknown sampai ada bukti.
- `createTime` cocok dengan waktu transaksi **diterima**, yaitu waktu berhasil
  atau gagal pada transaksi dengan hasil tersebut, **bukan waktu dibuat**.
  Jangan menyebutnya waktu sukses untuk status 1/5/unknown. Pada status 3,
  pernyataan pemilik mengaitkannya dengan waktu pembayaran berhasil. Pengamatan
  poll terakhir belum terlihat/pertama terlihat, akurasi clock, dan metode
  pembulatan timestamp belum disertakan.
- Token pada akun ini tetap sama sejak pendaftaran beberapa tahun lalu; belum
  pernah ada pengamatan rotasi. Ini riwayat satu akun, **bukan jaminan token tidak
  bisa kedaluwarsa/dicabut**. Respons invalid token sebelumnya diperoleh dengan
  sengaja memasukkan token yang salah, bukan pengujian expiry atau pencabutan.
- Token diperoleh dari request portal ShopeePay Merchant web melalui developer
  tools. Ini token akses portal, bukan API key Atlas atau API key resmi yang
  terpisah. Token tetap rahasia meskipun berumur panjang. Pemilik memakai satu
  token itu; cakupan lintas akun/outlet dan kestabilan merchantId/storeId lintas
  rotasi belum dibuktikan. Tidak perlu memaksa rotasi akun untuk menyimpulkan
  sesuatu yang memang belum diuji.

## Respons sesudah halaman terakhir berisi data

Body yang diberikan pemilik, dipertahankan tanpa mengubah nilai. Masih ada
`list` dan `next_position` pada halaman terakhir berisi data; request berikutnya
memberi body ini. `last_position` adalah cursor mundur, bukan cursor berikutnya.
Total/agregat tetap ada walaupun tidak ada record pada halaman tersebut.

```json
{
    "code": 0,
    "data": {
        "total": "8",
        "totalNetSales": "92.000",
        "totalCompletedCount": "8",
        "last_position": "AXntAfmx+ZaFU5Ur8VfNFTvKq1uqkIZhQtaJFuGgWo6xlPGvbymue4M+4ou9ENNiSRLU7bKMLg96eK2thQ2ZKw==--b"
    },
    "msg": ""
}
```

Ketiadaan `list` dan `next_position` pada bentuk terminal ini adalah observasi
yang sah, bukan otomatis respons rusak. Sebaliknya, hilangnya field tanpa
penanda dan metadata terminal yang dikenali tetap tidak membuktikan selesai.
Tidak ada bukti bahwa `next_position: ""` adalah bentuk terminal yang dikirim
provider; hipotesis awal tersebut diganti oleh bentuk yang diamati ini.

## Contoh halaman lanjutan berisi data — disingkat pemilik

**Bukan fixture transaksi lengkap.** Pemilik mengganti seluruh isi list dengan
kalimat penjelasan agar ringkas. Body ini membuktikan bentuk field/cursor yang
dilaporkan, bukan isi transaksi; parser harus tetap menolak kalimat tersebut
sebagai record transaksi. Fixture replay yang mengisi record rekaan harus diberi
label synthetic, bukan authorized_capture.

```json
{
    "code": 0,
    "data": {
        "list": ["Data ada dan bentuknya sama seperti response page 1 tapi aku hilangkan agar singkat"],
        "total": "203",
        "totalNetSales": "2.474.601",
        "totalCompletedCount": "203",
        "last_position": "AXntAfmx+ZaFU5Ur8VfNFYvSLYNFqFWoULdNNEwqBlxNE1JuodctUiwmyGRkkQTYExn99F4WJRL/IoLX61blTg==--b",
        "next_position": "AXntAfmx+ZaFU5Ur8VfNFYvSLYNFqFWoULdNNEwqBlxNE1JuodctUiwmyGRkkQTYExn99F4WJRL/IoLX61blTg==--f"
    },
    "msg": ""
}
```

Menurut pengamatan pemilik, halaman sesudah halaman pertama menambahkan
last_position. next_position tetap ada dari halaman pertama sampai halaman
terakhir yang berisi data. Halaman tambahan tanpa data hanya memiliki
last_position, tanpa next_position dan tanpa list.

Cursor request terminal dan seluruh rangkaian body dalam satu rentang pencarian
tidak diberikan. Total pada contoh awal/lanjutan/terminal berbeda; jangan
menyambungkannya sebagai satu pencarian lengkap atau menggunakan agregat itu
sebagai nominal pembayaran/kondisi berhenti. Pengujian QRIS hasil Atlas tetap
pekerjaan tiket 10.
