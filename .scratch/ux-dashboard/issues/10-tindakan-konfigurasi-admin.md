# UX-10: Tindakan, Kredit, dan konfigurasi Admin

Status: ready-for-agent
Progres: selesai
Blocked by: 09

## Hasil

Admin mengenali sasaran, dampak, dan hasil tindakan tanpa pengaturan teknis
memenuhi layar; alur finansial dan pembatasan tetap aman.

## Cakupan dan titik masuk

`web/src/components/admin-credit-grant.tsx`, `credit-grant-fields.tsx`,
`admin-credit-batch.tsx`, `credit-adjustment.tsx`, `account-restriction.tsx`,
`atlas-merchant.tsx`, `global-settings.tsx`, serta route/sumber navigasi terkait.
Terapkan section form dan bahasa tugas yang konsisten, bukan mengganti API.

## Checklist penerimaan

- [x] Penerima terlihat sebagai email/identitas terbaca dan saldo; jumlah, alasan internal, serta pesan opsional dikelompokkan jelas.
- [x] Alasan internal tetap hanya untuk Admin; judul/isi pesan opsional tetap divalidasi sebagai pasangan dan bukan otomatis disalin dari alasan.
- [x] Pemberian massal menampilkan lingkup penerima, jumlah, progres berhasil/gagal/sisa, dan tindakan lanjut; hasil per penerima tersedia tanpa dump panjang.
- [x] Respons hilang individual/massal/penyesuaian/pengaturan dipulihkan sebagai operasi yang sama, termasuk setelah menutup panel/reload; tidak membuat posting atau batch ganda.
- [x] Penyesuaian menampilkan sumber dan hasil tertaut; posting baru terpisah dan pembelian asal tetap final, bukan refund/edit ledger lama.
- [x] Blokir transaksi dan pembekuan akses mempunyai tindakan/dampak berbeda; pembukaan pembekuan memerlukan login baru dan sesi lama tetap dicabut.
- [x] Merchant Atlas dan pengaturan global memakai section sesuai tugas; token/koneksi/konfirmasi akun sama, konflik versi, serta efek hanya pada transaksi baru tetap jelas.
- [x] Setelah simpan/batal/hasil, sasaran dan konteks pencarian dapat dibuka kembali termasuk rantai Transaksi → Pengguna → Pemberian → Pengguna → hasil Transaksi.
- [x] Konfirmasi aksi berisiko, pending, hasil belum pasti, dan sukses tetap tersedia dekat tindakan; tidak ada hasil penting yang hanya hidup di toast.

## Verifikasi

Typecheck/build dan seleksi relevan dari `admin-credit-grant.spec.ts`,
`zz-admin-credit-batch.spec.ts`, `credit-adjustment.spec.ts`,
`account-restriction.spec.ts`, `admin-settings.spec.ts`, `credit-purchase.spec.ts`,
serta `admin-operations.spec.ts` untuk rantai kembali. Ikuti [matriks](../verification.md),
termasuk pengujian aksi nyata pada stack sintetis, bukan screenshot saja.

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Mutasi/pemulihan/finalitas/pembatasan/konfigurasi | 16/16 tanpa skip | `/tmp/opencode/ux-10-browser.log` |
| Typecheck/build, navigasi dan visual/keyboard | lulus; axe terang/gelap 360/768/1440, batal/fokus konfirmasi | `docs/evidence/ux-dashboard/10/after/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-09 selesai sebelum tiket ini.

Pemberian menampilkan ringkasan penerima/jumlah/pesan dan tautan kembali setelah
hasil; jumlah+alasan internal menjadi section tersendiri. Lingkup batch dan
jumlah per penerima terlihat sebelum mulai; hasil rinci tetap sekunder. Form
penyesuaian memisahkan penerima/delta, dasar koreksi dan pemeriksaan pembayaran.
Blokir dan pembekuan memiliki penjelasan dampak serta konfirmasi dengan sasaran;
batal mengembalikan fokus tanpa mutasi. Pengaturan dan Merchant Atlas memakai
section tugas, bantuan token terverifikasi tetap tidak mengarang prosedur portal.
Pemulihan key/version dan ledger tidak diubah. Suite mutasi/hasil hilang,
finalitas dan rantai kembali akan dijalankan pada stack sintetis.

Selesai 4 Desember 2026. Suite 8 file lulus 16/16: pemberian diam/pesan,
saldo besar/negatif, key sama setelah respons hilang dan reload, batch snapshot
berhalaman, penyesuaian sumber final, blokir/freeze/login baru, versi konflik dan
tarif publik. Rantai investigasi kini benar-benar melakukan pemberian sebelum
kembali. Capture form/hasil/pengaturan enam kombinasi tema/viewport diperiksa;
token/secret tidak difoto. Build/typecheck lulus; tidak ada perubahan backend.
