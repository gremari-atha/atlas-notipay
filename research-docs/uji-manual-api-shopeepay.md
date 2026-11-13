berikut detail api call ke shopeepay portal:

1. get transaction list ke https://shopeepay.shopee.co.id/merchant/v1/partner-web/get-transaction-list
request body nya pada page 1:
```json
{
    "data": {
        "metadata": {
            "token": "MY_SHOPEE_TOKEN",
            "language": "id",
            "timezone": "Asia/Jakarta"
        },
        "pageSize": 30,
        "filter": {
            "paymentMethodList": [
                80058001
            ],
            "transactionTypeList": [
                1
            ],
            "startTime": 1791997200,
            "endTime": 1794589200,
            "serviceList": [
                1,
                3
            ]
        },
        "sorter": {
            "field": "createTime",
            "order": "descend"
        },
        "next_position": ""
    }
}
```

response data page 1 (tidak ada data sensitif):
```json
{
    "code": 0,
    "data": {
        "list": [
            {
                "transactionId": "164470797352615547",
                "externalTransactionId": "ATEUro5yMX6uu",
                "createTime": 1794544300,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "5.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "164470797352615547",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "135381410398075498",
                "externalTransactionId": "ATFku41vnfud",
                "createTime": 1794544066,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "20.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "135381410398075498",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "110708513240150055",
                "externalTransactionId": "ATgLRRfSWkB8P",
                "createTime": 1794539044,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "20.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "110708513240150055",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "109671780388574193",
                "externalTransactionId": "ATVUSVfGJcZxa",
                "createTime": 1794506528,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "20.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "109671780388574193",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "159227271809973273",
                "externalTransactionId": "ATBpo6xgcwPvJ",
                "createTime": 1794501363,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "159227271809973273",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "155494996542200054",
                "externalTransactionId": "AT99gYCvb7361",
                "createTime": 1794495939,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "155494996542200054",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "116460007374022527",
                "externalTransactionId": "AThQGXa1zidKN",
                "createTime": 1794494567,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "116460007374022527",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "125192395224520251",
                "externalTransactionId": "ATd3fXxFCykna",
                "createTime": 1794493456,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "125192395224520251",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "112672023334655598",
                "externalTransactionId": "ATYtR7c3p8Gzd",
                "createTime": 1794492714,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "112672023334655598",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "164051358765576184",
                "externalTransactionId": "ATScahs2BUJpv",
                "createTime": 1794488919,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "164051358765576184",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "150667607127149432",
                "externalTransactionId": "ATj11Q59sh7ob",
                "createTime": 1794480635,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "27.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "150667607127149432",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "166929235991448887",
                "externalTransactionId": "ATRZGmWNh6U1J",
                "createTime": 1794479995,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "166929235991448887",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "138613795561810665",
                "externalTransactionId": "ATJmuW6ucGSVv",
                "createTime": 1794479514,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "138613795561810665",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "120483268355046655",
                "externalTransactionId": "ATM6Wbz6RiThw",
                "createTime": 1794479271,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "120483268355046655",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "126684451448100929",
                "externalTransactionId": "ATBvHj5kK62Ey",
                "createTime": 1794477588,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "20.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "126684451448100929",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "153879538646817171",
                "externalTransactionId": "ATJSYZorUrQhw",
                "createTime": 1794474564,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "7.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "153879538646817171",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "104166554612820983",
                "externalTransactionId": "ATWoY5LdwtzyH",
                "createTime": 1794470782,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "104166554612820983",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "133738156962447494",
                "externalTransactionId": "ATKwAvd6x4Uyu",
                "createTime": 1794467432,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "15.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "133738156962447494",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "164135118760587322",
                "externalTransactionId": "ATBW9wYFttX4P",
                "createTime": 1794464196,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "164135118760587322",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "108870218482888661",
                "externalTransactionId": "ATj2WpSazGatE",
                "createTime": 1794463377,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "108870218482888661",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "146611015725027052",
                "externalTransactionId": "ATe77242W8toX",
                "createTime": 1794463346,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "146611015725027052",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "125014249245540885",
                "externalTransactionId": "ATQ12R9F6YKbH",
                "createTime": 1794459928,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "14.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "125014249245540885",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "140447316475613784",
                "externalTransactionId": "ATfawQEwUu9V5",
                "createTime": 1794459634,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "140447316475613784",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "169844810567107834",
                "externalTransactionId": "AT9BJqsLk1jU2",
                "createTime": 1794458302,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "169844810567107834",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "102758896124895331",
                "externalTransactionId": "AT4PeiP1txXa9",
                "createTime": 1794457747,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "102758896124895331",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "129494878186128595",
                "externalTransactionId": "ATCyDyLFFLQYT",
                "createTime": 1794454741,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "17.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "129494878186128595",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "163307375394611097",
                "externalTransactionId": "ATLjEWgJ1gMMU",
                "createTime": 1794452572,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "163307375394611097",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "127786047630189403",
                "externalTransactionId": "ATN3K81WTEo4P",
                "createTime": 1794416705,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "127786047630189403",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "113109352846245424",
                "externalTransactionId": "ATUFP8Dgqt4wg",
                "createTime": 1794415789,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "20.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "113109352846245424",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            },
            {
                "transactionId": "166992486043195756",
                "externalTransactionId": "ATWo4meMmwHT",
                "createTime": 1794399348,
                "storeId": 22926336,
                "storeName": "Houlive",
                "service": 1,
                "amount": "6.000",
                "status": 3,
                "transactionType": 1,
                "displayTransactionId": "166992486043195756",
                "merchantId": 19749191,
                "merchantName": "Houlive",
                "paymentMethod": 80058001,
                "paymentMethodName": "QRIS"
            }
        ],
        "total": "199",
        "totalNetSales": "2.447.601",
        "totalCompletedCount": "199",
        "next_position": "AXntAfmx+ZaFU5Ur8VfNFcxnBHc71Z7inQ8uHu1puUPXhIOg//OXN0DeaxdplMsHzowuwxnxpWyj3LHRer8lMw==--f"
    },
    "msg": ""
}
```

