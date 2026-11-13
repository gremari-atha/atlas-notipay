# Spesifikasi API Internal ShopeePay — Transaction List & Detail

Referensi: `server.readable.js` hasil rekonstruksi repository `ahmadzakiyox/shoppepay-api-gateway`.

Spesifikasi berikut hanya mencakup pengambilan transaksi, detail transaksi, normalisasi data, dan validasi berdasarkan status, nominal, serta waktu. Tidak mencakup QRIS generation, webhook, gateway Express, maupun validasi duplikasi `transactionId`.

Ini adalah dokumentasi hasil reverse engineering terhadap implementasi repository, bukan kontrak API resmi ShopeePay. Struktur respons yang belum dibuktikan oleh kode akan saya tandai.

## 1. Autentikasi dan konfigurasi HTTP

Kedua endpoint menggunakan konfigurasi yang sama.

| Properti     | Nilai                                 |
| ------------ | ------------------------------------- |
| Base URL     | `https://shopeepay.shopee.co.id`      |
| Method       | `POST`                                |
| Content-Type | `application/json`                    |
| Autentikasi  | `data.metadata.token`                 |
| Cookie       | Tidak digunakan dalam kode repository |
| Timeout      | 20.000 ms                             |
| Timezone     | `Asia/Jakarta`                        |

Header yang dikirim:

```
Content-Type: application/json
Origin: https://partner.shopee.co.id
Referer: https://partner.shopee.co.id/
User-Agent: Mozilla/5.0 ...
X-Timestamp-Ms: <Unix timestamp milliseconds>
```

Repository mengambil User-Agent secara acak dari daftar browser desktop. Ia tidak menyertakan cookies, HMAC signature, ataupun header `Authorization`. Ini tidak menjamin server ShopeePay akan selalu menerima request tanpa informasi sesi tambahan.

## 2. Get Transaction List

POST

`/merchant/v1/partner-web/get-transaction-list`

Mengambil daftar transaksi merchant pada rentang waktu tertentu.

### Request payload

```

{
  "data": {
    "metadata": {
      "token": "B:YOUR_SHOPEE_TOKEN",
      "language": "id",
      "timezone": "Asia/Jakarta"
    },
    "pageSize": 50,
    "filter": {
      "startTime": 1794355200,
      "endTime": 1794441600,
      "serviceList": [1, 3]
    },
    "sorter": {
      "field": "createTime",
      "order": "descend"
    },
    "next_position": ""
  }
}

```

Timestamp hanya contoh pengisian, bukan nilai yang harus digunakan.

### Parameter

| Field                | Tipe     | Keterangan                                      |
| -------------------- | -------- | ----------------------------------------------- |
| `metadata.token`     | string   | Token sesi merchant                             |
| `metadata.language`  | string   | `id`                                            |
| `metadata.timezone`  | string   | `Asia/Jakarta`                                  |
| `pageSize`           | number   | Batas transaksi per halaman                     |
| `filter.startTime`   | number   | Unix timestamp dalam detik                      |
| `filter.endTime`     | number   | Unix timestamp dalam detik                      |
| `filter.serviceList` | number[] | `[1, 3]` sesuai repository                      |
| `sorter.field`       | string   | `createTime`                                    |
| `sorter.order`       | string   | `descend`                                       |
| `next_position`      | string   | Cursor pagination; kosong untuk halaman pertama |

Arti masing-masing kode `serviceList` belum dijelaskan dalam source, jadi sebaiknya pertahankan `[1, 3]` hingga ada respons nyata yang bisa dijadikan referensi.

### Struktur respons yang digunakan repository

```
{
  "code": 0,
  "data": {
    "list": [
      {
        "transactionId": "EXAMPLE_ID",
        "displayTransactionId": "EXAMPLE_DISPLAY_ID",
        "storeName": "EXAMPLE_STORE_OUTLET_NAME",
        "amount": "15.000",
        "status": 3,
        "createTime": 1794400000
      }
    ],
    "next_position": "EXAMPLE_CURSOR",
    "totalNetSales": "15000"
  }
}
```

Contoh ilustratif berdasarkan field yang diakses kode, bukan respons ShopeePay yang telah diuji. Field tambahan, format nilai, dan keberadaan field opsional perlu diverifikasi dari respons sebenarnya.

Repository menggunakan `code === 0` untuk menentukan keberhasilan pada level aplikasi. Field `data.list` merupakan array transaksi; `data.next_position` digunakan untuk mengambil halaman berikutnya; `data.totalNetSales` dipakai sebagai nilai agregat pada endpoint gateway `/transactions`.&#x20;

server.readable.js



### Pagination

