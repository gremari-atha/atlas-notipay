# Pengaturan tarif dan kedaluwarsa pembayaran

Form UX Desember 2026 memisahkan **Aturan transaksi baru** dari **Catatan
perubahan**. Hasil simpan ditampilkan dekat form; versi/actor/waktu berada pada
dialog Riwayat pengaturan dengan tanggal manusia WIB. Konflik/hasil belum pasti tetap
memblokir penyimpanan sampai baca ulang, bukan membuat versi pengganti otomatis.
Lihat [catatan UX](dashboard-merchant-contextual.md); hasil uji historis di bawah tidak diganti.

Admin membuka `/admin/pengaturan`. Pengguna, Merchant, dan API key tidak dapat
mengubah tarif atau tenggat global maupun memberikan override saat membuat
pembayaran. Nilai awal: **0,5%** dan **900 detik (15 menit)**. Jendela penyelesaian
pengecekan selalu **120 detik**, bukan tambahan waktu membayar.

## Kontrak Admin

`GET /api/v1/admin/settings` membutuhkan cookie `atlas_admin_session` yang masih
berlaku. Respons `data` berisi `rate_percent`, `payment_expiry_seconds`, `version`,
`updated_at` (RFC 3339 UTC), dan `updated_by`.

```http
PUT /api/v1/admin/settings
Origin: https://atlas.example
Content-Type: application/json
Cookie: atlas_admin_session=...

{
  "rate_percent": "0.750001",
  "payment_expiry_seconds": 1200,
  "version": 1,
  "reason": "Perubahan tarif untuk transaksi berikutnya"
}
```

- Tarif adalah **string decimal tepat**, bertitik, tanpa notasi eksponen atau
  tanda negatif; rentang `0`–`999.999999`, sesuai `numeric(9,6)`. Maksimal enam
  angka pecahan signifikan setelah titik; nol tambahan diperbolehkan. Batas
  panjang input 128 karakter. Tidak ada pembulatan diam-diam saat penyimpanan.
- Durasi adalah integer JSON `1`–`2147483647` **detik**, bukan timestamp, menit,
  atau string. Seluruh rentang aman untuk deadline dan tambahan 120 detik.
- `reason` wajib, setelah trim 1–500 karakter tanpa NUL.
- Kesalahan bentuk/nilai menghasilkan `400 validation_error` dan `error.fields`.
  Kesalahan sintaks JSON atau field tak dikenal juga ditolak. Sesi salah/kedaluwarsa
  menghasilkan `401`; Origin tidak cocok atau permintaan cross-site ditolak `403`.
- `version` harus versi yang dibaca. Penyimpanan atomik menambah versi satu kali,
  menyimpan nilai/actor/waktu/alasan di `global_settings_versions`, dan menambahkan
  audit `global_settings_updated`, target `global_settings/<version>`. Kegagalan
  pada salah satu write membatalkan seluruh perubahan. Nilai yang sama tetap
  merupakan operasi baru yang diberi versi dan audit bila dikirim dengan versi kini.
- Dua formulir dengan versi sama tidak saling menimpa: hanya satu berhasil;
  sisanya `409 settings_conflict`. Setelah respons hilang, baca ulang hasil
  terlebih dahulu; jangan mengganti versi secara otomatis dan menyimpan ulang.
  Formulir memblokir penyimpanan setelah konflik atau gangguan jaringan sampai
  dimuat ulang. Tidak ada pembaruan transaksi lama atau operasi massal.

## Snapshot pembayaran dan tarif publik

Pembuatan pembayaran membaca tarif, biaya half-up dari Nominal pokok, durasi,
dan versi dari **satu row/satu statement** PostgreSQL. Perubahan Admin yang
bersamaan tidak dapat mencampur tarif satu versi dengan tenggat versi lain.
Snapshot privat menyimpan `settings_version` dan `payment_expiry_seconds`
bersama `rate_percent`, `fee`, QRIS asli, `created_at`, `expires_at`, dan
`checking_ends_at`. Transaksi sebelum migrasi versi mempertahankan snapshot
asli tanpa mengarang versi historis; kedua field baru dapat tidak ada.

Tarif `0` menghasilkan biaya `0`, tanpa biaya minimum. Kode unik tidak menjadi
dasar biaya. Pada tarif 0,5%: Rp99 → 0 Kredit, Rp100 → 1 Kredit,
Rp25.001 → 125 Kredit, Rp25.100 → 126 Kredit. Pembelian kredit tetap bebas biaya
Atlas, tetapi menangkap versi dan durasi global yang sama.

`GET /api/v1/public/settings` dan landing (SSR maupun tombol **Perbarui tarif**)
membaca sumber konfigurasi persisten yang sama tanpa cache atau fallback tarif
hard-coded. Landing menjelaskan bahwa pembayaran menyimpan tarif dan tenggat
saat dibuat. Retry pembayaran dengan key/intent sama mengembalikan snapshot
asli serta status terbaru, sekalipun konfigurasi sudah berubah atau server restart.
