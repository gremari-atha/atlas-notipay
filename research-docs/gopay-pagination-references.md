# GoPay pagination: MerchantID dan YURIPAY

Tanggal: **2026-12-09**. Riset source statis saja: mengambil source primer melalui GitHub/raw.githubusercontent.com; tidak menjalankan kode eksternal, test, login, atau request provider. Membaca `docs/agents/domain.md`, `GLOSSARY.md`, dan ADR 0004 sebelum eksplorasi. Tidak mengubah runtime atau keputusan GoPay-only ADR 0004. Dokumentasi library/API resmi tidak diperiksa melalui Context7: pekerjaan ini hanya menelaah source yang diambil langsung, bukan memakai API library baru. Source referensi bukan kontrak resmi GoPay.

## Jawaban singkat

**Kedua snapshot lama tidak memakai `total` untuk menentukan pagination.** Karena itu respons yang dilaporkan pengguna, HTTP 200, `from=0,size=100,total=1,transactions.length=4`, tidak akan ditolak atau dipotong menjadi satu transaksi oleh kedua implementasi. MerchantID mengembalikan empat transaksi lalu berhenti karena halaman pendek; YURIPAY lama memeriksa array halaman pertama tanpa pagination. Ini **tidak membuktikan `total` berarti jumlah halaman**—hanya membuktikan implementasi tersebut mengabaikannya. HTTP 200 juga tidak membuktikan pencarian lengkap.

**Perubahan penting:** YURIPAY default HEAD sekarang sudah memiliki pagination terbatas, berbeda dari catatan lama. Ia tetap mengabaikan `total`, dan masih dapat melaporkan sukses untuk hasil parsial.

## Provenance

