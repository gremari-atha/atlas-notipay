# UX-03: Daftar dan filter Transaksi

Status: ready-for-agent
Progres: selesai
Blocked by: 02

## Hasil

Pengguna menemukan pembayaran berdasarkan Merchant/status/periode tanpa mengingat
kode, lalu kembali dari detail tanpa kehilangan pencarian.

## Cakupan dan titik masuk

`web/src/components/payment-history.tsx`, `payment-list.tsx`,
`web/src/routes/transaksi.index.tsx`, `web/src/lib/payment-search.ts`, serta
pembacaan daftar Merchant yang diperlukan. Ikuti [kontrak daftar](../spec.md#daftar-dan-konteks).
Bangun pola tabel/list secukupnya; hindari komponen universal dengan banyak opsi.

## Checklist penerimaan

- [x] Desktop memiliki kolom Pembayaran/referensi, Merchant, Dibuat, Total pembayaran, Status, Aksi; mobile menampilkan informasi inti yang sama dalam item ringkas.
- [x] Identitas item tetap dapat dibedakan saat referensi/deskripsi kosong; ID lengkap tersedia di detail, bukan judul panjang semua baris.
- [x] Merchant dipilih melalui nama+kode, termasuk arsip untuk riwayat; konfigurasi >100 item tetap tersedia. Gagal memuat opsi tidak disamarkan menjadi “tidak ada Merchant”; filter URL lama tetap ditampilkan/dapat dihapus.
- [x] Toolbar Merchant/Status/Periode mudah ditemukan, jenis transaksi tetap tersedia, ID/Reference ID tepat berada pada filter lanjutan; default cakupan lama tetap.
- [x] Preset Hari ini/7 hari/Bulan ini dan rentang kalender WIB menghasilkan batas yang benar; URL lama dengan jam khusus tidak dibulatkan tanpa penerapan baru.
- [x] Filter aktif terbaca manusia, dapat dihapus per filter/reset semua; kontrol sinkron dengan URL saat Back/reload.
- [x] Paging tetap cursor dan terbaru dahulu; filter baru mengulang cursor; tidak ada total global/sorting/pencarian bebas yang tidak didukung.
- [x] Detail → kembali/Back memulihkan filter dan halaman; return URL eksternal ditolak. Loading, error, kosong awal dan kosong terfilter punya pemulihan yang tepat.

## Verifikasi

Typecheck/build, `payment-history.spec.ts`, `user-dashboard.spec.ts`, dan navigasi
terdampak. Uji pergantian tanggal WIB, Merchant arsip, >100 opsi, kegagalan opsi,
hapus filter di halaman lanjut, deep link, dan beberapa halaman cursor; ikuti
[matriks visual/aksesibilitas](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Filter/periode/cursor/kembali dan keadaan baca | 5/5 awal; tambahan 7/8 (kesalahan skenario cursor); rerun 5/5 tanpa skip | `/tmp/opencode/ux-03-browser.log`, `/tmp/opencode/ux-03-extra.log`, `/tmp/opencode/ux-03-rerun.log` |
| Typecheck/build, desktop/mobile/keyboard | lulus; axe terang/gelap, 360/768/1440, keyboard; 101 opsi Merchant dan arsip terbukti | `docs/evidence/ux-dashboard/03/after/user/`; log di atas |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-02 selesai sebelum perubahan tiket ini.

Tabel semantik menggunakan satu DOM per record, dengan sel berlabel pada layar
sempit. Merchant dimuat seluruh halaman termasuk arsip; kegagalan pilihan tidak
menghapus filter tersimpan. Preset WIB disimpan sebagai timestamp konkret;
timestamp deep link yang tidak diedit dipertahankan termasuk detik pecahan.
Suite awal `payment-history.spec.ts user-dashboard.spec.ts date-format.spec.ts`
lulus 5/5 (build/typecheck harness lulus), tanpa skip. Screenshot 360/768/1440
di `docs/evidence/ux-dashboard/03/after/user/`; ketiganya diperiksa. Axe terang
dan gelap serta keyboard filter/kembali lulus. Log `/tmp/opencode/ux-03-browser.log`.
Verifikasi tambahan Merchant arsip/>100 dan navigasi sedang dijalankan sebelum
penutupan tiket.

Selesai 4 Desember 2026. Tes tambahan awal salah memakai cursor yang terikat
filter lain; server benar menolaknya. Skenario diubah menjadi filter → halaman
berikutnya → hapus filter, lalu rerun lulus 5/5. Tes Merchant 2/2 dan navigasi
5/5 telah lulus pada run tambahan. Tujuan kembali eksternal diuji terpisah.
