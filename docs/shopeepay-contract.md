# ShopeePay: kontrak executable dan risiko integrasi

> **Arsip, 2026-12-08:** adapter/codec/probe yang disebut di bawah telah dihapus.
> Dokumen mempertahankan alasan dan batas bukti historis, bukan kontrak aktif.
> Keputusan terbaru: [GoPay saja](adr/0004-gopay-satu-satunya-provider.md).

**Perluasan 2026-12-05:** auth/cookie/SSO dan refresh HTTP kini dipisahkan dalam
`internal/providersession`; lihat [sesi provider](provider-sessions.md) dan
[ADR 0002](adr/0002-integrasi-qris-dan-sesi-multiprovider.md). Perubahan ini tidak
mengganti bukti feed/pagination di bawah. Filter ID merchant/store terpilih
ditambahkan pada pengenalan; token lama tetap mengikuti kontrak semula.
Login baru, risk-token/OTP delivery dan refresh belum diverifikasi live. Source
MerchantID mendokumentasikan token perangkat degraded yang dapat menekan OTP
diam-diam; Atlas menghentikan shape degraded yang diketahui, bukan mengklaim
OTP terkirim. Tidak ada blob telemetry bersama atau bypass risiko/CAPTCHA.

Diagnosis lokal berizin 2026-12-05: dua percobaan pemilik tersimpan sebagai
`awaiting_challenge` tanpa error, kanal 3. Pemeriksaan hanya metadata terpilih
menunjukkan token risk memakai pemisah `|` dengan panjang segmen
`24,76,16,2,1`, cocok pola degraded yang didokumentasikan MerchantID. Guard Atlas
sebelumnya hanya memisah `.` sehingga gagal menghentikan pola nyata tersebut.
Fixture mereproduksi request OTP yang semestinya dihentikan; guard kini mengenali
kedua pemisah. Ini memperbaiki klasifikasi, **bukan** menghasilkan konteks perangkat
sah atau membuktikan sebab internal penahanan OTP oleh Shopee. Tidak ada request
provider baru dari agen, pengiriman ulang OTP, atau perubahan data live saat diagnosis.

Pemilik kemudian mengizinkan tahap perangkat melalui browser sendiri (ADR 0003).
[Penghubung browser](shopee-device-bridge.md) kini meneruskan report sekali pakai
ke Atlas untuk alur HTTP yang sama; request lanjutan memakai UA browser pemilik.
Ini menutup ketiadaan handoff di UI, bukan bukti report diterima issuer atau OTP
terkirim. Cookie/IP/TLS dan binding perangkat provider masih ketidakpastian live.

**Status: kontrak offline tiket 02 selesai; implementasi lanjut dengan risiko diterima.** Diperbarui 2026-11-13 untuk
[tiket 02](../.scratch/atlas-notipay/issues/02-bukti-kontrak-shopeepay.md).
Pemilik akun telah memberikan hasil uji manual berwenang di
[`research-docs/uji-manual-api-shopeepay.md`](../research-docs/uji-manual-api-shopeepay.md):
request halaman 1/2, body respons halaman 1, dan respons token invalid HTTP 200.
Token diganti placeholder oleh pemilik; berkas dinyatakan tidak sensitif dan
dipertahankan tanpa perubahan. [Klarifikasi lanjutan pemilik](../research-docs/uji-manual-api-shopeepay-lanjutan.md)
mengonfirmasi nominal bruto, status 1/3/5, waktu transaksi diterima, serta body
terminal setelah halaman terakhir berisi data. Pemetaan semantik bersumber pada
pernyataan pemilik; jangan menyebutnya pengamatan live agen atau enum resmi.
Tanggal di atas adalah tanggal pencatatan, bukan timestamp capture. Agen hanya
menjalankan replay offline, **tidak** melakukan HTTP ke Shopee. Identitas sumber
permanen, pengamatan waktu kemunculan data, dan pembayaran QRIS hasil Atlas belum
dibuktikan. [Capture pagination berurutan](../research-docs/uji-manual-api-shopeepay-pagination.md)
menambahkan 10+10+4 record lalu terminal, dengan cursor identik yang dikonfirmasi
asli oleh pemilik. Sesuai [ADR 0001](adr/0001-shopeepay-http-dengan-bukti-terbatas.md),
HTTP langsung tetap dipakai berdasarkan uji terbatas; ketidakpastian provider
bukan gate tambahan tiket 02/awal implementasi. Adapter live dan QRIS tetap tiket 10.

