# Tracker implementasi UX dashboard

Progres keseluruhan: **selesai**.
Otorisasi saat ini: **implementasikan UX-01–11 berurutan; berhenti hanya pada blocker atau keputusan pengguna**.

Acuan pelaksanaan: [spec](spec.md). Alasan desain:
[rencana UX](../../docs/rencana-perbaikan-ux.md). Bukti yang diwajibkan:
[verifikasi](verification.md). Nomor di bawah khusus fitur `ux-dashboard`, bukan
penomoran ulang tiket platform `.scratch/atlas-notipay/issues/`.

## Urutan dan progres

| ID | Tiket | Bergantung pada | Progres | Bukti |
| --- | --- | --- | --- | --- |
| 01 | [Baseline dan blueprint](issues/01-baseline-dan-blueprint.md) | — | selesai | 7/7 browser, blueprint, screenshot baseline |
| 02 | [Tanggal, istilah, feedback](issues/02-tanggal-istilah-feedback.md) | 01 | selesai | 15/15 regresi, 2/2 tanggal/zona browser, build |
| 03 | [Daftar dan filter Transaksi](issues/03-daftar-filter-transaksi.md) | 02 | selesai | 5/5 utama, 7/7 Merchant/navigasi, 5/5 rerun |
| 04 | [Ringkasan dan alur pembayaran](issues/04-ringkasan-alur-pembayaran.md) | 03 | selesai | 19 tes utama + 1/1 rerun final, build/axe |
| 05 | [Penyiapan dan Merchant](issues/05-penyiapan-merchant.md) | 03 | selesai | 14/14 utama, 3/3 onboarding, 2/2 editor |
| 06 | [Pusat Kredit](issues/06-pusat-kredit.md) | 04 | selesai | hash/intent, 2/2 final; pembelian/navigasi lulus |
| 07 | [Koneksi provider dan API key](issues/07-koneksi-api-key.md) | 05 | selesai | 7/7, build/axe, lifecycle key |
| 08 | [Webhook dan Notifikasi](issues/08-webhook-notifikasi.md) | 07 | selesai | 14 tes utama, 8/8 final, build/axe |
| 09 | [Daftar investigasi Admin](issues/09-daftar-investigasi-admin.md) | 06, 08 | selesai | 16/16, build/axe, URL/Back |
| 10 | [Tindakan dan konfigurasi Admin](issues/10-tindakan-konfigurasi-admin.md) | 09 | selesai | 16/16, build/axe, mutasi/pemulihan |
| 11 | [Verifikasi gabungan dan penutupan](issues/11-verifikasi-penutupan.md) | 01–10 | selesai | 85/85 final, 2/2 outage, build/axe/dokumen |

Urutan default: 01 → 02 → 03 → 04 → 05 → 06 → 07 → 08 → 09 → 10 → 11.
Dependensi menunjukkan batas minimal, bukan perintah menjalankan agent paralel.

## Cara menjalankan satu tiket nanti

1. Pastikan ada instruksi memulai implementasi. Baca aturan repo dan cek perubahan
   pengguna sebelum mengedit. Periksa ulang sumber: baseline audit `f08ab47`
   mungkin sudah tertinggal dari kode saat pelaksanaan. Catat instruksi tersebut
   di Keputusan dan perbarui otorisasi tracker sesuai batas yang diminta pengguna.
2. Pilih tiket yang belum selesai dan dependensinya selesai. Ubah `Progres:` tiket
   serta baris tabel ini menjadi `berjalan`; isi pelaksana dan waktu mulai di Comments.
   Perbarui progres keseluruhan saat pekerjaan pertama dimulai dan saat seluruhnya selesai.
3. Ambil bukti sebelum untuk permukaan yang disentuh, lalu kerjakan hanya cakupan
   tiket. Tambah/sesuaikan tes perilaku, pertahankan assertion domain yang sudah ada.
4. Jalankan pemeriksaan terarah sesuai tiket dan matriks. Catat perintah, hasil,
   kegagalan/rerun/skip, serta bukti visual/keyboard pada `## Bukti verifikasi` tiket.
