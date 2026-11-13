# Spesifikasi Teknis Konversi QRIS Statis ke Dinamis

## 1. Tujuan

Mengonversi payload QRIS statis menjadi payload QRIS dinamis dengan menyisipkan nominal transaksi berdasarkan struktur **EMVCo Merchant-Presented Mode (MPM)**.

Proses dilakukan secara lokal (*offline*) tanpa API eksternal, dengan tetap mempertahankan informasi merchant dan struktur payload aslinya.

**Input:**
- `staticQris`: string payload QRIS statis.
- `amount`: nominal transaksi dalam Rupiah, menggunakan string angka positif, misalnya `"10000"`.

**Output:**
- `dynamicQris`: string payload QRIS hasil konversi dengan nominal transaksi dan CRC16 baru.

Konversi ini menghasilkan payload QRIS dengan nominal tertanam, bukan menerbitkan transaksi resmi melalui PJP/acquirer.

---

## 2. Tahapan Konversi

### Tahap 1 — Validasi Payload dan CRC Asli

Sebelum melakukan konversi, pastikan string QRIS memiliki struktur dasar yang valid dan tidak mengalami kerusakan data.

Pemeriksaan meliputi:
- Payload tidak kosong.
- Diawali Payload Format Indicator `000201`.
- Memiliki tag CRC `63` dengan panjang 4 karakter heksadesimal.
- Tag CRC berada di akhir payload.
- Nilai CRC16 sesuai dengan isi payload asli.

Algoritma checksum menggunakan **CRC16-CCITT**, polynomial `0x1021` dan initial value `0xFFFF`.

Jika validasi gagal, proses konversi harus dihentikan.

### Tahap 2 — Parsing Struktur TLV

QRIS menggunakan struktur **Tag-Length-Value (TLV)**, yaitu format data yang terdiri dari:

- **Tag:** identifier field, misalnya `54` untuk nominal.
- **Length:** panjang nilai field dalam format dua digit.
- **Value:** isi field.

Contoh:

`540510000`

Artinya:
- Tag `54`: Transaction Amount.
- Length `05`: panjang nilai 5 karakter.
- Value `10000`: nominal Rp10.000.

Parser harus membaca struktur TLV berdasarkan panjang field, bukan mencari atau mengganti teks tertentu menggunakan `replace()` atau `split()`.

Parsing harus memastikan seluruh payload terbaca secara lengkap. Tag yang memiliki struktur TLV bertingkat, seperti Merchant Account Information, perlu diperlakukan sesuai formatnya dan dipertahankan jika tidak perlu dimodifikasi.

### Tahap 3 — Validasi Tag 01 dan Informasi Merchant

Setelah payload berhasil di-parse, lakukan pemeriksaan terhadap field penting.

| Tag | Pemeriksaan |
|---|---|
| `01` | Bernilai `11` (statis) |
| `26–51` | Terdapat informasi akun merchant yang valid secara struktur |
| `52` | Merchant Category Code tersedia dan sesuai format |
| `53` | Bernilai `360` (IDR) |
| `58` | Bernilai `ID` (Indonesia) |
| `59` | Merchant Name tersedia |
| `60` | Merchant City tersedia |

Validasi dilakukan terhadap data yang sudah tersedia di dalam payload, tanpa memerlukan database merchant atau koneksi ke server eksternal.

Pemeriksaan harus mendeteksi tag wajib yang hilang, struktur tidak valid, dan duplikasi tag yang tidak diperbolehkan.

**Catatan:** pemeriksaan `01 = 11` merupakan syarat khusus fungsi konversi statis ke dinamis. Validasi merchant secara struktural tidak membuktikan bahwa merchant terdaftar atau masih aktif.

### Tahap 4 — Mengubah Tipe QRIS dan Menambahkan Nominal

Lakukan dua perubahan utama pada struktur TLV:

**A. Ubah Point of Initiation Method (tag `01`)**

Dari:

`010211` — QRIS statis

Menjadi:

`010212` — QRIS dinamis

Perubahan dilakukan terhadap tag `01` hasil parsing, bukan melalui penggantian string secara global.

**B. Tambahkan atau perbarui Transaction Amount (tag `54`)**

Contoh nominal Rp10.000:

`540510000`

