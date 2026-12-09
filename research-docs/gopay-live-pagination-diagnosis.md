# Diagnosis live pagination GoPay, 2026-12-09

## Izin, batas, dan metode

Pemilik secara eksplisit mengizinkan pemakaian satu koneksi GoPay di database
development lokal, pembuatan pembayaran Atlas lokal, dan debugging worker.
Tidak mengakses deployment produksi. Stack lokal awalnya berhenti; hanya
PostgreSQL dari `compose.yaml --env-file .env.local` yang dihidupkan. Volume
database lama dipertahankan. Tidak menjalankan service worker/background loop.

Probe Go sementara memakai `merchant.OpenProviderToken`, `providersession.Decode`,
adapter HTTP GoPay, dan `provider.Search` asli. Sesi dibuka dalam memori proses
container one-off yang mewarisi environment worker; tidak dicetak/dipersistenkan.
Transport pengamat hanya mencetak tipe field, hitungan, metadata pagination, dan
label ordinal sintetis untuk membandingkan identitas di dalam satu run. Tidak
menyimpan body mentah, token, header, ID transaksi, waktu transaksi aktual,
nominal, nomor telepon, QRIS, atau identitas merchant/account.

Total **26 GET feed terautentikasi**: reproduksi 2, probe offset awal 7,
probe jendela 6, worker 1, probe offset rentang luas 6, probe format waktu 4.
Tidak melakukan login, OTP, refresh, transfer, pembayaran QRIS, atau webhook.
Seluruh respons feed adalah HTTP 200; tiap proses dibatasi jumlah request dan
timeout. Kode probe tanpa credential disimpan di
`/tmp/opencode/gopay-live-debug/main.go`, di luar Git, dan binary di
`/tmp/opencode/gopay-local-probe`. Tidak ditambahkan sebagai CLI operasional.

## Feedback loop dan reproduksi

Perintah yang telah dijalankan:

```sh
docker compose --env-file .env.local run --rm --no-deps -T \
  -v /tmp/opencode/gopay-local-probe:/probe:ro --entrypoint /probe worker
```

Hasil ringkas tersanitasi:

```text
requested_from=0 size=100 response_total=1 records=5 valid_ids=5 new_ids=5
requested_from=5 size=100 response_total=1 records=1 valid_ids=1 new_ids=0
failure=incomplete reason=search_no_progress candidate_count=0
REPRODUCED: feed search incomplete (exit 1)
```

Ini melalui kode Search/adapter asli, bukan hasil normalisasi yang direka.
Record halaman lanjutan memiliki ID valid tetapi sudah muncul sebelumnya.

## Probe yang membedakan hipotesis

Hipotesis awal: (1) offset berbasis 1, (2) nomor halaman/semantik langkah lain,
(3) feed berubah selama scan. Probe pertama pada rentang sempit menemukan
offset 1,2,3,5,6 semuanya mengembalikan satu record yang sama. Hipotesis offset
berbasis 1 ditolak. Pengulangan request menghasilkan urutan identitas sama.

Probe terkontrol dengan scope/window tetap dan rentang tujuh hari:

| Request from | size | Respons from/size/total | Label record sintetis |
|---|---|---|---|
| 0 | 2 | 0 / 2 / 6 | A,B |
| 2 | 2 | 2 / 2 / 6 | C,D |
| 4 | 2 | 4 / 2 / 6 | E,F |
| 6 | 2 | 6 / 2 / 6 | A,B |
| 100 | 2 | 100 / 2 / 6 | A,B |
| 0 ulang | 2 | 0 / 2 / 6 | A,B |

Semua enam record sesuai merchant dan jendela request. **Offset normal bergerak
sebagai offset record, tetapi request melewati akhir kembali ke record awal,
bukan menjamin array kosong.** Hanya perilaku yang diamati pada akun/rentang ini;
tidak menyatakan implementasi internal backend atau kontrak semua akun.

### Filter waktu dan `total`

- Rentang sempit: `from=0,size=100,total=1` berisi lima record; satu di dalam
  jendela dan empat lebih lama dari start. Pengulangan memberi pola yang sama.
- Rentang sempit yang sama, offset 100: satu record, semuanya di dalam window.
- Rentang future tanpa transaksi, offset 0 dan 100: `total=0,transactions: []`.
- Rentang luas: total 6 dan enam identitas berbeda di tiga halaman ukuran 2.
- Mengubah timestamp request dari RFC3339 detik (`...ssZ`) ke bentuk milidetik
  (`...ss.000Z`) dengan instant yang sama tidak mengubah pola lima/satu record.