5. Centang checklist **setelah** syaratnya terbukti. Jika terhenti, gunakan progres
   `terblokir`, catat alasan dan tindakan pembuka; jangan menandai selesai.
6. Setelah semua kriteria dan pemeriksaan selesai, isi ringkasan perubahan,
   referensi commit jika tersedia, dan risiko tersisa di Comments. Ubah progres
   menjadi `selesai`, lalu sinkronkan tabel tracker pada sesi yang sama.

`Status:` adalah label triage sesuai `docs/agents/triage-labels.md`; bukan lifecycle.
`ready-for-agent` berarti sudah dispesifikasikan, bukan dependensinya selesai.
Progres memakai `belum dimulai`, `berjalan`, `terblokir`, `selesai`. Selama dependensi
belum selesai, tiket tetap `belum dimulai`; `terblokir` untuk kendala tambahan.
Header `Progres:` pada tiket adalah sumber kebenaran; tabel ini adalah ringkasan
yang wajib disinkronkan. Jika keduanya berbeda, baca bukti tiket sebelum memperbaiki
ringkasan, bukan menyimpulkan selesai dari tabel saja.

## Definition of done per tiket

- Checklist penerimaan tiket terpenuhi dan setiap syarat verifikasi punya hasil.
- Typecheck/build untuk perubahan aplikasi; tes browser relevan dan inspeksi
  visual/keyboard sesuai permukaan. Tes dokumen/baseline mengikuti tiket 01.
- Fitur yang dipindahkan ke panel/tab tetap diuji setelah dibuka; cakupan lama
  tidak dihapus hanya agar tes lulus. Ketidakpastian finansial tidak ditutupi.
- Bukti sintetis tidak mengandung secret/sesi; path bukti dan hasil dapat ditelusuri.
- Dokumen perilaku lama diperbarui bila benar-benar berubah; hasil uji historis
  tetap diakui sebagai historis, bukan ditimpa dengan klaim yang belum dijalankan.
- Tracker dan tiket konsisten. Kegagalan penting yang belum terselesaikan menahan
  penyelesaian tiket; keterbatasan di luar lingkup dicatat eksplisit.

## Keputusan dan perubahan lingkup

| Tanggal | Keputusan | Dampak |
| --- | --- | --- |
| 4 Desember 2026 | Pengguna menyetujui arah UX, meminta dokumen tracking, belum implementasi. | Semua tiket belum dimulai. |
| 4 Desember 2026 | Fitur terpisah dari pekerjaan UI lama 29–32. | Tidak membuka ulang checklist lama atau mengklaim pekerjaannya belum ada. |
| 4 Desember 2026 | Mulai dari section form, tabel desktop/item mobile, dan kontrak API sekarang. | Wizard baru, grid toggle universal, dan perubahan backend bukan default. |
| 4 Desember 2026 | Pengguna meminta implementasi seluruh UX-01–11; perbarui progres setiap tiket sebelum lanjut. | Eksekusi berurutan diizinkan, berhenti hanya pada blocker/keputusan pengguna. |

Tambahkan keputusan baru di sini beserta alasan dan tiket terdampak. Jika perubahan
mengubah tujuan atau kontrak, minta persetujuan sebelum melanjutkan bagian tersebut.

## Serah terima terakhir

- UX-01 selesai: runtime baseline 7/7 dan blueprint tersedia.
- UX-02 dan UX-03 selesai; bukti dan rerun tercatat pada tiket.
- UX-01–11 selesai; final gabungan 85/85 tanpa skip, outage tambahan 2/2.
- Typecheck/build lulus; dokumen perilaku dan bukti tiga viewport diselaraskan.
- Tidak ada blocker. Startup fixture DB sempat gagal sebelum tes; retry sumber sama lulus, penyebab pasti belum dipastikan.
- Belum commit/push/deploy; provider live, load/kapasitas dan uji kegunaan manusia tidak dilakukan.
