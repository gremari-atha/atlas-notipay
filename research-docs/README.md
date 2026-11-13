# Atlas Notipay
platform pembayaran payment gateway like yang memanfaatkan QRIS MPM static

## 1. Konsep Platform
platform Atlas Notipay akan aku bagi jadi beberapa app:
- backend menggunakan go, database postgresql versi 18
- frontend dengan tanstack start SSR, tailwind css, dan komponen menggunakan shadcn ui. untuk frontend source codenya jadi satu tapi didalamnya terbagi jadi: landing page, dashboard user, page pembayaran, dan dashboard admin

landing page adalah halaman marketing yang menjelaskan apa itu Atlas Notipay, bagaimana cara kerjanya dan model bisnisnya yaitu sistem topup. ada halaman syarat dan ketentuan juga privacy policy nya.

dashboard user digunakan untuk kontrol setting qris (provider dan data data yang diperlukan) juga untuk melihat transaksi (termasuk membuat transaksi baru). ketika register akun pertama kali, user akan diarahkan untuk konfigurasi qris diawal sebelum masuk ke dashboard (konfigurasi qris akan dijelaskan pada section selanjutnya).

page pembayaran adalah page publik yang menampilkan qris yang sudah disetting beserta informasi transaksi dan panduan pembayaran termasuk arahan untuk menghubungi nomor kontak whatsapp jika ada masalah (nomor kontak whatsapp ini bisa disetting pada konfigurasi qris milik user), kalo di payment gateway ini adalah payment link. metode login yang disediakan adalah pakai email password biasa dengan verifikasi email (email provider pakai resend yang akan dijelaskan dibawah), dan google oauth.

dashboard admin ini adalah kontrol panel untuk admin Atlas Notipay. didashboard admin ini yang bisa dilakukan seperti kontrol user misal memblokir transaksi (tidak bisa buat transaksi baru), menambahkan manual credit user (sistem credit akan dijelaskan dibawah), mengatur timeout pembayaran, dan lain sebagainya (kita bahas fitur fitur yang perlu ada di dashboard admin sesuai fitur yang ada dalam dokumen ini). metode login yang tersedia hanya ada 1 yaitu pakai token admin yang diset dengan env dan totp, tujuannya agar tetap secure karena ada totp yang kodenya selalu berganti tetapi simpel karena hanya pakai token admin yang sudah dikonfigurasi, aku belum perlu role dengan pembatasan akses untuk admin ini, 1 admin full akses saja.

## 2. Fitur

### QRIS Provider
qris provider adalah metode yang digunakan Atlas Notipay untuk mengecek transaksi dari qrisnya. dasarnya untuk menentukan apakah transaksi qris dari provider/ penyedia qris sudah masuk atau belum via looping ke platform resminya seperti portal dashboard merchant atau jika memungkinkan menggunakan api call.

selain looping ada metode pengecekan dengan webhook, meskipun sekarang belum dipakai tapi tetap aku sampaikan agar jadi pertimbangan dalam desain sistem. contoh cek transaksi dengan webhook yaitu memanfaatkan aplikasi android untuk membaca notifikasi dari aplikasi provider qris resmi, notifikasi dari android akan disanitaize dan format standar yang kemudian dikirim ke url webhook Atlas Notipay.

untuk saat ini aku baru menyediakan 1 provider yaitu Shopeepay merchant karena sudah dilakukan testing dan hasilnya konsisten dan bisa digunakan. untuk provider Shopeepay merchant ini menggunakan api call langsung tanpa automasi browser dan teknisnya sudah aku tulis di [Shopeepay Merchant Transaction](./shopeepay-merchant-transaction.md), dokumen tersebut adalah hasil analisa dari github https://github.com/ahmadzakiyox/shoppepay-api-gateway yang tertulis dalam README.md nya mengenai metode bagaimana cara mendapatkan shopee tokennya (bisa digunakan sebagai referensi panduan jika user memilih provider shopeepay).

kedepannya aku akan menambahkan provider provider lain seperti gopay merchant/ gobiz, bri merchant dan lain sebagainya, tapi untuk sekarang fokus pengembangan platform ini pada shopeepay merchant dengan dokumen teknis yang sudah aku cantumkan.