**Data ini mendukung `total` sebagai jumlah record yang cocok filter, bukan page
count.** Tidak membuktikan bahwa body transaksi selalu konsisten dengan count;
justru respons awal sempit menunjukkan ketidaksesuaian. Jangan kembali memakai
`offset + len(transactions) == total` secara mentah. Filter lokal per pembayaran
tetap wajib, tidak boleh menganggap filter API sempurna. Penyebab internal
ketidaksesuaian (cache/fallback/backend lain) belum dibuktikan.

### Bentuk data yang benar-benar ditemukan

Field `id`, `order_id`, `merchant_id`, `currency`, `transaction_status`,
`payment_type`, `transaction_time`, `settlement_time`, `transaction_source`
bertipe string. `gross_amount`/`real_gross_amount` berupa angka. Seluruh
`gross_amount` yang diamati integer habis dibagi 100; ini memeriksa bentuk,
bukan pembuktian independen skala rupiah. Status/method yang teramati
`settlement`/`qris`. `transaction_time` dapat diparse RFC3339Nano. Tidak
menyertakan nilai/waktu/nominal asli. `store_id` dan `store_name` tidak ada pada
record yang diamati. Hasil ini tidak menjamin semua transaksi masa depan sama.

## Sumber primer portal publik

Membaca aset publik sebagai teks, tanpa eksekusi JavaScript atau login portal:

- `https://portal.gofoodmerchant.co.id/micro-app/transactions/remoteEntry.js`,
  SHA-256 `b75a17fe08c5e4b15d096f587a3175528097886a2d315b8fab42244b76f247db`.
- `https://portal.gofoodmerchant.co.id/micro-app/transactions/static/js/async/2363.aecaee4b.js`,
  SHA-256 `c2232829d8c55a505aaefa362586b02ab195fb4cbf3ab6574d6f2c6609d5ccbc`.

Module `69795` menggunakan endpoint yang sama, `from:20*(page-1),size:20`,
`start_time/end_time`, memetakan `transactions`, dan menghitung
`Math.ceil(response.total/20)` sebagai jumlah halaman. Jadi **portal resmi
memperlakukan `total` sebagai jumlah record**, bukan jumlah halaman. Ini bukti
implementasi frontend publik, bukan dokumentasi jaminan konsistensi backend.

## Worker lokal dan efek database

Membuat satu pembayaran uji Atlas melalui service creation asli, deskripsi
`Authorized local GoPay pagination diagnostic; do not pay`, nominal uji Rp137,
tanpa webhook pada merchant yang dipilih. Sesi lokal sementara dibuat hanya
untuk authenticate/revalidate service dan langsung dicabut sesudah probe.
Tidak mengganti password, membuat API key, atau mengubah konfigurasi merchant.

`worker.Poll` asli dijalankan sekali. Window pembayaran baru tidak memiliki
transaksi provider: mendapat `from=0,size=100,total=0,transactions: []`, berhasil
menyelesaikan scan, pembayaran tetap `pending`, koneksi tidak mengalami feed
failure. Pembayaran dibiarkan kedaluwarsa menurut deadline normal; tidak dihapus
atau dipaksa sukses/expired. Worker terus-menerus tidak dihidupkan.

Ledger tetap 3 posting dan konsumsi provider tetap 2 sebelum/sesudah probe
worker. Dua pemeriksaan sesudahnya menemukan saldo agregat dan jumlah ledger
sama-sama 900. Tidak ada settlement/biaya baru. Dua pembayaran sukses historis
tidak diubah. PostgreSQL lokal dibiarkan
hidup untuk pemeriksaan pemilik.

## Kesimpulan dan perubahan berikutnya

1. `search_no_progress` nyata: request setelah akhir dapat kembali mengembalikan
   record lama. Menunggu hanya `[]`/null tidak cocok sebagai satu-satunya akhir
   scan pada akun ini. Pengaman sekarang tepat menolak hasil parsial.
2. Belum mengubah algoritma runtime, menandai duplikat sebagai sukses, atau
   menghapus pengaman. Keputusan akhir perlu memperbarui kontrak operasional
   sebelumnya berdasarkan bukti ini: pertimbangkan short-page seperti referensi,
   dan/atau kelengkapan terhadap total **record terfilter** yang tervalidasi,
   termasuk kasus tepat kelipatan ukuran halaman. Keduanya memerlukan tes
   jendela/scope dan ketidakkonsistenan provider, bukan hanya menghitung array.
3. Tambahkan metadata aman pada log search-level (offset, record/new/invalid ID
   counts) agar masalah berikutnya tidak memerlukan probe khusus. Saat ini
   log feed-level lebih lengkap daripada log search-level.