| Referensi | Commit immutable yang diperiksa |
|---|---|
| MerchantID, pin catatan lama sekaligus HEAD saat pemeriksaan | [`1fa55b3e1024861ef74968f9cdb1bb1bfb899fea`](https://github.com/alhifnywahid/merchantid/tree/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea) |
| YURIPAY, pin catatan lama | [`f60b4aee3fc6a3761c23e26dc73717e6be6751ac`](https://github.com/myzert/YURIPAY-GOPAY/tree/f60b4aee3fc6a3761c23e26dc73717e6be6751ac) |
| YURIPAY, default HEAD saat pemeriksaan | [`ae9a723b39fcece74223c4641193264c446c2f9c`](https://github.com/myzert/YURIPAY-GOPAY/tree/ae9a723b39fcece74223c4641193264c446c2f9c) |

HEAD di-resolve melalui GitHub `/repos/{owner}/{repo}/commits/HEAD`; perbandingan berikut dipin ke SHA, bukan URL branch bergerak. Tidak mengaudit seluruh diff atau seluruh repositori.

## MerchantID: offset, bukan page-index; `total` dibuang

[`transactionClient.ts:32–37`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/src/api/transactionClient.ts#L32-L37) mendeklarasikan `from`, `size`, `total`, tetapi [`L59–78`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/src/api/transactionClient.ts#L59-L78) hanya menggunakan query input dan mengembalikan array transaksi:

```ts
from: query.from ?? 0,
size: Math.min(query.size ?? 20, MAX_TRANSACTION_PAGE_SIZE),
// ...
return (payload.transactions ?? []).map(normalizeTransaction);
```

Metadata respons `from`, `size`, dan `total` tidak diteruskan. Port [`TransactionLister`, types.ts:116–131](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/src/core/types.ts#L116-L131) memang hanya mengembalikan `MerchantTransaction[]`.

Loop GoPay [`paymentService.ts:807–833`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/src/payment/paymentService.ts#L807-L833):

```ts
for (let page = 0; page < MAX_TRANSACTION_PAGES_PER_TICK; page++) {
  const batch = await transactionLister.list(this.merchantId, {
    from: page * this.transactionPageSize,
    size: this.transactionPageSize,
    // ... statuses: [], paymentTypes: []
  });
  transactions.push(...batch);
  if (batch.length < this.transactionPageSize) return transactions;
}
// warning, then return transactions
```

- Parameter **`size`**, bukan `page_size`; default service 100, maksimum lokal 100, cap 10 halaman: [`constants.ts:71–89`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/src/core/constants.ts#L71-L89). Direct client tanpa `query.size` memakai 20, bukan 100.
- Service menyelaraskan ukuran dengan clamp 1..100: [`paymentService.ts:246–252`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/src/payment/paymentService.ts#L246-L252). Urutan default `from` ialah **0,100,200,…,900**, bukan 0,1,2. Ini semantik yang diasumsikan kode, bukan pembuktian semantik provider.
- Terminal: batch kosong atau lebih pendek dari ukuran request. Halaman penuh terakhir tetap membutuhkan halaman berikutnya untuk membuktikan pendek; pada cap hanya warning dan array parsial tetap dikembalikan. Loop ini tidak memiliki deduplikasi/progress guard.
- Pada empat record dengan ukuran service 100, keempatnya dikembalikan dan loop selesai setelah satu halaman, terlepas dari `total=1`. Tidak ada truncation berdasarkan total.

### Apa yang benar-benar diuji upstream

- [`transactionClient.test.ts:35–50`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/test/unit/providers/gopay/transactionClient.test.ts#L35-L50) membuat **fixture** `total: transactions.length`; itu asumsi fixture, bukan bukti jumlah record resmi. Tidak ada kasus mismatch `total=1` dengan empat transaksi dalam file test client yang diperiksa.
- [`L139–165`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/test/unit/providers/gopay/transactionClient.test.ts#L139-L165) menguji clamp ukuran besar/default/kecil. Komentar HTTP 422/max=100 tidak diverifikasi live di sini.
- [`paymentService.test.ts:424–455`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/test/unit/payment/paymentService.test.ts#L424-L455) men-stub 100 record di offset 0 lalu satu record di offset 100; mengharapkan dua panggilan dan matching halaman kedua. [`L457–485`](https://github.com/alhifnywahid/merchantid/blob/1fa55b3e1024861ef74968f9cdb1bb1bfb899fea/test/unit/payment/paymentService.test.ts#L457-L485) men-stub halaman penuh berulang; mengharapkan 10 panggilan dan warning. Ini test perilaku implementasi, bukan kontrak API, dan tidak dijalankan dalam riset ini.

## YURIPAY pada pin lama: satu halaman saja

[`gopayClient.js:127–161`](https://github.com/myzert/YURIPAY-GOPAY/blob/f60b4aee3fc6a3761c23e26dc73717e6be6751ac/src/gateway/gopayClient.js#L127-L161):

```js
params: { from: 0, page_size: 25, /* filters/window/merchant */ }
// ... one retry on 401, not another page
const rawTransactions = response.data?.transactions
    || response.data?.data?.transactions || response.data?.data || [];
```

[`L163–204`](https://github.com/myzert/YURIPAY-GOPAY/blob/f60b4aee3fc6a3761c23e26dc73717e6be6751ac/src/gateway/gopayClient.js#L163-L204) memeriksa transaksi sampai match pertama, atau mengembalikan belum dibayar/error. Tidak membaca metadata pagination, tidak increment `from`, tidak memiliki terminal test halaman/cap/flag incomplete. Empat transaksi tersedia untuk matching, tetapi hasil paid tetap bergantung status, nominal, waktu, ID dan klaim; tidak otomatis paid.

Recent feed [`L208–233`](https://github.com/myzert/YURIPAY-GOPAY/blob/f60b4aee3fc6a3761c23e26dc73717e6be6751ac/src/gateway/gopayClient.js#L208-L233) juga hanya `from:0,page_size:limit` (default limit 5), mengembalikan `res.data?.transactions || []`, dan exception menjadi `[]`. Tidak memotong array hasil ke `limit` secara lokal.

Caller order/topup [`paymentChecker.js:25–28,58–66`](https://github.com/myzert/YURIPAY-GOPAY/blob/f60b4aee3fc6a3761c23e26dc73717e6be6751ac/src/gateway/paymentChecker.js#L25-L28), [topup](https://github.com/myzert/YURIPAY-GOPAY/blob/f60b4aee3fc6a3761c23e26dc73717e6be6751ac/src/gateway/paymentChecker.js#L58-L66), dan invoice [`paymentStore.js:482–485`](https://github.com/myzert/YURIPAY-GOPAY/blob/f60b4aee3fc6a3761c23e26dc73717e6be6751ac/src/gateway/paymentStore.js#L482-L485) menggunakan `checkPayment`; tidak menambahkan loop halaman di sekitar respons feed tersebut.

## YURIPAY HEAD baru: pagination ada, completion gate belum ada

[`gopayClient.js:20–22`](https://github.com/myzert/YURIPAY-GOPAY/blob/ae9a723b39fcece74223c4641193264c446c2f9c/src/gateway/gopayClient.js#L20-L22) menetapkan ukuran 25/cap 8. [`L144–155`](https://github.com/myzert/YURIPAY-GOPAY/blob/ae9a723b39fcece74223c4641193264c446c2f9c/src/gateway/gopayClient.js#L144-L155) tetap memakai **`page_size`**, bukan `size`. [`L178–210`](https://github.com/myzert/YURIPAY-GOPAY/blob/ae9a723b39fcece74223c4641193264c446c2f9c/src/gateway/gopayClient.js#L178-L210):

```js
let page = extract(response);
addPage(page);
let from = page.length;
for (let i = 1; i < MUTATION_MAX_PAGES && page.length >= MUTATION_PAGE_SIZE; i++) {
    try { page = extract(await fetchPage(headers, from)); }
    catch (pageErr) { /* warn */ break; }
    if (addPage(page) === 0) break;
    from += page.length;
}
return { ok: true, transactions, sinceMs: windowStartMs, fetchedAt };
```

Perbedaannya dari MerchantID: offset maju berdasarkan **panjang array aktual**, bukan ukuran tetap. Deduplikasi memakai ID/order ID/wallstreet ID; record tanpa key tetap dihitung baru. Halaman pendek, nol tambahan record, kegagalan halaman lanjutan, atau cap 8 menghentikan crawl. Semua jalur tersebut tetap mengembalikan `ok:true` tanpa flag incomplete/truncated. Dengan halaman 25 record, offset 0,25,50,…,175; jika respons pertama empat record, berhenti langsung karena 4<25. `total` tetap tidak digunakan. Bila parameter `page_size` diabaikan server dan jumlah aktual lebih besar dari 25, loop mengikuti panjang aktual—ini tidak membuktikan parameter tersebut diterima.

[`checkPayment:282–297`](https://github.com/myzert/YURIPAY-GOPAY/blob/ae9a723b39fcece74223c4641193264c446c2f9c/src/gateway/gopayClient.js#L282-L297) memakai snapshot hasil fetch, sedangkan [`paymentStore.js:628–639`](https://github.com/myzert/YURIPAY-GOPAY/blob/ae9a723b39fcece74223c4641193264c446c2f9c/src/gateway/paymentStore.js#L628-L639) menyimpan/reuse snapshot fetch. Recent feed [`gopayClient.js:300–321`](https://github.com/myzert/YURIPAY-GOPAY/blob/ae9a723b39fcece74223c4641193264c446c2f9c/src/gateway/gopayClient.js#L300-L321) tetap request halaman pertama. Tidak mengklaim cakupan test pagination HEAD ini; temuan terminal di atas dibaca langsung dari source.

## Implikasi aman untuk Atlas dan verifikasi berikutnya

1. Observasi pengguna membantah invariant sederhana **`total >= transactions.length` jika total dianggap jumlah semua record dalam scope yang sama**. Jangan menolak empat record semata karena `total=1`, tetapi jangan mengganti invariant itu dengan “total pasti page count” tanpa bukti.
2. Referensi menangani contoh ini dengan **mengabaikan total**, bukan dengan parser page-count khusus. Menerima array tidak sama dengan membuktikan feed selesai; short-page termination bergantung ukuran efektif server dan semantik offset yang belum dibuktikan oleh source pihak ketiga.
3. Jangan menyalin hasil parsial MerchantID atau `ok:true` YURIPAY saat cap/error/no-progress sebagai bukti pencarian lengkap untuk settlement Atlas. Jangan menyamakan urutan yang diasumsikan komentar dengan kontrak sorting resmi.
4. Langkah berikutnya dibatasi **review metadata pagination tersanitasi dari bukti yang sudah tersedia**, tanpa request provider tambahan: parameter request `from`, nama ukuran (`size`/`page_size`) dan nilainya; HTTP status; respons `from/size/total`; panjang array; ada/tidak field next/has-more; hubungan halaman berurutan pada window/filter yang tetap (cukup penanda kesamaan window/filter, tanpa nilai sensitif). Cari apakah `total` berubah mengikuti banyak halaman atau record dan apakah `from` respons mencerminkan offset. Bila bukti hanya satu halaman ini, makna total tetap unresolved.
5. Jangan sertakan token, header autentikasi, cookie, merchant/account ID, record transaksi, nominal, payload mentah, atau URL bercredential dalam bukti lanjutan. Tidak perlu traffic provider untuk menyelesaikan review source ini.

## Keputusan operasional pemilik setelah riset

Pada 2026-12-09 pemilik memilih mencoba pagination dengan scope dan jendela waktu
tetap, offset maju sebesar panjang array aktual, sampai `transactions: []` atau
null eksplisit. `total` hanya metadata diagnostik. Berbeda dari referensi,
halaman pendek nonkosong tetap dilanjutkan; cap/error/no-progress tidak boleh
menghasilkan settlement dari kandidat parsial. Field hilang atau respons rusak
tetap error dan harus dicatat. Ini keputusan uji operasional Atlas, bukan bukti
semantik resmi `total`/null atau verifikasi live halaman lanjutan. Kontrak aktif
tercatat di [docs/gopay-contract.md](../docs/gopay-contract.md).

**Keputusan berikutnya setelah probe live berizin:** offset setelah akhir ternyata
dapat kembali ke record awal, bukan kosong. Kebijakan menunggu hanya []/null di
atas sudah digantikan oleh count identitas unik terfilter terhadap total record.
Kode portal publik juga memakai `ceil(total/size)` untuk jumlah halaman. Bukti,
batas akun, dan verifikasi koreksi: [diagnosis live](gopay-live-pagination-diagnosis.md).
Ini tidak mengubah fakta historis bahwa kedua source referensi mengabaikan total.