### Merchant
konsep merchant ini adalah user dapat menambahkan lebih dari satu qrisnya di akun yang sama. tiap transaksi yang dibuat wajib memilih merchant mana yang akan dipakai (untuk menampilkan qris dinamis). data atau konfigurasi yang diperlukan merchant:
- nama merchant: sebagai identitas yang akan ditampilkan dihalaman pembayaran
- kode: identitas yang digunakan untuk pemilihan merchant dalam pembuatan transaksi khususnya dengan api. tidak boleh ada spasi, bisa pakai - atau _
- qris payload: payload qris statis yang didapatkan dari provider, bisa dimasukkan sebagai text payloadnya langsung atau dengan gambar qris yang didecode payloadnya jadi text.
- provider: memilih provider yang sudah disediakan Atlas Notipay (untuk sekarang hanya ada shopeepay merchant). dengan memasukkan tambahan data yang diperlukan untuk provider terpilih (contoh data pada shopeepay merchant adalah shopee token, nama outlet opsional misal digunakan untuk filter transaksi dari outlet tertentu dan jika tidak ada outlet name maka semua transaksi yang terbaca akan dicek. diresponse api list transaksi dari shopeepay ada `storeName` untuk filter outlet ini).
- konfigurasi pembayaran: beberapa data yang perlu diisi yaitu payment expiry (waktu payment jadi invalid dari sistem Atlas Notipay, bukan dari provider qrisnya, dibawah aku jelaskan lebih lanjut tentang payment expiry), minimum dan maksimum kode unik (digunakan untuk validasi transaksi, contoh ketika buat transaksi baru memasukkan harganya 25.000, sistem akan generate random number sebagai kode unik yang kemudian ditambahkan ke harga, misal generatednya 7, maka total yang harus dibayar pada qris dinamisnya adalah 25.007. kode unik aturannya minimal 0 maksimal tak terbatas)
- konfigurasi webhook: ada 2 data yang diperlukan untuk webhook yaitu url webhook (kemana Atlas Notipay mengirim notifikasi status transaksi) dan webhook secret (auto generated dan bisa direvoke, secret ini digunakan oleh user untuk memvalidasi bahwa data yang dikirim ke url webhook tersebut benar benar valid dari Atlas Notipay, untuk mekanisme signaturenya perlu dibahas lagi).

### Konversi QRIS Statis jadi Dinamis
mengkonversi qris statis yang didapat dari provider jadi dinamis sehingga orang yang membayar tinggal menyetujui pembayaran tanpa memasukkan nominal secara manual. teknis dari konversi qris statis jadi dinamis sudah aku tulis di [Qris Static to Dynamic](./qris-static-to-dynamic.md).

untuk versi ini aku asumsikan payload qris yang dimasukkan adalah qris statis yang didapat dari provider dan dijadikan standar bagi user untuk memasukkan payload qrisnya, dalam dokumen teknis yang aku sertakan seharusnya sudah ada metode pengecekan apakah qrisnya statis atau dinamis saat dimasukkan ke konfigurasi merchant didashboard.

### Sistem Kredit
model bisnis utama dari Atlas Notipay adalah memakai sistem top up credit yang auto terpotong pada setiap transaksi yang berhasil dengan rate persentase yang bisa disetting melalui admin dashboard (defaultnya 0.5%), yang dipotong dari persentase tersebut adalah harga dari transaksi yang dibuat tidak termasuk kode unik, misal transaksi dibuat dengan harga 50.000 (pemotongan kredit tidak perlu menghitung kode unik), jika transaksi tersebut berhasil/ sukses maka credit akan auto terpotong sebesar harga*rate% = 50.000*0.5% => 250.

ada 2 cara bagi user untuk mengisi credit di Atlas Notipay:
- pertama dengan pengisian oleh admin, melalui admin dashboard, admin Atlas Notipay bisa menambahkan credit pada user tertentu tanpa ada proses transaksi normal, ini adalah proses penambahan nilai credit secara langsung oleh admin. penambahan oleh admin ini tetap tercatat sebagai pembelian credit sehingga ketika user melihat history pembelian credit, disitu juga tercatat ada penambahan credit oleh admin. aku juga ingin ada fitur di admin dashboard untuk memberikan credit pada lebih dari 1 user secara bersamaan dan memberikan kredit kepada semua user secara bersamaan, use casenya misal ada promo tertentu dimana admin membagikan credit secara gratis pada semua user atau user user tertentu.
- kedua dengan melakuakan pembelian credit. konsep pembelian kredit ini pembayarannya juga dilakukan dengan sistem pembayaran qris Atlas Notipay, untuk mendukung hal ini maka pada dashboard admin juga ada konfigurasi untuk membuat 1 merchant khusus admin yang digunakan hanya untuk transaksi pembelian credit dari user. 

untuk user yang baru register langsung diberikan credit senilai 1000

### Webhook
setiap perubahan status transaksi (misalnya dari pending jadi success atau timeout) dari merchant akan mengirimkan notifikasi ke url webhook yang telah dikonfigurasi pada merchant dengan signature untuk validasi keaslian data dari Atlas Notipay.

### API
Atlas Notipay dibuat dengan dasar sebagai payment gateway like sehingga perlu akses via api juga agar dapat terintegrasi dengan aplikasi milik user. cara akses ke apinya perlu pakai api key yang bisa dibuat oleh user didashboard, model dari api key ini bisa dibuat lebih dari 1 dengan nama api keynya sebagai identitas yang juga bisa didelete, hanya muncul sekali setelah dibuat kemudian tersembunyi.

