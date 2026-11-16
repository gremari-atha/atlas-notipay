# Tiket 31 — catatan implementasi

## Audit dan prioritas

| Halaman | Tugas utama | Informasi primer | Rincian sekunder |
| --- | --- | --- | --- |
| Ringkasan | Buat pembayaran | Saldo Kredit, aktivitas seluruh waktu, maksimal 5 transaksi terbaru | Definisi metrik; konfigurasi dan ledger dipindah ke pusatnya |
| Transaksi | Temukan hasil pembayaran | Merchant, referensi/deskripsi, total, status, waktu | Filter tepat ID/referensi dan rentang WIB; konteks filter/pagination di URL |
| Buat pembayaran | Buat satu payment link | Merchant, Nominal pokok, submit | Deskripsi opsional; intent/retry yang sama dipertahankan |
| Detail transaksi | Pantau hasil dan bagikan link | Status, total, Merchant, dibuat/tenggat | Biaya/referensi; integrasi berisi payload, versi, bukti, koneksi, webhook/replay |
| Merchant | Kelola satu Merchant | Nama, kode, kondisi, Ubah | Rincian outlet/rentang/WhatsApp, integrasi webhook; satu form edit aktif |
| Koneksi | Perbaiki koneksi yang tepat | Provider, Merchant pemakai, kondisi/insiden | Form token saat diminta, konfirmasi akun sama, ID/diagnostik |
| Kredit | Isi Kredit | Saldo, form pembelian, status/total pembelian | Ledger semua jenis, referensi posting dan pembelian asal |
| API key | Buat key integrasi | Nama, status, prefix, sekali tampil | Identitas internal dan panduan API; pencabutan dikonfirmasi |
| Notifikasi | Tindak lanjuti pesan | Judul, waktu, belum dibaca, tujuan | Retensi hanya jika relevan; kosong dengan langkah berikutnya |
| Akun | Kelola keamanan | Email/metode login dan reset password | Dampak reset dijelaskan dekat formulir |

## Batas pengujian yang disetujui

Browser/UI dengan fixture/backend yang ada; tanpa mengubah kontrak/backend.
Siklus red/green pada Ringkasan/Kredit, penelusuran transaksi, dan pengelolaan
Merchant/koneksi. Verifikasi akhir typecheck/build dan seluruh kumpulan browser
terpilih tiket 31; suite browser/backend menyeluruh ditunda ke tiket 28.

## Hasil dan bukti

- Red Ringkasan: menerima 12 item, ekspektasi maksimal 5. Setelah komposisi baru,
  tes Ringkasan/Kredit lulus.
- Red penelusuran: tidak ada jalan kembali ke hasil halaman 2. Setelah search
  URL dan return link, tes detail/filter/pagination/copy lulus.
- Red Merchant: fokus tidak kembali ke pemicu setelah Batal. Setelah pemulihan
  fokus serta rincian/token per koneksi, dua tes Merchant lulus, termasuk >100
  Merchant/koneksi yang tetap dapat dikelola.
- Typecheck berkala dan build frontend lulus.
- Review visual awal: Ringkasan tidak lagi diikuti konfigurasi/ledger panjang;
  mobile menumpuk metrik dan baris transaksi tanpa overflow. Detail menyajikan
  hasil dan link sebelum bagian teknis. Merchant tidak memperlihatkan secret/
  outlet/rentang untuk semua item. Kredit mengumpulkan saldo/pembelian/posting.
- Bukti sebelum/sesudah dan perintah: [docs/user-dashboard.md](../../docs/user-dashboard.md).
- Review Standards dan Spec dijalankan terpisah; reset draf, cursor halaman101,
  dan asal navigasi detail diperbaiki. Pemeriksaan ulang tidak menemukan masalah
  konkret tersisa. Rerun lima skenario terkait lulus; run akhir kumpulan terpilih
  **39/39 lulus tanpa skip**, log `/tmp/opencode/ticket-31-final-browser.log`.
- Build akhir: `/tmp/opencode/ticket-31-final-build.log`. Seluruh pemeriksaan
  backend/browser tanpa seleksi, restart dan kapasitas tetap tiket 28.