Repository memiliki implementasi yang mengambil `pageSize: 100`, lalu mengulang request dengan `data.next_position` dari respons sebelumnya. Proses berhenti apabila cursor tidak tersedia atau jumlah transaksi lebih kecil dari `pageSize`. Ada jeda 500 ms di antara halaman.

Untuk implementasimu, pola tersebut bisa digunakan sebagai baseline, tetapi penghentian berdasarkan jumlah item perlu diuji terhadap API nyata.

## 3. Get Transaction Detail

POST

`/merchant/v1/partner-web/get-transaction-detail`

Mengambil informasi tambahan dari transaksi yang telah ditemukan.

### Request payload

```

{
  "data": {
    "metadata": {
      "token": "B:YOUR_SHOPEE_TOKEN",
      "language": "id",
      "timezone": "Asia/Jakarta"
    },
    "order_sn": "EXAMPLE_DISPLAY_TRANSACTION_ID"
  }
}

```

| Field      | Tipe   | Keterangan                                     |
| ---------- | ------ | ---------------------------------------------- |
| `metadata` | object | Sama seperti Transaction List                  |
| `order_sn` | string | ID transaksi yang dipakai untuk meminta detail |

Repository mengisi `order_sn` menggunakan `displayTransactionId || transactionId`, dengan prioritas pada `displayTransactionId`.

### Struktur respons

Bagian respons detail yang digunakan oleh kode adalah:

```
{
  "code": 0,
  "data": {
    "issuer": "EXAMPLE_ISSUER"
  }
}
```

Nilai `issuer` di atas hanya placeholder. Source tidak menyediakan definisi lengkap semua field dari respons detail. Kode hanya memeriksa `code === 0`, keberadaan `data`, lalu mengambil `data.issuer`.

Repository mengambil detail untuk memperkaya data transaksi, bukan sebagai syarat utama kelulusan validasi pembayaran.&#x20;

server.readable.js



## 4. Normalisasi dan formatting transaksi

Ya, repository melakukan formatting sebelum mengembalikan data melalui gateway-nya. Ada fungsi khusus `formatTransaction()` yang mengubah `amount`, `status`, dan `createTime`.

| Field dari API | Proses                                 | Field hasil       |
| -------------- | -------------------------------------- | ----------------- |
| `amount`       | Hapus `.` dan `,`, kemudian `parseInt` | `amount: number`  |
| `status`       | Konversi kode numerik menjadi label    | `status: string`  |
| `createTime`   | Konversi timestamp ke waktu WIB        | `time: string`    |
| `issuer`       | Diambil terpisah melalui detail API    | `issuer` opsional |

### Normalisasi amount

Berikut penyederhanaan dari fungsi asli:

```

function normalizeAmount(rawAmount) {
  const cleaned = String(rawAmount || "0")
    .replace(/\./g, "")
    .replace(/,/g, "");

  return parseInt(cleaned, 10) || 0;
}

```

Contoh hasil:

| Raw amount   | Normalized |
| ------------ | ---------- |
| `"15000"`    | 15000      |
| `"15.000"`   | 15000      |
| `"15,000"`   | 15000      |
| `"125.500"`  | 125500     |
| `"15000.00"` | 1500000    |

Perhatikan baris terakhir. Repository menganggap semua tanda titik dan koma sebagai separator yang harus dihapus. Artinya, normalisasi tersebut bisa salah apabila API ternyata memakai tanda desimal.

Karena format persis yang dikembalikan ShopeePay belum terverifikasi melalui respons akunmu, saya menyarankan menyimpan `rawAmount` sebagai string dan `amount` hasil normalisasi secara terpisah. Jangan menganggap penghapusan tanda pemisah selalu benar sebelum formatnya dikonfirmasi.

### Normalisasi status

| Kode asli | Status normalized | Valid sebagai pembayaran berhasil? |
| --------- | ----------------- | ---------------------------------- |
| `1`       | `pending`         | Tidak                              |
| `2`       | `failed`          | Tidak                              |
| `3`       | `success`         | Ya                                 |
| `4`       | `refunded`        | Tidak                              |
| `5`       | `expired`         | Tidak                              |
| Lainnya   | `unknown_<kode>`  | Tidak                              |

Ini adalah mapping yang didefinisikan oleh repository, bukan dokumentasi enum resmi ShopeePay.

### Normalisasi waktu

Repository memperlakukan `createTime` sebagai Unix timestamp dalam detik, kemudian mengonversinya ke WIB (UTC+7).

Format hasilnya:

```
YYYY-MM-DD HH:mm:ss
```

Contoh:

```
Raw createTime : 1794400000
Normalized     : 2026-11-11 18:46:40 WIB
```

Untuk implementasimu, sebaiknya `createTime` asli tetap dipertahankan. Format WIB cukup digunakan ketika menampilkan data, agar perbandingan waktu tetap konsisten.

