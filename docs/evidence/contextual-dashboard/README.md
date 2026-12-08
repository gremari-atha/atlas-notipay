# Bukti dashboard kontekstual

Data seluruh capture berasal dari fixture terisolasi, bukan data produksi atau
verifikasi provider live. Secret sekali tampil tidak termasuk screenshot.

- `first/`, `admin/`: run terarah awal; sebagian gagal, **bukan** bukti penerimaan.
- `combined/`: regresi gabungan pertama, termasuk temuan tabel yang terlalu sempit.
- `final/`: inspeksi lintas halaman pada 360/768/1440 px, terang/gelap; nama folder
  menandai percobaan verifikasi, bukan klaim semua tes pada run tersebut lulus.
- `followup/`: hasil pemberian/penyesuaian yang sudah dipisahkan dari form selesai.
- `confirmed/`: snapshot konfirmasi terbaru, **86/86 browser + 3/3 outage** lulus
  tanpa skip; 263 capture fixture, termasuk perbaikan batas filter/API key kosong
  dan hasil pemberian/penyesuaian. Gunakan direktori ini untuk kondisi terkini.

## Contoh inspeksi terbaru

| Permukaan | Capture |
| --- | --- |
| Dashboard, tabel ringkas | [Desktop terang](confirmed/user/ringkasan-terang-1440.png) · [Mobile gelap](confirmed/user/ringkasan-gelap-360.png) |
| Merchant detail baca-saja | [Mobile gelap](confirmed/merchant-detail/gelap-360.png) |
| Editor Merchant | [Desktop](confirmed/editor/merchant-1440.png) |
| Transaksi | [Desktop gelap](confirmed/user/transaksi-gelap-1440.png) |
| Kredit | [Mobile terang](confirmed/user/kredit-terang-360.png) |
| Koneksi provider | [Tablet terang](confirmed/user/koneksi-terang-768.png) |
| Admin ringkasan | [Desktop terang](confirmed/admin/ringkasan-terang-1440.png) |
| Admin operasional | [Mobile gelap](confirmed/admin/operasional-gelap-360.png) |
| Admin sumber transaksi | [Tablet gelap](confirmed/admin/transaksi-gelap-768.png) |
| Admin Pengguna | [Tablet terang](confirmed/admin/pengguna-terang-768.png) |
| Merchant Atlas | [Mobile gelap](confirmed/admin/merchant-atlas-gelap-360.png) |
| Hasil penyesuaian | [Mobile gelap](confirmed/penyesuaian-hasil/gelap-360.png) |

Ringkasan run, kegagalan/perbaikan, pengaman dan matriks halaman ada pada
[riwayat implementasi](../../dashboard-merchant-contextual.md). Lulus otomatis
tidak dianggap sebagai persetujuan UX baru oleh pengguna.