yang paling penting disini adalah api untuk membuat transaksi baru, ada 2 mode yang bisa dipilih: payment page, perlu data request tambahan yaitu callback url jadi ketika ada perubahan status transaksi akan diarahkan ke callback url tersebut dengan data terkait transaksinya berada diquery url, mode ini mengembalikan url payment page, yang kedua adalah qris payload yang tidak memerlukan callback url, mode ini merespon dengan payload qris dinamis yang digenerate, user sendiri yang akan menentukan bagaimana cara menampilkan qrcodenya, untuk mode ini tentu perlu respon timestamp timeoutnya juga.

ada juga api untuk pengecekan status transaksi secara manual agar ada alternatif untuk cek jika webhook gagal. untuk api lain aku belum terpikirkan jadi perlu dibahas lagi

## Spesifikasi Teknis

### Auth
tersedia dua cara untuk login/register yaitu dengan cara klasik email/password yang emailnya perlu diverifikasi dan dengan google oauth. untuk data user sendiri dibuat sederhana saja cukup identitas loginnya saja karena belum diperlukan data data lain dari user (tidak diperlukan KYC karena pakai qris milik user masing masing)

### Looping Window
1 looping yang dipakai bersama, selalu jalan, tapi hanya mengecek ke provider hanya jika ada transaksi yang masih aktif
untuk pengecekan transaksi qris dari provider yang perlu looping seperti web automation dan api call, diperlukan looping windows tiap 10 detik melakukan refresh/ api call. awalnya konsep yang aku pikirkan adalah hanya ada 1 looping window yang selalu jalan, dia akan cek apakah ada data transaksi yang perlu dicek, jika ada baru melakukan web automation atau api call, tick loopnya untuk semua pengecekan sama karena hanya ada 1 tick global dan hanya melakukan pengecekan ke provider ketika ada transaksi aktif saja sampai timeout, jika tidak ada transaksi aktif maka loop hanya jalan pasif saja tidak melakukan apa apa (ini penting agar tidak terdeteksi spam).

tapi belakangan ini berpikir juga alternatif jika tiap transaksi yang perlu pengecekan punya loopnya sendiri sendiri. aku ingin pembahasan tentang hal ini untuk menentukan gimana cara melakuan pengecekan transaksi ke provider dengan metode yang perlu loop mempertimbangkan ribuan bahkan ratusan ribu transaksi yang bisa terjadi bersamaan. 

### Payment Expiry
transaksi dari Atlas Notipay bisa expired secara logical karena qrisnya sendiri tidak akan bisa expired, tujuan dari timeout ini adalah agar looping tidak berjalan terus menerus saat tidak ada transaksi. ketika payment sudah expired dan berada di halaman pembayaran maka tampilkan status bahwa sudah expired dan sembunyikan qrisnya. jika transaksi sudah expired di Atlas Notipay, uang pembeli tetap bisa terkirim dengan qris dinamis, Atlas Notipay tidak bertanggung jawab atas hal ini tapi mencantumkan informasi bahwa jika terjadi kendala dalam pembayaran bisa hubungi kontak user (client Atlas Notipay bukan kontak Atlas Notipaynya). 

waktu timeout tidak bisa diatur oleh user secara manual, waktu timeout diatur global oleh admin diadmin dashboard.

### Transaksi Atlas Notipay
tiap transaksi yang dibuat Atlas Notipay tercatat dan berdiri sendiri tidak terhubung langsung dengan transaksi dari provider qris (data id transaksi provider qris tetap disimpan dalam transaksi Atlas Notipay sebagai referensi). jadi secara teknis Atlas Notipay adalah platform yang berdiri sendiri dan tidak terkait langsung dengan penyedia qris dan bank indonesia.

### Email
terkait email sender aku putuskan untuk memakai layanan resend, email ini dipakai untuk mengirim verifikasi email user, reset password, dll.

## Catatan
- konsep ini belum matang sehingga perlu pembahasan lebih lanjut untuk dijadikan spesifikasi teknis implementasi oleh ai agent
- pembahasan konsep tidak terbatas hanya pada backend saja tapi juga mencakup pembahasan frontendnya
- aku berikan aturan untuk penggunaan tailwind yaitu jangan pakai arbitrary value pada classnya, jika perlu kustomisasi value maka definisikan di file css globalnya untuk extend tema tailwind sehingga value itu bisa digunakan ulang pada komponen lain. pengecualiannya ada di komponen shadcn ui, biarkan arbitrary value bawaan pada komponen shadcn, tetapi jika ingin modifikasi komponen shadcnnya, aturan tanpa arbitrary value tetap berlaku.
- untuk shadcn aku ingin pakai komponen yang basisnya pakai base ui bukan radix
- desain ui Atlas Notipay ini aku sudah ada referensinya yang bisa dipakai lagi. source code app yang pernah kubuat yang bisa dijadikan referensi desain ada di `../../atlas/atlas-dashboard` project atlas dashboard tersebut berada diluar workspace Atlas Notipay tapi masih pakai bahasa desain yang sama termasuk warna, font, dll.
- logo Atlas Notipay sudah aku siapkan dalam format svg di ./logo.svg
