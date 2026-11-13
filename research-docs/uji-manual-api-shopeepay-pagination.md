# ShopeePay — pagination berurutan dari Network portal

Dicatat 2026-11-13 dari request/response dan klarifikasi pengguna di percakapan
tiket 02. Pemilik mengoperasikan portal dengan tombol Next dan menyalin Network
browser; cursor identik di bawah **asli**, bukan dibuat atau disamarkan menjadi
sama. Agen tidak mengeksekusi request ini. Token yang disertakan hanya placeholder.
Tanggal/jam capture, header/cookie lengkap, serta status HTTP tidak disertakan;
wrapper replay memakai HTTP 200 untuk menginspeksi body, bukan sebagai capture
header. Tidak disimpulkan bahwa request berurutan ini membuktikan API stateless.

Pengguna meminta implementasi HTTP langsung tanpa browser automation berdasarkan
hasil tes terbatas yang ada, dan menerima bahwa ketidakcocokan provider akan
ditangani ketika ditemukan. Ini bukan klaim API resmi atau verifikasi produksi
lengkap. Bukti identitas lintas akun/rotasi, status 1/5, dan error selain token
invalid belum tersedia; ketiadaannya tidak menjadi penghambat pengerjaan platform.
Waktu tetap mengikuti aturan yang disepakati, dan pembayaran QRIS Atlas berada
pada tiket 10. Pernyataan bahwa HTTP langsung bekerja berasal dari uji pengguna;
agent hanya menjalankan replay offline.

Sampel ini sengaja menggunakan pageSize 10: 10 + 10 + 4 record, lalu halaman
terminal. Default client Atlas yang disepakati tetap 30. Filter di bawah disalin
dari request portal, bukan field yang dibuat/dimasukkan oleh agen. Metadata dan
rentang pencarian sama di semua request; next_position halaman 2–4 identik.

## Halaman 1

Request:

```json
{"data":{"metadata":{"token":"SHOPEE_TOKEN","language":"id","timezone":"Asia/Jakarta"},"pageSize":10,"filter":{"paymentMethodList":[80058001],"transactionTypeList":[1],"startTime":1794416400,"endTime":1794502800,"serviceList":[1,3]},"sorter":{"field":"createTime","order":"descend"},"next_position":""}}
```

Response:

```json
{"code":0,"data":{"list":[{"transactionId":"159227271809973273","externalTransactionId":"ATBpo6xgcwPvJ","createTime":1794501363,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"159227271809973273","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"155494996542200054","externalTransactionId":"AT99gYCvb7361","createTime":1794495939,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"155494996542200054","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"116460007374022527","externalTransactionId":"AThQGXa1zidKN","createTime":1794494567,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"116460007374022527","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"125192395224520251","externalTransactionId":"ATd3fXxFCykna","createTime":1794493456,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"125192395224520251","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"112672023334655598","externalTransactionId":"ATYtR7c3p8Gzd","createTime":1794492714,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"112672023334655598","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"164051358765576184","externalTransactionId":"ATScahs2BUJpv","createTime":1794488919,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"164051358765576184","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"150667607127149432","externalTransactionId":"ATj11Q59sh7ob","createTime":1794480635,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"27.000","status":3,"transactionType":1,"displayTransactionId":"150667607127149432","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"166929235991448887","externalTransactionId":"ATRZGmWNh6U1J","createTime":1794479995,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"166929235991448887","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"138613795561810665","externalTransactionId":"ATJmuW6ucGSVv","createTime":1794479514,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"138613795561810665","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"120483268355046655","externalTransactionId":"ATM6Wbz6RiThw","createTime":1794479271,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"120483268355046655","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"}],"total":"24","totalNetSales":"208.000","totalCompletedCount":"24","next_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--f"},"msg":""}
```

## Halaman 2

Request:

```json
{"data":{"metadata":{"token":"SHOPEE_TOKEN","language":"id","timezone":"Asia/Jakarta"},"pageSize":10,"filter":{"paymentMethodList":[80058001],"transactionTypeList":[1],"startTime":1794416400,"endTime":1794502800,"serviceList":[1,3]},"sorter":{"field":"createTime","order":"descend"},"next_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--f"}}
```