4. Kasus wraparound dikunci sebagai replay **sintetis**, tanpa data asli, di
   `internal/provider/gopay/pagination_test.go`. Kasus enam record menggunakan
   metadata size 100 agar melewati adapter produksi berukuran tetap; ini
   memodelkan urutan batch, bukan mengeklaim capture wire size 100 tersebut.

Tidak ada klaim settlement live sukses dari pengujian diagnosis ini. Implementasi
lanjutan dan verifikasi dijelaskan di bawah; deployment tetap oleh pemilik.

## Implementasi koreksi setelah persetujuan pemilik

Pemilik kemudian menyetujui solusi total terfilter dan meminta implementasi,
tes, commit, serta push. Kontrak aktif diperbarui: adapter mewajibkan total
integer 0–10.000; Search menghitung `(merchant_id,id)` unik dalam window wire
yang tetap dan selesai saat count sama dengan total. Record lama/di luar scope
tidak dihitung, tetapi tetap melewati validasi sebelum kelengkapan dinyatakan.
Semua status, metode, nominal, dan outlet dalam scope merchant ikut count;
filter outlet/uang/finalitas tetap di settlement. Metadata total opsional di
port Page mempertahankan kontrak adapter sintetis, sedangkan HTTP GoPay asli
selalu menyediakannya. Tidak ada migrasi/rotasi sesi/kunci.

Log search-level kini memiliki status HTTP, page number, offset, jumlah record,
ID baru/invalid, covered count, serta total awal/respons terbaru. Seluruhnya
hitungan/label tetap, tanpa identitas atau isi record.

### Verifikasi live kode koreksi

Probe read-only baru memakai Search/adapter produksi yang telah dikoreksi dan
sesi lokal yang sama, dengan cap request dan tanpa menyimpan raw response.
**Dua GET feed tambahan**, tanpa login/refresh/OTP:

```text
window=original-failing-window complete=true failure= returned_records=5 requests=1
window=wide-window complete=true failure= returned_records=6 requests=1
```

Window pertama memakai rentang yang mereproduksi kegagalan pada diagnosis:
total 1 dengan lima record termasuk record lama. Kini selesai tanpa request
wraparound. Window luas tujuh hari juga lengkap. Tidak menjalankan settlement
dengan timestamp palsu atau membuat transfer nyata untuk memaksakan hasil.

Pembayaran uji diagnosis telah melewati deadline sebenarnya saat implementasi.
Diproses melalui `payment.AdvanceDeadlines` dengan jam sistem aktual (bukan SQL
paksa status atau clock masa depan), hasil `expired`; ledger masih 3 posting dan
konsumsi provider masih 2. Tidak ada fee baru atau request provider saat cleanup.
Source CLI sementara dihapus dari working tree; binary di `/tmp/opencode/`
bukan bagian release. PostgreSQL lokal tetap hidup.

### Regresi sintetis

- `coverage_test.go`: pola lima record/total satu, enam record berhalaman,
  tepat halaman penuh, overlap dan duplikat sekali hitung, total 0/[]/null,
  scope merchant vs outlet, semua status/metode/nominal, presisi request detik,
  batas window, konflik ID, invalid ID/merchant/waktu, count/total inkonsisten,
  serta log aman dan hasil parsial yang tidak boleh keluar.
- `pagination_test.go`: halaman lanjutan field hilang, JSON rusak, salah tipe,
  HTTP 503, total invalid/hilang, serta batas 100 halaman.
- `feed_coverage_test.go`: kontrak metadata adapter dan batas record/window.
- `TestGoPayFeedPaginationSettlesOnlyAfterFilteredCoverage`: halaman kedua
  kosong/null/503 menahan settlement; retry dengan count lengkap memposting
  konsumsi dan biaya sekali saja.
- `TestGoPayFeedObservedCoverageStopsBeforeWraparoundAndSettlesOnce`: respons
  awal dengan record lama/total satu dan halaman penuh 100 record selesai dalam
  satu request; settlement tepat sekali tanpa polling koneksi idle.

Tes baru sebelum koreksi gagal pada kode lama (21 kasus termasuk suite/subtest);
sesudah koreksi `go test -race ./internal/... -count=1` lulus 144 tes. Suite
HTTP/PostgreSQL diagnostik, sesi, koneksi bersama Atlas, settlement, dan
notifikasi juga lulus dengan race detector. Dua tes browser, typecheck/build,
`go vet`, lima tes Node, dan pemeriksaan whitespace lulus; rinciannya pada
runbook diagnostik.
