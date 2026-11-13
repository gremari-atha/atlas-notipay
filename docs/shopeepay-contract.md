# ShopeePay: kontrak investigasi dan blocker verifikasi

**Status: bukti parsial; masih BLOCKED untuk pembayaran nyata.** Diperbarui 2026-11-13 untuk
[tiket 02](../.scratch/atlas-notipay/issues/02-bukti-kontrak-shopeepay.md).
Pemilik akun telah memberikan hasil uji manual berwenang di
[`research-docs/uji-manual-api-shopeepay.md`](../research-docs/uji-manual-api-shopeepay.md):
request halaman 1/2, body respons halaman 1, dan respons token invalid HTTP 200.
Token diganti placeholder oleh pemilik; berkas dinyatakan tidak sensitif dan
dipertahankan tanpa perubahan. Tanggal/jam capture, receipt pembayaran, respons
halaman 2/terminal, dan pengamatan rotasi belum disertakan. Tanggal di atas adalah
tanggal pencatatan, bukan timestamp capture. Agen hanya menjalankan replay
offline, **tidak** melakukan HTTP ke Shopee. Tes lulus tidak membuktikan seluruh
semantik pembayaran.

## Verifikasi mandiri

```sh
make test-provider
go test ./internal/shopeepaycontract -run TestAmountRulesNeverGuessSeparatorsOrJSONTypes -v -count=1
make check
```

Hanya perlu Go untuk pemeriksaan fixture; `make check` juga memerlukan dependency
frontend yang sudah terpasang. Tidak perlu token, database, source gateway,
browser automation, atau menjalankan JavaScript/binary pihak ketiga.
`make test` tetap menjalankan suite aplikasi lengkap, termasuk fixture ini.

## Register provenance