Koreksi contoh waktu di atas: `1794400000` setara dengan `2026-11-11 19:26:40 WIB`.

## 5. Spesifikasi validasi pembayaran

Repository menggunakan tiga kondisi utama selain pemeriksaan penggunaan ulang ID transaksi, yang akan kita abaikan sesuai kebutuhanmu.

| Kondisi | Aturan                                                   |
| ------- | -------------------------------------------------------- |
| Status  | `transaction.status === 3`                               |
| Nominal | `normalizeAmount(transaction.amount) === expectedAmount` |
| Waktu   | `transaction.createTime >= startTime`                    |

Berikut implementasi ringkas yang mengikuti logika repository tanpa validasi ID:

```

function normalizeAmount(rawAmount) {
  return parseInt(
    String(rawAmount || "0")
      .replace(/\./g, "")
      .replace(/,/g, ""),
    10
  ) || 0;
}

function validateTransaction(
  transaction,
  expectedAmount,
  startTime
) {
  return (
    transaction.status === 3 &&
    normalizeAmount(transaction.amount) ===
      expectedAmount &&
    transaction.createTime >= startTime
  );
}

function findMatchingTransactions(
  transactions,
  expectedAmount,
  startTime
) {
  return transactions.filter(tx =>
    validateTransaction(tx, expectedAmount, startTime)
  );
}

```

Saya sengaja menggunakan `.filter()` alih-alih `.find()` agar semua transaksi yang memenuhi kondisi bisa diperiksa oleh mekanisme matching milikmu.

Catatan: kode ini mereplikasi aturan repository, bukan menjamin bahwa transaksi tersebut berkaitan dengan invoice tertentu. Pastikan format amount dari API sudah dipastikan sebelum menggunakan hasil normalisasi untuk keputusan pembayaran.

## 6. Default dan perilaku lain dari repository

Default berikut berasal dari gateway buatan repository, bukan default yang dijamin oleh server ShopeePay.

| Fitur gateway           | Rentang default                     | Page size       |
| ----------------------- | ----------------------------------- | --------------- |
| `GET /transactions`     | 3 hari terakhir                     | 10              |
| `POST /check-payment`   | 30 menit terakhir                   | 50              |
| `GET /transactions/all` | Awal bulan berjalan hingga sekarang | 100 per halaman |

Untuk transaksi yang diambil melalui `/transactions`, gateway mengembalikan struktur hasil formatting seperti:

```
{
  "success": true,
  "total_amount": "15000",
  "data": {
    "transactions": [
      {
        "amount": 15000,
        "status": "success",
        "time": "2026-11-11 19:26:40",
        "issuer": "EXAMPLE_ISSUER"
      }
    ]
  }
}
```

Struktur ini merupakan ilustrasi respons gateway, bukan respons mentah ShopeePay. Field `total_amount` pada endpoint tersebut berasal dari `data.totalNetSales`, dan tidak dinormalisasi menjadi number.&#x20;

server.readable.js



## 7. Penanganan respons dan error

Untuk kedua endpoint, gunakan aturan berikut:

- HTTP gagal atau timeout: kategorikan sebagai kegagalan request.
- HTTP berhasil tetapi `code !== 0`: kategorikan sebagai kegagalan level aplikasi, gunakan `msg` jika tersedia.
- `code === 0`: proses `data` sesuai endpoint.
- `data.list` kosong: tidak ada transaksi yang ditemukan pada hasil tersebut, bukan otomatis kegagalan.
- Detail transaksi gagal: jangan mengarang `issuer`; biarkan opsional.

Dalam implementasi repository, kegagalan mengambil detail tidak membatalkan transaksi yang sudah cocok berdasarkan daftar transaksi.

## Ringkasan kontrak untuk implementasimu

Dua fungsi inti yang perlu dibuat adalah:

```
type ShopeeTransactionClient = {
  getTransactionList(params: {
    token: string;
    startTime: number;
    endTime: number;
    pageSize?: number;
    nextPosition?: string;
  }): Promise<unknown>;

  getTransactionDetail(params: {
    token: string;
    orderSn: string;
  }): Promise<unknown>;
};
```

`unknown` sengaja digunakan karena keseluruhan response schema belum dapat dipastikan dari repository. Field yang terkonfirmasi digunakan oleh kode bisa menjadi dasar untuk mendefinisikan tipe setelah ada respons API nyata.

Untuk kebutuhanmu, saya menyarankan mempertahankan dua representasi data: raw response dari ShopeePay dan normalized transaction untuk validasi. Dengan demikian, kamu bisa mengubah logika normalisasi amount tanpa kehilangan nilai asli dari API.

Itulah seluruh bagian penting dari repository yang berkaitan langsung dengan request Transaction List, Transaction Detail, formatting, dan validasi transaksi.
