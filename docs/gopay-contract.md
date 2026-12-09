# Kontrak offline GoPay

**Pemilik melaporkan login dan transaksi GoPay berhasil pada 2026-12-08.**
Pemulihan otomatis setelah logout sebenarnya belum diverifikasi live; fixture
di bawah tidak mengesahkan semua perilaku provider. GoPay satu-satunya provider
aktif (ADR 0004). Dasar wire adalah MerchantID
`1fa55b3e1024861ef74968f9cdb1bb1bfb899fea`, terutama
`src/api/transactionClient.ts`, `src/api/authClient.ts`, `src/core/constants.ts`.
[Perbandingan sumber](../research-docs/provider-reference-comparison.md) mencatat
provenance/lisensi dan perbedaan dengan YURIPAY. Implementasi independen, bukan
menjalankan modul sesi obfuscated YURIPAY.

Diagnosis sebelumnya pada 2026-12-08: pemilik belum menerima SMS dari Atlas, tetapi nomor yang sama
berhasil login portal GoFood Merchant dengan OTP SMS. Inspeksi [aset publik](../research-docs/gofood-otp-public-assets.md)
menemukan payload phone login sama; tidak ditemukan tahap request SMS terpisah
pada jalur yang dibaca. Tag build diperbarui ke `platform-v3.131.0-93e290ae`
(sebelumnya `v3.109.0`); auth menambahkan Origin/Referer portal dan Accept-Language
`id` sesuai konteks source YURIPAY, tanpa browser cookie/fingerprint/CAPTCHA
bypass. Penyebab delivery sebelumnya belum dipastikan; laporan keberhasilan
pemilik setelah perubahan tidak membuktikan kausalitas header tersebut.

## Login nomor dan OTP

Alur utama mengikuti `src/api/authClient.ts`, `src/api/merchantClient.ts` dan
`src/providers/gopay/gopayProvider.ts` pada commit terpin yang sama:

1. POST `https://api.gobiz.co.id/goid/login/request`: `client_id=go-biz-web-new`,
   `phone_number` subscriber, `country_code="62"`, `Authorization: Bearer`.
   Wajib `success=true`, `data.otp_token` (atau alias `data.token`) tidak kosong.
2. POST `/goid/token`: `grant_type=otp`, `data.otp` dan `data.otp_token` bersarang.
   Wajib pasangan access/refresh token; expiry hanya dari `expires_in` valid.
3. GET `/v1/users/me` memakai access token untuk `user.id` utuh; bukan menganggap
   `user.merchant_id` sebagai pilihan otomatis.
4. POST `/v1/merchants/search`: `from`, `size=100`, `_source` dibatasi
   `id/merchant_name/outlet_name`. Wajib `total` integer 0–10.000 dan `hits` array;
   lanjut offset hingga jumlah sama total, total tidak berubah, tanpa ID duplikat.
   Field lain termasuk bank account/server key/profile pribadi tidak dipersist.
5. Pilih ID merchant/outlet dari daftar eksplisit; tidak ada koneksi sebelum itu.
   `pop_id` bukan `store_id` feed. Tidak ada auto-selection/outlet fallback.

`X-Uniqueid` yang sama dipakai lintas OTP/discovery/refresh/feed. Challenge GoID
disimpan hanya di auth attempt terenkripsi, dibersihkan setelah selesai/TTL;
OTP tidak dipersist. Respons OTP request bukan bukti pesan benar-benar diterima.
Hasil exchange ambigu atau discovery gagal setelah exchange mengakhiri percobaan
sebagai `recovery_required`, bukan mengirim OTP ulang atau menganggap logout.
Marker persisten juga mencegah replay setelah crash. Import sesi backend tetap
tersedia untuk sesi terdahulu, tetapi tidak dipakai form login utama.

## Feed dan refresh

Feed HTTP GET `https://api.gojekapi.com/merchant-analytics/v2/merchants/transactions`:
Bearer access token, static merchant headers; `merchant_ids`, `start_time`,
`end_time`, `from`, `size=100`. `X-AppVersion` mengikuti build publik teramati di atas; `X-Uniqueid` memakai identitas perangkat
impor atau UUID baru yang disimpan dalam sesi (bukan fingerprint bersama).
Redirect ditolak. Respons wajib menyatakan `from`, `size`, `total`, dan
`transactions`; offset tepat, ukuran halaman tetap 100, total integer 0–10.000.
**`total` adalah jumlah record yang sesuai merchant dan rentang waktu request**,
bukan jumlah halaman atau panjang array mentah. Dasar: [probe live berizin dan
kode portal publik](../research-docs/gopay-live-pagination-diagnosis.md).
Respons awal dapat menyertakan record lama di luar filter; offset setelah akhir
dapat kembali ke record awal. Karena itu kebijakan sebelumnya menunggu hanya
`[]`/null diganti dengan kelengkapan terhadap total terfilter:

- Scope dan start/end tidak berubah; offset maju sebesar panjang array mentah.
- Deduplikasi `(merchant_id,id)`; semua status, metode, nominal, dan outlet ikut
  dihitung bila merchant/waktunya sesuai. Filter outlet bukan parameter request
  feed, sehingga tidak mempersempit count; tetap wajib untuk settlement.
- Count memakai batas start/end inklusif, presisi detik seperti request wire.
  Expiry pembayaran tetap eksklusif di worker; toleransi request ±1 detik tidak
  memperpanjang waktu pembayaran.
- Selesai saat jumlah identitas unik terfilter **sama dengan total**; tidak perlu
  request berikutnya meski halaman penuh. Halaman pendek bukan terminal sendiri.
- Total berubah, count melebihi total, identitas/merchant/waktu invalid, atau
  data identitas yang sama berubah membuat seluruh scan gagal tertutup. Uang,
  status dan metode invalid tidak menjadi sukses, tetapi tidak diabaikan saat
  menghitung kelengkapan bila identitas/scope/waktu bisa divalidasi.
- `transactions: []` atau null eksplisit dibaca sebagai halaman tanpa record;
  hanya boleh lengkap jika total sudah terpenuhi (termasuk scan awal total 0).
  Field hilang, tipe lain, JSON rusak, dan HTTP error tetap gagal dan dilog.

Pencarian maksimal 100 halaman/10.000 record dengan budget waktu worker yang sama.
Halaman lanjutan tanpa identitas record baru ditolak walau offset maju. Batas kerja,
format tak lengkap, dan kegagalan halaman lanjutan membatalkan seluruh pencarian;
tidak ada matching kandidat parsial. Kegagalan dicatat dengan alasan, HTTP status,
dan offset melalui [log aman](gopay-diagnostics.md). Perubahan kelengkapan ini
tidak melonggarkan validasi uang/waktu/status/scope untuk settlement. Bukti live
terbatas satu akun, bukan jaminan konsistensi API privat untuk semua akun.

| Field | Aturan Atlas |
| --- | --- |
| id | String utuh, tidak kosong; leading zero/angka panjang tidak dibulatkan. |
| gross_amount | Integer JSON **minor units**, positif dan habis dibagi 100; tidak menerima string/float/exponent/net amount fallback. |
| currency | Wajib `IDR`; tidak mengarang currency yang tidak ada. |
| transaction_status | Hanya `settlement` (case-insensitive) boleh sukses; capture/unknown tidak. |
| payment_type | Hanya `qris`; tidak menyamakan seluruh pembayaran GoPay dengan QRIS. |
| merchant_id / store_id | Cocok scope yang dipilih; store wajib cocok bila diisi. |
| transaction_time | RFC 3339 berzona; invalid tidak menerima waktu sekarang/default. Hipotesis waktu diterima provider, perlu validasi live. |

401 diklasifikasikan sebagai penolakan akses; timeout/408/429/5xx sementara;
status/format lain gagal tertutup. Refresh POST `https://api.gobiz.co.id/goid/token`
memakai `client_id=go-biz-web-new`, `grant_type=refresh_token`,
`data.refresh_token` bersarang dan header `Authorization: Bearer`. Simpan refresh
token baru bila diberikan; jangan bergantung pada access token kedaluwarsa.
Expiry hanya dari `expires_in` yang valid, tidak ditebak.

Host GoBiz/source tidak membuktikan akun target kompatibel. Jika GoPay Merchant
memakai wire berbeda, perbarui fixture/provenance/adapter setelah bukti berwenang,
bukan melonggarkan status, uang, scope atau terminal pagination. Pengujian live
awal dibatasi satu outlet dan tidak menyertifikasi semua account/channel.

Jalankan `go test -race ./internal/provider/gopay ./internal/providersession` dan
tes database `TestProviderSession` sebelum [runbook live](provider-sessions.md).