| Bukti | Klasifikasi | Yang dapat disimpulkan |
| --- | --- | --- |
| [Riset lokal](../research-docs/shopeepay-merchant-transaction.md), terutama §2, §4, §7 | Analisis implementasi pihak ketiga; contoh dokumentasi ilustratif | Nama field dan hipotesis parser yang perlu diperiksa, bukan kontrak provider |
| [README upstream pada commit `4fbcbd0ad380cc232890e563bcabfec0ad313faa`](https://github.com/ahmadzakiyox/shoppepay-api-gateway/blob/4fbcbd0ad380cc232890e563bcabfec0ad313faa/README.md), diakses 2026-11-13 | Dokumentasi gateway tidak resmi, bukan dokumentasi Shopee atau capture | Menyebut token dari request portal dan kode `200020`; tidak membuktikan scope token, identitas akun, atau pola error provider |
| [`documentation-list.json`](../internal/shopeepaycontract/testdata/documentation-list.json) | `documentation`: disalin dari contoh ilustratif §2 riset lokal; hanya whitespace JSON disusun ulang | Memiliki `next_position` nonkosong. Tidak membuktikan transaksi, nominal bruto, atau waktu bayar |
| [`synthetic-list.json`](../internal/shopeepaycontract/testdata/synthetic-list.json) | `synthetic`: dibuat pada tiket ini | ID panjang/leading zero; nominal individual 15000 berbeda dari agregat 14900; **bukan** bukti MDR/nominal neto Shopee |
| `amount-cases.json`, `status-cases.json`, `time-cases.json`, `replay-cases.json` di direktori yang sama | `synthetic`: tiap berkas mencantumkan asal hipotesis; expected value berupa contoh aritmetika/aturan spec | Pemeriksaan executable perilaku parser dan replay, bukan hasil observasi eksternal |
| Berkas uji manual pemilik, blok JSON 2 (respons list halaman 1) | `authorized_capture`, dilaporkan pemilik akun real yang berwenang; token request placeholder | 30 record, amount string bertitik, status numerik 3, ID transaksi string, `merchantId`/`storeId` numerik, cursor nonkosong. Makna bruto/waktu/status belum dibandingkan receipt |
| Berkas uji manual pemilik, blok JSON 4 (token invalid) | `authorized_capture`, HTTP 200 dinyatakan eksplisit oleh pemilik | Integer `code=200020` dengan `msg="invalid token, err "` merupakan pola penolakan token yang sekarang diamati, bukan lagi sekadar klaim gateway |

SHA-256 byte fixture tersanitasi (bukan sertifikat keaslian provider):

```text
1346e66c2ca0da1a4ed317196f25a4231fc81bb890698553fe8593cf085df4e1  documentation-list.json
6ffdcf8ba4d3d45e87e479ef27ef8eab021c8443e683f6a68838c6ff7597d58f  synthetic-list.json
98ebc2649a054bf80245ee4890ed46e70e5069b550bf856927e871d02ba2b47e  uji-manual-api-shopeepay.md
db97994e7f0710353063abab5e0700064de32029eba96ff604117517cba80cfa  blok JSON 2 (tanpa fence/newline luar)
f4af23cae8f2fd6fb93c06c3eb25f96ae9af37ea615b49b0168925e167fb0b72  blok JSON 4 (tanpa fence/newline luar)
```

Tes provenance mencoba ketiga label, termasuk `authorized_capture`, menggunakan
body **sintetis** untuk membuktikan label saja tidak memverifikasi semantik.
Terpisah dari itu, `manual_capture_test.go` membaca blok respons berwenang
langsung dari berkas pemilik, memeriksa hash, lalu menjalankan parser yang sama.
Tidak ada halaman akhir rekaan atau modifikasi cursor capture. HTTP status
respons list tidak dicantumkan di laporan; wrapper replay memakai 200 sebagai
asumsi transport untuk inspeksi body, bukan capture header. Status 200 error
token memang dinyatakan eksplisit. Contoh shell pada laporan tidak dijalankan.
Commit asli dari `server.readable.js` pada riset lokal tidak diketahui; commit README upstream di
atas tidak diklaim sebagai sumber rekonstruksi tersebut. Klaim testing pada
`research-docs/README.md` tidak disertai artefak yang dapat diperiksa ulang;
spesifikasi kanonis §17 tetap menjadi acuan.

## Kontrak request yang disepakati dari uji manual

Untuk adapter HTTP pada tiket 10 (belum menjadi client jaringan pada tiket 02):

- POST `https://shopeepay.shopee.co.id/merchant/v1/partner-web/get-transaction-list`.
- `data.metadata`: token koneksi saat ini, `language="id"`, `timezone="Asia/Jakarta"`.
- `pageSize=30`. Tidak menggunakan 100 dari implementasi pihak ketiga.
- `filter.paymentMethodList=[80058001]` untuk QRIS saja dan
  `filter.transactionTypeList=[1]` untuk pembayaran masuk, sesuai penjelasan
  pemilik. Pertahankan keduanya di setiap halaman. Adapter nyata juga harus
  memeriksa field channel/jenis pada record sebelum menggunakannya sebagai bukti.
- `filter.serviceList=[1,3]` dipertahankan sesuai request portal yang dilaporkan;
  arti tiap kode belum diketahui, jangan memberi nama semantik rekaan.
- `startTime`/`endTime` adalah rentang waktu epoch detik yang sama selama satu
  pencarian. Inklusivitas batas filter server belum diuji; pencocokan waktu
  setengah-terbuka Atlas tetap diperiksa sendiri, dengan overlap pencarian.
- `sorter={"field":"createTime","order":"descend"}`.
- `next_position=""` pada awal; gunakan cursor respons sebagai nilai request
  berikutnya. Tidak ada page number/lompat ke halaman tertentu.
- Tidak mengirim filter outlet ke provider: ambil seluruh outlet pada koneksi,
  lalu filter **persamaan tepat** `storeName` di Atlas. `storeId` yang tersedia
  disimpan sebagai observasi, bukan mengganti input filter nama pengguna.
- Header wajib pada kontrak client: `Content-Type: application/json`,
  `Origin: https://partner.shopee.co.id`, `Referer: https://partner.shopee.co.id/`,
  `User-Agent` desktop seperti contoh manual, dan `X-Timestamp-Ms` epoch
  milidetik saat request. Tidak perlu rotasi User-Agent acak. Laporan ini
  membuktikan request dengan header tersebut bekerja, bukan bahwa masing-masing
  header telah diuji satu per satu sebagai syarat server.
- Jalur normal **list-only**: ID untuk deduplikasi sudah tersedia. Jangan
  memanggil detail untuk issuer/dekorasi. Detail hanya dipertimbangkan bila bukti
  menunjukkan field wajib (misalnya makna waktu) memang tidak tersedia dari list;
  keberadaan ID saja tidak membuktikan semantik waktu/nominal.

Kode HTTP **dan** `code` aplikasi harus diperiksa. HTTP 200 bukan otomatis sukses;
`code=0` baru memungkinkan parsing data. Mengabaikan status HTTP sepenuhnya juga
tidak benar: timeout, 429, dan 5xx tetap gangguan, bukan token invalid.

## Interface data ternormalisasi sementara

Implementasi offline terisolasi di
[`internal/shopeepaycontract`](../internal/shopeepaycontract/contract.go):

```go
func Replay(pages []Page, rules Rules, namespace string) Report
func InspectPage(page Page, rules Rules, namespace string) PageObservation
```

`Page` membawa status HTTP, cursor request tersanitasi, body respons, provenance,
atau penanda kegagalan transport. Tidak ada parameter token atau implementasi
client jaringan. `Rules` adalah **hipotesis eksplisit**, bukan konfigurasi
produksi terverifikasi. `Report.Hypotheses` menyimpan aturan pada hasil lengkap.
`InspectPage` memberi observasi satu halaman dan cursor tanpa klaim kelengkapan
pencarian; gunakan untuk memeriksa capture halaman 1 yang belum mempunyai
lanjutan. `Failure` harus kosong sebelum cursor/observasi dibaca. Hanya `Replay`
memeriksa seluruh rangkaian halaman sebelum mengembalikan hasil pencarian.

| Data | Representasi dan batasan |
| --- | --- |
| Sumber/namespace | `Source{Provider, Namespace, IdentityVerified, MerchantID}`; provider `shopeepay`, namespace logis dari pemanggil; `merchantId` numerik disimpan sebagai string tepat; `IdentityVerified` selalu false |
| Identitas transaksi | `ID` string asli dan `RawID` JSON; `DisplayID` terpisah, bukan fallback. Angka/null/ID kosong tidak dijadikan ID valid; leading zero dan presisi string dipertahankan |
| Nominal | `Amount{Raw, Rupiah *int64, Currency, Basis}`; IDR adalah hipotesis produk, `Basis=unknown`; nilai invalid/ambigu menghasilkan nil, bukan nol atau tebakan |
| Status | `Status{Raw, Value}`; pemetaan contoh numerik 1 pending, 2 failed, 3 success, 4 refunded, 5 expired; tipe lain/kode baru unknown. Kode 3 hadir pada capture, tetapi hubungan kode dengan keadaan bayar belum dibandingkan bukti Pembayar/portal; enum lain tetap hanya contoh |
| Waktu | `Timestamp{Raw, Field, Instant, Unit, Precision, Meaning}`; field `createTime`, instant UTC nullable, unit eksplisit seconds/milliseconds, precision representasi 1s/1ms, `Meaning=unknown` |
| Outlet | `Outlet{ID, Name}`; `storeId` numerik disimpan sebagai string tepat, `storeName` jika string tersedia; tidak menganggap ID/nama unik/stabil. ID merchant/outlet tidak dikonversi melalui float64 maupun int64 |
| Provenance | `Evidence{Kind, Reference, BodySHA256}`; kind wajib synthetic/documentation/authorized_capture, referensi wajib; hash dihitung ulang dari body, tidak mempercayai hash input |
| Ketidakpastian | `Blockers`: selalu contract_unverified, source_identity_unverified, amount_basis_unknown, time_meaning_unknown; tambahan id_invalid, amount_invalid, status_not_success, time_invalid sesuai hasil |

Tidak ada hasil dari tool ini yang layak menyelesaikan pembayaran nyata.
Label `success` saja, `Report.Complete`, label capture, maupun parsing instant
tidak boleh melewati `Blockers`. API/worker aplikasi tidak mengimpor tool ini.
Pada tiket 09, adapter uji dapat memakai bentuk data yang sama dengan sumber
secara eksplisit terkontrol. Tiket 10 harus membangun adapter HTTP dengan aturan
dan provenance yang dibuktikan, bukan sekadar menghapus blocker tool ini.

### Nominal dan timestamp

- Tidak ada auto-detect separator/tipe. `AmountType` harus string atau number.
  `integer` hanya menerima digit desimal kanonis tanpa leading zero; nilai harus
  positif dan muat int64. Tidak ada jalur floating-point.
- `decimal-dot-2` menerima tepat akhiran `.00`, sehingga `15000.00` menjadi 15000,
  **bukan** 1500000. Pecahan rupiah ditolak, bukan dibulatkan.
- `grouped-dot`/`grouped-comma` hanya untuk string, kelompok ribuan tepat tiga
  digit. `15.000`/`15,000` ditolak oleh aturan integer; hanya aturan grouping
  eksplisit yang dapat menafsirkannya sebagai 15000. Format campuran ditolak.
  String `"5.000"`, `"6.000"`, dan `"20.000"` kini teramati pada capture;
  aturan grouped-dot memetakan contoh pertama ke 5000. Makna bruto serta format
  nilai <1000, bukan kelipatan 1000, desimal/koma masih perlu pembanding.
- `totalNetSales` tidak digunakan sebagai nominal transaksi. Untuk membuktikan
  bruto perlu pembanding nominal yang benar-benar dibayar, biaya, dan penerimaan
  neto dari pengujian yang sama; sekarang `Basis` tetap unknown.
- Timestamp harus literal integer JSON nonnegatif dengan unit eksplisit dan
  instant yang dapat direpresentasikan RFC 3339 (1970–9999). Unit tidak ditebak
  dari besarnya angka; format string/pecahan/overflow ditolak. Batas ini adalah
  batas tool, bukan klaim rentang provider.
- Precision 1s/1ms hanya resolusi **representasi yang dihipotesiskan**; akurasi
  clock dan pembulatan provider belum diketahui. Tidak ada pengamatan waktu
  bayar, last-absent, atau first-visible. `createTime` tidak dinamai paid_at atau
  success_at. Uji setengah-terbuka expiry dan keterlambatan data nyata masih
  terblokir sampai makna timestamp diketahui.

### Namespace, rotasi, dan QRIS

`namespace` bukan token/hash token, nama outlet, atau klaim ID unik global.
Untuk replay, pakai identitas logis koneksi persisten; mengganti kredensial akun
yang sama tidak mengganti namespace. Key deduplikasi yang **dibutuhkan** adalah
tuple `(provider, namespace sumber terverifikasi, ID string)`; jangan konkatenasi
tanpa encoding batas yang jelas. Tool tidak mengonsumsi/deduplikasi transaksi.

`merchantId` dan `storeId` kini terlihat dalam respons, tetapi belum membuktikan
identitas akun permanen atau kestabilan lintas sesi. Belum diketahui apakah token
mencakup satu akun, beberapa outlet, atau izin tertentu; dan apakah ID
transaksi stabil lintas sesi/unik per akun. Dua koneksi logis dapat saja menunjuk
akun yang sama: namespace lokal saja belum mencegah pemakaian bukti berulang
lintas koneksi tersebut. Perlu bukti identitas akun dan aturan pengikatan sebelum
produksi. Token akun lain bukan rotasi akun yang sama. Outlet bernama sama bukan
bukti sumber sama; tanpa nama, filter outlet terisi tidak boleh lolos.

Tidak ada bukti keterkaitan QRIS dengan akun dari field ini. Nama outlet, token
yang bisa membaca daftar, CRC valid, dan payload yang valid bukan verifikasi
kepemilikan QRIS atau dukungan aplikasi Pembayar. Pembayaran QRIS hasil Atlas
dibuktikan pada tiket 10; provider mungkin memang tidak menyediakan bukti
pengikatan invoice/QRIS resmi.

### Pagination dan error: perilaku konservatif tool

- Hipotesis envelope: `code` integer 0, `data.list` array non-null, dan
  `data.next_position` string eksplisit. Terminal **hanya** string kosong.
  Hilang/null bukan bukti selesai. Ini belum kondisi selesai Shopee terbukti.
  Capture halaman 1 menunjukkan 30 record dengan cursor nonkosong dan total
  `"199"`; laporan memberi request halaman 2 dengan cursor yang sama, **bukan**
  respons halaman 2. Total/agregat bukan pengganti kelengkapan pagination.
- Halaman pendek, termasuk kosong, tetap diteruskan jika cursor ada. Urutan
  request harus mengikuti cursor; cursor berulang, halaman setelah terminal,
  atau sequence terpotong menghasilkan `incomplete`.
- Pada `Replay`, semua halaman harus selesai sebelum observasi dikembalikan. Kegagalan halaman
  akhir membuang hasil parsial, bukan menyatakan tidak ada pembayaran. Tool
  mempertahankan urutan/duplikasi record; pemilihan kandidat/deduplikasi bukan
  pekerjaan parser.
- JSON rusak/truncated, duplicate member (termasuk nama escaped yang sama), UTF-8
  rusak, list/record bukan struktur yang diharapkan menghasilkan `incomplete`.
  Nama field case-sensitive. Batas tool: 100 halaman, 1 MiB per body, nesting 64;
  melewati batas tidak dianggap pencarian selesai. Batas job/lease/retry nyata
  tetap pekerjaan worker tiket 09.
- Timeout/kegagalan transport, HTTP 408/429/5xx → `temporary` untuk retry/backoff.
  HTTP lain non-200 (termasuk 401/403) → `unclassified`. HTTP 200 dengan integer
  `code=200020` → `credential_rejected`, berdasarkan uji pemilik, tanpa bergantung
  isi `msg`. Kode aplikasi nonzero lain → unclassified; malformed → incomplete.
- Bukti baru menggantikan kesimpulan awal bahwa `200020` hanya klaim gateway.
  Hanya pola yang diamati tersebut dikenali; HTTP 401, pesan mengandung kata
  token, atau unknown/parsing error tidak cukup untuk memblokir kredensial.
  Diagnostik gagal hanya kode tetap, tidak menyalin `msg`, body, atau token.

## Sampel lanjutan yang dibutuhkan untuk membuka blocker

Pemilik akun/operator berwenang perlu menyediakan bundle capture **tersanitasi**
dengan catatan otorisasi, tanggal UTC, endpoint, HTTP status, rentang pencarian,
cursor request/response, versi portal bila tersedia, dan referensi skenario:

1. **Nominal/status:** pembayaran diketahui nominal brutonya, rincian biaya/neto
   yang tersedia, respons list (detail hanya bila diperlukan); nilai dengan separator,
   desimal, serta tipe JSON asli. Capture sukses, pending/gagal, refund/expired
   bila benar-benar dapat diamati secara sah. Kode lain tetap unknown; jangan
   membuat transaksi berbahaya hanya untuk melengkapi enum.
2. **Waktu:** waktu pembuatan permintaan, konfirmasi bayar dari Pembayar dan
   provider, zona/clock yang dipakai dan ketidakpastiannya, poll terakhir belum
   terlihat dan pertama terlihat, timestamp mentah sebelum/sesudah status sukses.
   Sertakan pembayaran sebelum/tepat/sesudah expiry Atlas dan keterlambatan data
   bila dapat diamati. Pisahkan kejadian bayar dari kejadian record muncul;
   first-visible hanya batas observasi, bukan waktu pasti provider menerbitkan.
3. **Identitas/scope/rotasi:** akun dan outlet beralias stabil, list/detail akun
   yang sama sebelum/sesudah rotasi sesi, ID transaksi yang sama, serta sampel
   akun/outlet berbeda yang memang dimiliki atau diizinkan. Catat apakah ID/nama
   outlet berubah; jangan menganggap tidak menemukan collision membuktikan
   keunikan global. Jelaskan apa yang provider tidak mengekspos.
4. **Pagination:** urutan seluruh halaman untuk rentang sama, parameter pageSize,
   halaman pendek yang masih memiliki cursor bila tersedia, terminal, dan poll
   berulang pada rentang overlap. Catat perubahan data ketika paging; tanpa
   jaminan snapshot, cursor selesai belum tentu membuktikan tidak ada record
   terlewat saat data bergerak. Sertakan respons truncated/tidak lengkap bila
   teramati; simulasi tetap berlabel synthetic.
5. **Autentikasi vs gangguan:** respons token akun sendiri yang diketahui sah,
   kedaluwarsa/dicabut, dan pemulihan sesudah rotasi; pola invalid token HTTP 200
   + code 200020 sudah diberikan, tidak perlu mengirim ulang sampel identik.
   Catat apakah token invalid karena diubah, kedaluwarsa, atau dicabut, serta
   simpan status HTTP + code beserta pengamatan yang membuktikan penyebab.
   429/5xx/timeout tidak disamakan
   dengan penolakan token. Tidak perlu brute-force kredensial atau memicu outage.
6. **QRIS:** referensi pengikatan akun/outlet dengan QRIS bila tersedia dari
   provider. Pengujian bayar QRIS hasil Atlas, aplikasi Pembayar, dan hasil
   settlement aplikasi tetap scope tiket 10.

Ketiadaan skenario tertentu boleh dicatat sebagai belum diketahui; jangan
menjanjikan bukti yang provider tidak menyediakan. Setiap promosi aturan ke
terverifikasi harus menunjuk capture + pembanding observasi independen dan
menambah expected result melalui seam replay, kemudian contract test HTTP
adapter nyata pada tiket 10. Tiket 09 tetap dapat berjalan dengan provider uji.

### Sanitasi tanpa mengubah hal yang diuji

- Jangan kirim token di chat, CLI argument, output tes, log, atau commit. Jangan
  menambahkan HAR/cURL request utuh: itu sering memuat metadata.token, cookies,
  Authorization, dan data pribadi. Tool ini hanya membaca respons tersanitasi.
  Contoh manual memakai `jq --arg token "$SHOPEE_TOKEN"`, yang menaruh token di
  argv proses; jangan mengeksekusi contoh itu lewat agen atau menjadikannya
  tooling pengumpulan otomatis. Tool kolektor kelak harus menerima rahasia tanpa
  argv/log. Source laporan hanya menyimpan placeholder dan tidak dijalankan tes.
- Siapkan salinan respons saja; hilangkan rahasia, identitas pribadi, nomor
  rekening/telepon, dan field lain yang tidak diperlukan. Review manual semua
  nested field termasuk pesan error sebelum menambah fixture ke Git. Parser
  ini **bukan sanitizer**; keluaran normalisasi masih memuat ID/nama/raw field
  sehingga tidak boleh dicetak dari input yang belum disanitasi.
- Untuk ID akun/outlet/transaksi dan cursor gunakan pemetaan pseudonim konsisten
  dalam satu bundle, menjaga tipe JSON, panjang, leading zero, serta hubungan
  persamaan/perbedaan antarhalaman/akun/rotasi. Numeric ID string tetap string.
  Nama outlet diganti konsisten, termasuk kasus dua outlet bernama sama.
- Jangan mengubah separator, digit nominal, status mentah, unit/presisi waktu,
  atau field yang sedang dibuktikan. Jika harus diubah demi privasi, catat
  transformasi dan keterbatasannya; artefak itu tidak lagi membuktikan nilai
  pembayaran asli. Pisahkan fixture turunan/sintetis dari capture.
- Catat metode sanitasi dan hash salinan tersanitasi; simpan sumber sensitif
  hanya dalam penyimpanan privat yang diizinkan, bukan repo/log. Respons mentah
  diagnostik aplikasi kelak beretensi 7 hari; bukti minimum pembayaran dan ID
  deduplikasi tidak ikut dihapus (spec §16). Jangan meluncurkan penyimpanan
  capture otomatis atau mengubah retensi lewat tool investigasi ini.