**Pembaruan tiket 10:** adapter HTTP kini terpasang pada worker produksi, memakai
codec ketat bersama di `internal/shopeepaywire`; probe offline tetap terpisah dan
tidak memutus settlement. Status/deskripsi di bawah mencatat bukti saat tiket 02,
bukan klaim pembayaran live. Lihat [implementasi dan panduan uji manual](shopeepay-testing.md).

**Laporan live 2026-11-16:** pengguna melaporkan pembayaran QRIS Atlas berhasil
melalui dua bank/e-wallet (nama tidak disebutkan), referensi provider cocok di
portal, dana masuk, serta pengamatan waktu/finalitas dan deduplikasi yang sesuai.
Laporan naratif dan batas buktinya dicatat di [hasil uji manual](shopeepay-testing.md#hasil-live-yang-dilaporkan-pengguna--2026-11-16).
Konfirmasi lanjutan pengguna menyebut dua pembayaran sukses, dua gagal, dan tepat
dua potongan Kredit hanya untuk pembayaran sukses. Ini tidak mengubah provenance
capture tiket 02 atau mengklaim pengukuran latensi maupun keunikan ID global.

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
| Berkas uji manual pemilik, blok JSON 2 (respons list halaman 1) | `authorized_capture`, dilaporkan pemilik akun real yang berwenang; token request placeholder | 30 record, amount string bertitik, status numerik 3, ID transaksi string, `merchantId`/`storeId` numerik, cursor nonkosong |
| Berkas uji manual pemilik, blok JSON 4 (token invalid) | `authorized_capture`, HTTP 200 dinyatakan eksplisit oleh pemilik | Integer `code=200020` dengan `msg="invalid token, err "` merupakan pola penolakan token yang sekarang diamati, bukan lagi sekadar klaim gateway |
| Klarifikasi lanjutan, bagian Konfirmasi pemilik | Pernyataan pemilik akun berdasarkan pengamatan bisnisnya; bukan tambahan capture mentah | Amount bruto, 1 processing/3 success/5 failed, createTime waktu diterima; invalid token diuji memakai token salah, bukan expired. Riwayat token satu akun tidak membuktikan permanen di semua kondisi |
| Klarifikasi lanjutan, blok JSON 1 | `authorized_capture`, body terminal yang diberikan pemilik; tanggal/jam/status HTTP tidak disertakan | Tidak ada list/next_position; ada last_position dan tiga agregat string. Bukan bukti bahwa semua contoh berasal dari satu pencarian |
| Klarifikasi lanjutan, blok JSON 2 | `documentation`: disingkat pemilik dengan mengganti isi list menjadi kalimat | Menjelaskan adanya last_position dan next_position pada halaman lanjutan; **bukan** fixture record transaksi lengkap |
| Capture pagination berurutan, 4 pasang request/response | `authorized_capture`: pemilik menyalin Network portal saat klik Next; hanya token placeholder, cursor identik dikonfirmasi asli | 24 ID berbeda pada halaman 10+10+4 lalu terminal; pageSize sampel 10, bukan perubahan default 30. Tidak membuktikan pagination HTTP stateless atau snapshot konsisten |

SHA-256 byte fixture tersanitasi (bukan sertifikat keaslian provider):

```text
1346e66c2ca0da1a4ed317196f25a4231fc81bb890698553fe8593cf085df4e1  documentation-list.json
4e9d9d29d65da5e3cf4123f1a708a697808f37e0a3c770d2495b02744b9cf49c  synthetic-list.json
98ebc2649a054bf80245ee4890ed46e70e5069b550bf856927e871d02ba2b47e  uji-manual-api-shopeepay.md
db97994e7f0710353063abab5e0700064de32029eba96ff604117517cba80cfa  blok JSON 2 (tanpa fence/newline luar)
f4af23cae8f2fd6fb93c06c3eb25f96ae9af37ea615b49b0168925e167fb0b72  blok JSON 4 (tanpa fence/newline luar)
294b5c2f6ba16b05ba951d15853acdf4ca07c5ea95a2ecbd3b5251c5ac5d4252  uji-manual-api-shopeepay-lanjutan.md
c3e78ef32bb10b62b5cb45711ad3fec7a76c13eb4d87bd0a35b8d37988f8b000  lanjutan blok JSON 1 (terminal)
f296b6763cf7f0860f9fb07ab86a3aa08436598b344601dde3ffa7315f3de7b8  lanjutan blok JSON 2 (disingkat)
35dfb08d2aa65fe11f68c7fe208f16c4aae91914f250efb1c3a0d651cd3d2fad  uji-manual-api-shopeepay-pagination.md
```

Tes provenance mencoba ketiga label, termasuk `authorized_capture`, menggunakan
body **sintetis** untuk membuktikan label saja tidak memverifikasi seluruh kontrak
atau identitas sumber. Semantik baru diperbarui karena konfirmasi pemilik yang
dicatat terpisah, bukan semata-mata karena kind authorized_capture.
Terpisah dari itu, `manual_capture_test.go` membaca blok respons berwenang
langsung dari berkas pemilik, memeriksa hash, lalu menjalankan parser yang sama.
`pagination_capture_test.go` juga memeriksa delapan hash blok request/response,
memakai cursor request asli, serta menguji replay lengkap dan provenance tiap halaman.
Tidak ada halaman akhir rekaan atau modifikasi cursor capture. HTTP status
respons list tidak dicantumkan di laporan; wrapper replay memakai 200 sebagai
asumsi transport untuk inspeksi body, termasuk respons lanjutan, bukan capture header. Status 200 error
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
client jaringan. `Rules` merekam interpretasi format/unit secara eksplisit;
grouped-dot dan epoch detik didukung capture serta konfirmasi pemilik, sedangkan
format percobaan lain belum dibuktikan sebagai output Shopee. Itu bukan
konfigurasi produksi terverifikasi. `Report.Hypotheses` menyimpan aturan pada
hasil lengkap; `Transaction.SemanticsReference` menunjuk konfirmasi pemilik
untuk pemetaan nominal/status/waktu, terpisah dari provenance body.
`InspectPage` memberi observasi satu halaman dan cursor tanpa klaim kelengkapan
pencarian; gunakan untuk memeriksa capture halaman 1 yang belum mempunyai
lanjutan. `Failure` harus kosong sebelum cursor/observasi dibaca. Hanya `Replay`
memeriksa seluruh rangkaian halaman sebelum mengembalikan hasil pencarian.

| Data | Representasi dan batasan |
| --- | --- |
| Sumber/namespace | `Source{Provider, Namespace, IdentityVerified, MerchantID}`; provider `shopeepay`, namespace logis dari pemanggil; `merchantId` numerik disimpan sebagai string tepat; `IdentityVerified` selalu false |
| Identitas transaksi | `ID` string asli dan `RawID` JSON; `DisplayID` terpisah, bukan fallback. Angka/null/ID kosong atau hanya whitespace tidak dijadikan ID valid; leading zero dan presisi string dipertahankan |
| Nominal | `Amount{Raw, Rupiah *int64, Currency, Basis}`; IDR, `Basis=gross` berdasarkan konfirmasi pemilik; nilai invalid/ambigu menghasilkan nil, bukan nol atau tebakan |
| Status | `Status{Raw, Value}`; 1 processing, 3 success, 5 failed. **Hanya 3** lolos syarat status sukses. Kode 2/4/kode lain serta tipe tidak dikenal tetap unknown, bukan failed/refunded/expired rekaan |
| Waktu | `Timestamp{Raw, Field, Instant, Unit, Precision, Meaning}`; field `createTime`, instant UTC nullable, unit eksplisit seconds/milliseconds, precision representasi 1s/1ms, `Meaning=provider_received`. Ini waktu diterima; berhasil pada status 3, gagal pada status 5, bukan waktu dibuat atau waktu sukses untuk semua status |
| Outlet | `Outlet{ID, Name}`; `storeId` numerik disimpan sebagai string tepat, `storeName` jika string tersedia; tidak menganggap ID/nama unik/stabil. ID merchant/outlet tidak dikonversi melalui float64 maupun int64 |
| Provenance | `Evidence{Kind, Reference, BodySHA256}`; kind wajib synthetic/documentation/authorized_capture, referensi wajib; hash dihitung ulang dari body, tidak mempercayai hash input. `SemanticsReference` mencatat sumber pemetaan yang bukan body itu sendiri |
| Ketidakpastian | `Blockers`: selalu contract_unverified dan source_identity_unverified sebagai metadata batas bukti offline, bukan gate pengerjaan platform; tambahan id_invalid, amount_invalid, status_not_success, time_invalid tetap membuat record tidak layak. amount_basis_unknown/time_meaning_unknown dihapus karena sudah dijawab pemilik, bukan karena parsing sukses |

Tidak ada hasil dari tool ini yang langsung menyelesaikan pembayaran nyata.
Label `success`, `Report.Complete`, label capture, maupun parsing instant bukan
keputusan settlement. API/worker aplikasi tidak mengimpor tool ini.
Pada tiket 09, adapter uji dapat memakai bentuk data yang sama dengan sumber
secara eksplisit terkontrol. Tiket 10 harus membangun adapter HTTP dengan aturan
dan provenance yang dicatat di sini serta asumsi operasional ADR 0001, bukan
sekadar menghapus metadata blocker tool ini. Penerimaan risiko tidak membuat
IdentityVerified menjadi true dan tidak membolehkan record invalid/unknown.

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
  aturan grouped-dot memetakan contoh pertama ke 5000. Pemilik mengonfirmasi
  nominal itu bruto Pembayar. `"5.023"` → 5023 diuji sebagai contoh **sintetis**
  yang diberikan pemilik, bukan capture pembayaran Atlas yang sudah dilakukan.
  Bentuk output nilai <1000, desimal/koma masih belum diamati; jangan auto-detect.
- `totalNetSales` tidak digunakan sebagai nominal transaksi. `Basis=gross`
  bersumber pada konfirmasi pemilik, bukan perhitungan dari agregat atau dugaan
  struktur biaya. Penambahan Kode unik tidak mengubah semantik amount.
- Timestamp harus literal integer JSON nonnegatif dengan unit eksplisit dan
  instant yang dapat direpresentasikan RFC 3339 (1970–9999). Unit tidak ditebak
  dari besarnya angka; format string/pecahan/overflow ditolak. Batas ini adalah
  batas tool, bukan klaim rentang provider.
- Pemilik mengonfirmasi instant contoh cocok dengan waktu diterima/berhasil,
  bukan dibuat. Nama ternormalisasi tetap provider_received agar status gagal
  tidak salah dinamai paid_at. Status processing/unknown tidak menjadi sukses
  hanya karena timestamp tersedia.
- Precision 1s/1ms adalah resolusi representasi, bukan jaminan akurasi clock atau
  pembulatan provider. Epoch detik didukung contoh dan konfirmasi; milidetik
  tetap aturan percobaan. Last-absent/first-visible dan pengamatan expiry nyata
   belum tersedia; skenario nyata yang dapat diamati dicatat pada tiket 10,
   sedangkan batas waktu tetap diuji secara terkontrol tanpa mengubah aturan produk.

### Namespace, rotasi, dan QRIS

`namespace` bukan token/hash token, nama outlet, atau klaim ID unik global.
Untuk replay, pakai identitas logis koneksi persisten; mengganti kredensial akun
yang sama tidak mengganti namespace. Asumsi operasional yang diterima adalah
satu koneksi mewakili satu akun dan ID transaksi stabil/unik di dalam koneksi itu.
Key deduplikasi settlement adalah tuple `(provider, ID koneksi persisten, ID string)`;
jangan konkatenasi tanpa encoding batas yang jelas. Merchant dengan akun sama
menggunakan ulang koneksi yang sama. Tool tidak mengonsumsi/deduplikasi transaksi.

`merchantId` dan `storeId` kini terlihat dalam respons, tetapi belum membuktikan
identitas akun permanen atau kestabilan lintas sesi. Belum diketahui apakah token
mencakup satu akun, beberapa outlet, atau izin tertentu; dan apakah ID
transaksi stabil lintas sesi/unik per akun. Dua koneksi logis dapat saja menunjuk
akun yang sama: namespace lokal saja belum mencegah pemakaian bukti berulang
lintas koneksi tersebut. Ini risiko yang diterima menurut ADR 0001, bukan klaim
keunikan provider atau blocker tiket 02. Ketidakcocokan ditangani saat ditemukan,
tanpa menuntut uji lintas akun/rotasi sekarang. Token akun lain bukan rotasi akun
yang sama. Outlet bernama sama bukan
bukti sumber sama; tanpa nama, filter outlet terisi tidak boleh lolos.

Menurut pemilik, satu token portal yang dipakai sejak pendaftaran beberapa tahun
lalu belum berubah. Itu bukan API key resmi/Atlas dan tetap harus dirahasiakan
serta disimpan terenkripsi pada adapter nyata. Tidak ada bukti rotasi yang
harus dikarang atau dilakukan paksa. Namespace tidak boleh memakai token atau
hash token, sekalipun token lama tampak stabil. Tidak menjanjikan token akan
permanen, dan tidak menganggap eksperimen token salah sebagai uji expired.

Tidak ada bukti keterkaitan QRIS dengan akun dari field ini. Nama outlet, token
yang bisa membaca daftar, CRC valid, dan payload yang valid bukan verifikasi
kepemilikan QRIS atau dukungan aplikasi Pembayar. Pembayaran QRIS hasil Atlas
dibuktikan pada tiket 10; provider mungkin memang tidak menyediakan bukti
pengikatan invoice/QRIS resmi.

### Pagination dan error: perilaku konservatif tool

- Halaman berisi data: `code` integer 0, `data.list` array non-null, dan
  `data.next_position` string **nonkosong**. last_position yang muncul pada
  halaman sesudah pertama adalah cursor mundur; jangan mengikutinya sebagai
  cursor berikutnya atau menganggap keberadaannya sebagai terminal.
- Halaman terakhir berisi data **masih memiliki next_position**. Ambil satu
  halaman tambahan. Bentuk terminal yang diamati: code 0, list dan next_position
  **tidak ada**, last_position string nonkosong, serta total, totalNetSales,
  totalCompletedCount berupa string nonkosong. Parser hanya mengenali kombinasi
  ini; hilangnya field tanpa marker/metadata lengkap tidak membuktikan selesai.
  list:null, next_position:null, list:[] tanpa next_position, atau cursor kosong
  bukan bentuk terminal yang dibuktikan. Hipotesis awal next_position:"" ditolak.
- Capture pertama total 199, contoh lanjutan disingkat total 203, contoh terminal
  total 8. Nilai berbeda ini tidak dianggap satu rangkaian pencarian yang utuh.
  Kalimat pengganti list pada contoh lanjutan ditolak oleh parser; replay dengan
  record rekaan tetap synthetic. Total/agregat bukan nominal pembayaran atau
  pengganti kelengkapan pagination, dan tidak harus nol pada halaman terminal.
- Capture berurutan baru memakai rentang/filter sama dan pageSize 10: 10+10+4
  record dengan 24 ID berbeda, lalu terminal. Request halaman 2–4 dan cursor
  respons data identik; ini perilaku asli Network portal menurut pemilik, bukan
  alasan untuk mengubah capture atau beralih ke browser automation.
- Halaman pendek tetap diteruskan jika cursor ada. Urutan request harus mengikuti
  cursor. Cursor yang pernah terlihat boleh berulang hanya bila halaman membawa
  tuple `(merchantId, storeId, transactionId valid)` yang belum terlihat dalam
  pencarian; ID invalid atau perubahan nominal/status saja bukan progres. Tuple
  ini pengaman loop, bukan deduplikasi settlement. Halaman kosong dengan cursor
  baru masih dapat dilanjutkan; cursor berulang tanpa progres, halaman setelah
  terminal, atau sequence terpotong menghasilkan `incomplete`.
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
  Diagnostik gagal probe hanya kode tetap, tidak menyalin `msg`, body, atau token.

## Yang sudah dijawab dan batas bukti lanjutan

Nominal bruto, status 1/3/5, makna waktu diterima, rangkaian pagination dengan
cursor identik sampai terminal, dan asal
eksperimen token salah sudah dijawab. Tidak perlu meminta jawaban yang sama lagi.
Pemilik menerima bukti terbatas untuk melanjutkan platform. Daftar di bawah
adalah batas bukti/observasi kelak, **bukan permintaan data atau gate tiket 02**:

1. **Format/enum tambahan:** capture status 1/5 dan nominal berkode unik bila
   tersedia; kode refund lain tidak ditebak. Jangan membuat refund berisiko hanya
   untuk melengkapi enum. Nominal manual bulat pada sampel bukan batas parser.
2. **Waktu operasional (tiket 10):** pengamatan last-absent/first-visible, clock,
   pembulatan, batas expiry, dan keterlambatan data saat pembayaran QRIS Atlas.
   Semantik receipt sudah dikonfirmasi, tetapi tidak membuktikan latensi muncul.
3. **Identitas sumber:** bukti pengikatan akun/merchant/outlet, cakupan token,
   dan namespace deduplikasi yang tidak menganggap ID global. Belum ada capture
   lintas akun/sesi atau rotasi; jangan mengklaim kestabilan yang belum diamati.
   Implementasi memakai asumsi koneksi persisten di atas sambil mempertahankan
   IdentityVerified=false pada probe; bukti lintas akun/rotasi tidak diwajibkan sekarang.
4. **Pagination lengkap:** bundle berurutan 10+10+4+terminal sudah tersedia dan
   direplay tanpa mengubah cursor. Capture portal bukan bukti independen HTTP
   stateless atau snapshot konsisten ketika data bertambah selama paging.
   Respons truncated/tidak lengkap yang disimulasikan tetap synthetic.
5. **Error tambahan:** HTTP 200 + 200020 sudah terbukti untuk token yang sengaja
   salah; expiry/revocation dan kode error lain belum diamati. Jangan memaksa
   rotasi/expiry, brute-force token, atau memicu outage untuk melengkapi matriks.
6. **QRIS (tiket 10):** referensi pengikatan akun/outlet dengan QRIS bila tersedia dari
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