Ketentuan:
- Jika tag `54` belum tersedia, tambahkan tag baru.
- Jika tag `54` sudah tersedia, ganti nilainya dengan nominal baru.
- Nominal harus positif, valid secara format, dan memenuhi batas panjang standar EMVCo.
- Tag `54` hanya boleh muncul satu kali pada hasil akhir.
- Jika input memiliki duplikasi tag `54`, anggap input tidak valid dan hentikan proses.

Tag `54` baru sebaiknya disisipkan pada posisi yang sesuai dengan urutan field, misalnya sebelum tag `58`.

### Tahap 5 — Mempertahankan Seluruh Tag Lain

Semua informasi QRIS yang tidak berkaitan langsung dengan konversi harus dipertahankan.

Termasuk:
- Merchant Account Information (`26–51`).
- Merchant Category Code (`52`).
- Transaction Currency (`53`).
- Country Code (`58`).
- Merchant Name (`59`).
- Merchant City (`60`).
- Additional Data Field (`62`).
- Field tambahan lain yang valid.

**Prinsip utama: hanya ubah tag `01`, tag `54`, dan CRC pada tag `63`.**

Sebisa mungkin pertahankan representasi mentah setiap field lain, terutama nested TLV, agar informasi merchant tidak berubah akibat proses serialisasi ulang.

Tag biaya tambahan `55`, `56`, dan `57` tidak perlu dimodifikasi dalam implementasi dasar ini.

### Tahap 6 — Serialisasi Ulang dan Perhitungan CRC16

Setelah modifikasi selesai, gabungkan kembali seluruh elemen TLV menjadi satu string payload.

Prosedur:
1. Serialisasi seluruh tag selain `63`, menggunakan panjang field yang benar.
2. Tambahkan header CRC `6304` pada akhir payload.
3. Hitung CRC16 terhadap seluruh payload hingga dan termasuk `6304`, tanpa empat karakter nilai CRC.
4. Konversikan hasil CRC menjadi 4 karakter heksadesimal uppercase.
5. Tambahkan nilai CRC tersebut setelah `6304`.

Format hasil:

`[PAYLOAD_TLV]6304[CRC16]`

Nilai CRC asli tidak boleh digunakan kembali karena perubahan tag atau nominal akan mengubah checksum.

### Tahap 7 — Validasi Ulang Payload Hasil

Sebelum mengembalikan hasil konversi, lakukan validasi terakhir.

Pastikan:
- Seluruh struktur TLV dapat di-parse kembali tanpa kesalahan.
- Tag `01` bernilai `12`.
- Tag `54` berisi nominal yang diminta.
- Tidak ada duplikasi tag yang tidak diperbolehkan.
- CRC16 hasil sesuai dengan payload baru.
- Informasi merchant dan field lain yang tidak dimodifikasi tetap identik dengan payload asli.
- Seluruh batas panjang dan format field yang relevan terpenuhi.

Jika validasi gagal, kembalikan error dan jangan menghasilkan payload QRIS.

Jika semua validasi berhasil, kembalikan string `dynamicQris`.

---

## 3. Ketentuan Implementasi

- Gunakan parser TLV, bukan manipulasi string dengan `replace()` atau `split()`.
- Implementasi harus bersifat deterministik: input QRIS dan nominal yang sama menghasilkan output identik.
- Jangan mengubah atau menghapus field merchant yang tidak berkaitan dengan konversi.
- Jangan menambahkan nominal menggunakan format mata uang seperti `Rp`, pemisah ribuan, atau simbol lain.
- Gunakan tipe string untuk input nominal agar tidak mengalami masalah presisi angka atau perubahan format.
- Semua kegagalan parsing, validasi, maupun serialisasi harus menghasilkan error yang jelas.
- Proses tidak memerlukan database, koneksi internet, atau API eksternal.

## 4. Batasan

Konversi ini hanya memodifikasi payload QRIS sesuai struktur EMVCo.

Hasil konversi tidak otomatis memiliki:
- Identitas transaksi unik yang diterbitkan PJP.
- Masa kedaluwarsa transaksi yang ditegakkan oleh penyedia pembayaran.
- Status atau notifikasi pembayaran.
- Jaminan diterima oleh seluruh aplikasi pembayaran.
- Validasi status aktif merchant melalui jaringan QRIS.

Dukungan penggunaan hasil konversi dalam transaksi nyata tetap bergantung pada PJP/acquirer terkait.