Response:

```json
{"code":0,"data":{"list":[{"transactionId":"126684451448100929","externalTransactionId":"ATBvHj5kK62Ey","createTime":1794477588,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"20.000","status":3,"transactionType":1,"displayTransactionId":"126684451448100929","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"153879538646817171","externalTransactionId":"ATJSYZorUrQhw","createTime":1794474564,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"7.000","status":3,"transactionType":1,"displayTransactionId":"153879538646817171","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"104166554612820983","externalTransactionId":"ATWoY5LdwtzyH","createTime":1794470782,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"104166554612820983","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"133738156962447494","externalTransactionId":"ATKwAvd6x4Uyu","createTime":1794467432,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"15.000","status":3,"transactionType":1,"displayTransactionId":"133738156962447494","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"164135118760587322","externalTransactionId":"ATBW9wYFttX4P","createTime":1794464196,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"164135118760587322","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"108870218482888661","externalTransactionId":"ATj2WpSazGatE","createTime":1794463377,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"108870218482888661","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"146611015725027052","externalTransactionId":"ATe77242W8toX","createTime":1794463346,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"146611015725027052","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"125014249245540885","externalTransactionId":"ATQ12R9F6YKbH","createTime":1794459928,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"14.000","status":3,"transactionType":1,"displayTransactionId":"125014249245540885","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"140447316475613784","externalTransactionId":"ATfawQEwUu9V5","createTime":1794459634,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"140447316475613784","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"169844810567107834","externalTransactionId":"AT9BJqsLk1jU2","createTime":1794458302,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"169844810567107834","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"}],"total":"24","totalNetSales":"208.000","totalCompletedCount":"24","last_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--b","next_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--f"},"msg":""}
```

## Halaman 3

Request:

```json
{"data":{"metadata":{"token":"SHOPEE_TOKEN","language":"id","timezone":"Asia/Jakarta"},"pageSize":10,"filter":{"paymentMethodList":[80058001],"transactionTypeList":[1],"startTime":1794416400,"endTime":1794502800,"serviceList":[1,3]},"sorter":{"field":"createTime","order":"descend"},"next_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--f"}}
```

Response:

```json
{"code":0,"data":{"list":[{"transactionId":"102758896124895331","externalTransactionId":"AT4PeiP1txXa9","createTime":1794457747,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"102758896124895331","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"129494878186128595","externalTransactionId":"ATCyDyLFFLQYT","createTime":1794454741,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"17.000","status":3,"transactionType":1,"displayTransactionId":"129494878186128595","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"163307375394611097","externalTransactionId":"ATLjEWgJ1gMMU","createTime":1794452572,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"163307375394611097","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"},{"transactionId":"127786047630189403","externalTransactionId":"ATN3K81WTEo4P","createTime":1794416705,"storeId":22926336,"storeName":"Houlive","service":1,"amount":"6.000","status":3,"transactionType":1,"displayTransactionId":"127786047630189403","merchantId":19749191,"merchantName":"Houlive","paymentMethod":80058001,"paymentMethodName":"QRIS"}],"total":"24","totalNetSales":"208.000","totalCompletedCount":"24","last_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--b","next_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--f"},"msg":""}
```

## Halaman 4 — terminal

Request:

```json
{"data":{"metadata":{"token":"SHOPEE_TOKEN","language":"id","timezone":"Asia/Jakarta"},"pageSize":10,"filter":{"paymentMethodList":[80058001],"transactionTypeList":[1],"startTime":1794416400,"endTime":1794502800,"serviceList":[1,3]},"sorter":{"field":"createTime","order":"descend"},"next_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--f"}}
```

Response:

```json
{"code":0,"data":{"total":"24","totalNetSales":"208.000","totalCompletedCount":"24","last_position":"AXntAfmx+ZaFU5Ur8VfNFes767uwtFO2iumhseLn36TU4gTH0cvss+F4ZqPAzALCcrWJ07MN1XPOfN78VfS3eg==--b"},"msg":""}
```
