# ShopeePay melalui HTTP langsung dengan bukti terbatas

> Dukungan provider digantikan [ADR 0004](0004-gopay-satu-satunya-provider.md).
> Invariants settlement, uang, dan namespace konsumsi tetap berlaku; runtime hanya GoPay.

Pada 2026-11-13 pemilik memilih melanjutkan implementasi dari uji manual yang
tersedia dengan meniru request portal melalui HTTP langsung, bukan browser
automation yang lebih mahal resource-nya. Capture Network berurutan menunjukkan
cursor identik dengan record berbeda; kita mempertahankan perilaku itu dengan
pengaman progres dan batas pekerjaan, bukan menuntut bukti provider menyeluruh
sebelum membangun platform. Ketidakcocokan ditangani ketika ditemukan; keputusan
ini menerima ketidakpastian, bukan menyatakan API resmi atau verifikasi live agen.

## Konsekuensi

- Acuan executable dan asal bukti ada di [kontrak](../shopeepay-contract.md) dan
  [capture pagination](../../research-docs/uji-manual-api-shopeepay-pagination.md).
  Cursor berulang boleh diteruskan jika ada identitas record baru; tanpa progres
  atau melewati batas, pencarian gagal lengkap tanpa kandidat parsial.
- Asumsi operasional: satu Koneksi provider persisten mewakili satu akun provider;
  ID transaksi dianggap stabil dan unik dalam koneksi tersebut. Deduplikasi
  settlement memakai `(provider, ID koneksi persisten, transactionId string)`;
  bukan token/hash token, nama outlet, atau klaim ID unik global. Pergantian token
  akun yang sama mempertahankan koneksi dan konsumsi ID; akun berbeda bukan rotasi.
  Merchant akun yang sama menggunakan ulang koneksi yang sama.
- Identitas akun permanen, cakupan token, kestabilan ID lintas sesi/rotasi, serta
  akun sama yang dikonfigurasi sebagai koneksi berbeda belum terbukti. Namespace
  lokal tidak mencegah konsumsi ulang lintas koneksi duplikat; risiko itu diterima,
  bukan disembunyikan dengan label terverifikasi atau dijadikan gate tiket 02.
  Tuple `(merchantId, storeId, transactionId)` pada replay **hanya** pengukur progres
  halaman dan tidak mengganti key settlement di atas.
- Status 1/5 baru berdasarkan konfirmasi pemilik, status lain unknown. Format
  ambigu, ID invalid, status unknown, serta pencarian tidak lengkap tetap tidak
  dapat menyukseskan pembayaran. Risiko diterima tidak melonggarkan validasi uang,
  waktu, finalitas, atau efek internal tepat sekali.
- Tiket 02 selesai sebagai kontrak offline; adapter HTTP, pembayaran QRIS hasil
  Atlas, dan pengamatan waktu operasional tetap tiket 10. Belum adanya capture
  tambahan/rotasi/error lain bukan syarat untuk mulai tiket tersebut; akses live
  yang benar-benar diperlukan dan hasil uji nyata tetap dilaporkan apa adanya.
