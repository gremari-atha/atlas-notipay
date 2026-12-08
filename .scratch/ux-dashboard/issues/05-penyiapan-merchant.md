# UX-05: Penyiapan awal dan pengelolaan Merchant

Status: ready-for-agent
Progres: selesai
Blocked by: 03

## Hasil

Pengguna menyiapkan penerimaan dan mengubah Merchant yang benar dengan informasi
yang dibagi menurut tugas, bukan seluruh pengaturan teknis sekaligus.

## Cakupan dan titik masuk

`web/src/routes/onboarding.tsx`, `merchant.tsx`,
`web/src/components/merchant-management.tsx`, `qris-input.tsx`, dan
`web/src/lib/merchant.ts` hanya bila perlu komposisi/pembacaan yang sama.
Gunakan section form dan satu editor kontekstual di halaman, tanpa wizard baru.

## Checklist penerimaan

- [x] Onboarding dan tambah/edit Merchant mengelompokkan Identitas/kontak, QRIS/koneksi, serta pengaturan lanjutan; nilai wajib/default 0–999 tetap dikirim meski section ditutup.
- [x] Gambar QRIS menjadi jalur utama, teks tetap alternatif; kandidat ganda, decode gagal, pembatalan, validasi server, dan penguncian submit tetap bekerja.
- [x] Bantuan token menjelaskan tujuan/cara aman menyiapkan sesuai sumber yang telah diverifikasi UX-01; tidak meminta pembagian token atau mengklaim cara tidak resmi sebagai resmi.
- [x] Daftar Merchant desktop berkolom Nama, Kode, Kondisi, Koneksi, Aksi; mobile ringkas; nama/kode dapat dicari dan aktif/arsip dapat difilter pada seluruh konfigurasi yang berhasil dimuat.
- [x] Hanya satu editor aktif; filter/posisi daftar dan draf tetap terjaga selama edit. Simpan/batal mengembalikan fokus dengan benar; error membuka section field yang bermasalah.
- [x] Larangan ubah QRIS/koneksi/outlet saat ada transaksi aktif dan konfirmasi arsip tetap; riwayat Merchant arsip tetap tersedia.
- [x] Webhook/rentang/outlet/ID bukan isi primer setiap baris; detail dan rotasi secret tetap bisa ditemukan dan tidak hilang karena komposisi baru.
- [x] Setelah simpan, tampilkan “Konfigurasi tersimpan” dan langkah pembayaran terkontrol opsional; dashboard tidak dikunci menunggu trial/provider berhasil.
- [x] Pemilihan koneksi bersama tetap benar; akun provider berbeda tidak diperlakukan sebagai rotasi koneksi lama.

## Verifikasi

Typecheck/build, `merchant.spec.ts`, `qris-image.spec.ts`, serta onboarding pada
`auth.spec.ts`/`navigation.spec.ts`. Periksa >100 konfigurasi, edit saat terfilter,
cancel/fokus, server validation di section tertutup, QRIS dan status yang
bermasalah. Terapkan [matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Onboarding/tambah/edit/arsip/QRIS dan koneksi | 14/14 utama; 3/3 onboarding dan 2/2 editor tambahan, tanpa skip | `/tmp/opencode/ux-05-browser.log`, `/tmp/opencode/ux-05-onboarding.log`, `/tmp/opencode/ux-05-editor.log` |
| Typecheck/build, visual dan fokus | lulus; axe, overflow tiga viewport, terang/gelap daftar; fokus simpan/batal, error lanjutan | `docs/evidence/ux-dashboard/05/after/user/`; `05/final/onboarding/`, `05/final/editor/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-04 selesai sebelum tiket ini.

Form dikelompokkan menjadi Identitas dan kontak, QRIS/Koneksi provider, dan
Pengaturan lanjutan (tetap mounted agar default 0–999 dikirim). Error field
lanjutan membuka kelompok otomatis. Unggah gambar tetap input pertama QRIS;
teks adalah jalur alternatif yang juga menampilkan hasil dekode untuk diperiksa.
Bantuan token mengikuti batas sumber pada blueprint, tanpa prosedur portal palsu.

Daftar Merchant memakai tabel/item, cari nama/kode dan filter aktif/arsip pada
seluruh data. Filter dibekukan selama editor aktif, state dan fokus dipertahankan;
pembuatan tidak lagi memuat ulang halaman. Pilihan koneksi dihitung dari data
tersimpan sehingga koneksi baru dapat digunakan kembali. Konfirmasi arsip,
lock transaksi aktif, webhook/secret dan rincian tetap. Sesudah simpan ada
konfirmasi dan pembayaran terkontrol opsional; onboarding memakai pesan sekali
di dashboard, bukan gate trial. Verifikasi stack sedang berjalan.

Selesai 4 Desember 2026. Seluruh run lulus; bukti daftar, penyiapan dan editor
diinspeksi pada 360/768/1440. Editor error membuktikan section terbuka dan draf
tidak hilang. Hash Merchant lama dipertahankan pada identitas nama; tidak ada
secret/token di screenshot. Tidak ada provider live atau prosedur token baru.