request body untuk get transaction langsung di page 2:
```json
{
    "data": {
        "metadata": {
            "token": "MY_SHOPEE_TOKEN",
            "language": "id",
            "timezone": "Asia/Jakarta"
        },
        "pageSize": 30,
        "filter": {
            "paymentMethodList": [
                80058001
            ],
            "transactionTypeList": [
                1
            ],
            "startTime": 1791997200,
            "endTime": 1794589200,
            "serviceList": [
                1,
                3
            ]
        },
        "sorter": {
            "field": "createTime",
            "order": "descend"
        },
        "next_position": "AXntAfmx+ZaFU5Ur8VfNFcxnBHc71Z7inQ8uHu1puUPXhIOg//OXN0DeaxdplMsHzowuwxnxpWyj3LHRer8lMw==--f"
    }
}
```

pada bagian filter `paymentMethodList` aku ingin kamu tetap pakai itu untuk filter transaksi QRIS only. `transactionTypeList`: [1] untuk filter hanya transaksi bertipe pembayaran masuk saja, kemudian untuk `serviceList` juga ikuti contoh [1, 3] belum dipahami maksudnya apa tapi dari original request shopee sendiri selalu pakai value tersebut pada setiap request meskipun filter lain diganti ganti. page size bisa pakai template 10, 20, 30, 40, atau 50, menurutku kita buat standar saja pakai 30. startTime dan endTime adalah filter waktu transaksinya dari tanggal A jam x sampai tanggal B jam y. untuk sorter sebaiknya pakai sesuai contoh saja. pagination bukan pakai page tapi cursor, jadi perlu get page sebelumnya dulu tidak bisa langsung lompat ke page tertentu. outlet shopeepay difilter dengan nama `storeName` saja karena meskipun pada filter bisa langsung ditambahkan outlet tertentu tapi filter pakai outlet id dan pengguna biasa tidak bisa dapatkan outlet id dengan mudah/ sebelum cek response dari api nya, jadi api tetap dapatkan dari semua outlet dan filternya ada di Atlas Notipay

dan berikut ini contoh response jika shopee tokennya invalid:
```json
{
  "code":200020,
  "data":{},
  "msg":"invalid token, err "
}
```
dan response itu return dengan status code 200, jadi jangan pakai http status code untuk cek apakah requestnya ada error atau tidak. error lain belum diketahui bentuknya seperti apa

untuk setiap request ke shopee merchant api selalu sertakan header: `Origin`, `Referer`, `User-Agent`, dan `X-Timestamp-Ms` yang pada curl untuk testingnya begini:
```bash
read -rsp "SHOPEE_TOKEN: " SHOPEE_TOKEN
echo

END_TIME=$(date +%s)
START_TIME=$((END_TIME - 86400))

jq -n \
  --arg token "$SHOPEE_TOKEN" \
  --argjson start "$START_TIME" \
  --argjson end "$END_TIME" \
  '{
    data: {
      metadata: {
        token: $token,
        language: "id",
        timezone: "Asia/Jakarta"
      },
      pageSize: 30,
      filter: {
        paymentMethodList: [80058001],
        transactionTypeList: [1],
        startTime: $start,
        endTime: $end,
        serviceList: [1, 3]
      },
      sorter: {
        field: "createTime",
        order: "descend"
      },
      next_position: ""
    }
  }' | curl -sS -i --compressed \
  'https://shopeepay.shopee.co.id/merchant/v1/partner-web/get-transaction-list' \
  -X POST \
  -H 'Content-Type: application/json' \
  -H 'Origin: https://partner.shopee.co.id' \
  -H 'Referer: https://partner.shopee.co.id/' \
  -H 'User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36' \
  -H "X-Timestamp-Ms: $(date +%s%3N)" \
  --data-binary @-

unset SHOPEE_TOKEN
```

menurutku tidak perlu dapatkan detail transaksi dari shopee api, karena dari api transaction list disitu sudah ada transaction id untuk referensi pengecekan transaksi yang sudah selesai atau belum
