# Atlas Notipay

Atlas Notipay membantu pengguna menerima dan mengenali pembayaran melalui QRIS milik pengguna. Kredit merupakan saldo layanan untuk membayar biaya penggunaan Atlas Notipay.

## Language

**Pengguna**:
Pemilik akun Atlas Notipay yang mengelola merchant dan saldo kredit.
_Avoid_: Merchant sebagai sebutan pemilik akun, pembayar

**Merchant**:
Konfigurasi penerimaan pembayaran di Atlas Notipay. Merchant pengguna dimiliki oleh pengguna; satu pengguna dapat memiliki beberapa merchant.
_Avoid_: Pengguna, akun pengguna

**Merchant Atlas**:
Merchant khusus milik Atlas Notipay untuk menerima pembayaran pembelian kredit pengguna.
_Avoid_: Merchant pengguna, akun admin

**Koneksi provider**:
Akses ke satu akun penyedia QRIS yang menjadi sumber transaksi provider, dimiliki oleh pengguna atau Atlas Notipay. Beberapa merchant milik pengguna yang sama dapat menggunakan koneksi provider yang sama. Merchant Atlas juga dapat menggunakan koneksi milik akun internal yang ditunjuk Admin tanpa mengubah pemiliknya; bukan berbagi koneksi antar-Pengguna.
_Avoid_: Merchant sebagai sinonim

**Akun internal**:
Akun Pengguna yang dinyatakan Admin berada di bawah kendali pengelola Atlas dan koneksinya ditunjuk untuk digunakan Merchant Atlas. Penunjukan tidak memindahkan kepemilikan akun atau dana.

**Pembayar**:
Orang yang membayar melalui QRIS yang ditampilkan untuk suatu transaksi pembayaran, tanpa harus memiliki akun Atlas Notipay.
_Avoid_: Pengguna ketika yang dimaksud adalah pihak yang membayar

**Transaksi pembayaran**:
Permintaan pembayaran yang dibuat dan dicatat di Atlas Notipay, terpisah dari catatan transaksi provider.
_Avoid_: Transaksi provider sebagai sinonim

**Transaksi provider**:
Catatan pembayaran pada penyedia QRIS yang menjadi sumber bukti untuk pencocokan transaksi pembayaran Atlas Notipay.
_Avoid_: Transaksi pembayaran sebagai sinonim

**Nominal pokok**:
Harga yang diminta dalam transaksi pembayaran sebelum penambahan kode unik, dan menjadi dasar perhitungan biaya layanan.

**Total pembayaran**:
Nominal pokok ditambah kode unik yang harus dibayar untuk suatu transaksi pembayaran.

**Kode unik**:
Tambahan nominal untuk membantu membedakan pembayaran. Kode unik bukan identitas transaksi yang diterbitkan provider.

**Biaya layanan**:
Biaya penggunaan Atlas Notipay atas transaksi pembayaran berhasil, dihitung dari nominal pokok menggunakan tarif yang berlaku ketika transaksi dibuat.

**Kredit**:
Saldo layanan milik pengguna; satu kredit membayar Rp1 biaya layanan. Kredit tidak dapat ditransfer, dicairkan, atau direfund.
_Avoid_: Saldo uang yang dapat ditarik

**Pembelian kredit**:
Penambahan kredit melalui pembayaran pengguna kepada Atlas Notipay.
_Avoid_: Pemberian kredit

**Pemberian kredit**:
Penambahan kredit melalui pemberian admin atau bonus pendaftaran, tanpa pembelian oleh pengguna.
_Avoid_: Pembelian kredit

**Penyesuaian kredit**:
Koreksi saldo untuk menyelesaikan kesalahan pencatatan atau pembelian kredit yang pembayarannya dikonfirmasi admin setelah kedaluwarsa. Penyesuaian terpisah dari transaksi asal dan bukan refund saldo kredit.
_Avoid_: Promo, perubahan status pembayaran menjadi sukses

**Kedaluwarsa pembayaran**:
Batas waktu logis pembayaran di Atlas Notipay. Batas ini tidak membuat QRIS berhenti menerima pembayaran pada provider.

**Jendela penyelesaian pengecekan**:
Periode singkat setelah batas pembayaran untuk menyelesaikan pencarian bukti pembayaran yang dilakukan dalam rentang waktu yang diperbolehkan. Periode ini bukan tambahan waktu bagi pembayar untuk membayar.

**Transaksi aktif**:
Transaksi pembayaran yang masih berada dalam waktu pembayaran atau jendela penyelesaian pengecekan.

**Blokir transaksi**:
Pembatasan yang menghentikan pembuatan transaksi pembayaran baru tanpa menghentikan penanganan transaksi aktif atau akses pengguna ke riwayat.
_Avoid_: Pembekuan akses akun

**Pembekuan akses akun**:
Pembatasan akses pengguna ke akun dan integrasinya yang tetap mempertahankan penyelesaian transaksi aktif, saldo, serta riwayat.
_Avoid_: Blokir transaksi

**Notifikasi pengguna**:
Pesan di akun pengguna mengenai kejadian layanan Atlas Notipay atau pesan yang disertakan admin pada pemberian kredit.
_Avoid_: Webhook sebagai sinonim
