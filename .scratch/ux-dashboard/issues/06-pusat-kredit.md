# UX-06: Pusat Kredit dan penelusuran saldo

Status: ready-for-agent
Progres: selesai
Blocked by: 04

## Hasil

Pengguna membedakan beli Kredit, permintaan pembelian, dan perubahan saldo, lalu
menelusuri sumbernya tanpa halaman panjang atau kehilangan operasi belum pasti.

## Cakupan dan titik masuk

`web/src/routes/kredit.tsx`, `web/src/components/credit-purchase.tsx`,
`credit-history.tsx`, serta navigasi hash/tujuan kembali pada
`web/src/lib/payment-search.ts` dan breadcrumb bila diperlukan.
Ikuti [konvensi Kredit](../spec.md).

## Checklist penerimaan

- [x] Judul menjadi Kredit; saldo dan fungsi Kredit sebagai saldo layanan selalu jelas, termasuk saldo negatif.
- [x] Beli Kredit, Riwayat pembelian, dan Mutasi Kredit dipisah; hash `#isi`, `#pembelian`, `#riwayat` serta `/kredit` default sesuai spec. Tautan lama dan Back/reload membuka section yang benar.
- [x] Draf dan intent dimiliki state yang bertahan lintas tab; hasil belum pasti tetap dapat dipulihkan sesudah pindah tab/reload, tanpa pembelian ganda.
- [x] Nominal cepat Rp10.000/Rp25.000/Rp50.000/Rp100.000 melengkapi input manual; batas/kelipatan sekarang tetap; jumlah Kredit dan penambahan Kode unik dijelaskan, total final dari server.
- [x] Riwayat pembelian menampilkan jumlah Kredit, total bayar, tanggal, status, detail; muat berikutnya tetap sesuai kontrak dan tidak memberi total global palsu.
- [x] Mutasi menampilkan jenis, +/− Kredit, saldo sesudah, tanggal, sumber; Pemberian kredit bukan Pembelian kredit. Batas 100 posting tetap disebut jelas.
- [x] Penyesuaian terpisah tertaut ke asal dan status transaksi asal tetap final; bantuan jangan membayar ulang sebelum pasti mudah ditemukan.
- [x] Tujuan kembali detail memulihkan section asal dengan validasi internal ketat; hash/query eksternal atau tidak dikenal tidak menjadi redirect bebas.
- [x] Kosong awal, pembelian tidak tersedia, gagal baca, dan hasil belum pasti tidak tampil sebagai saldo nol/sukses palsu.

## Verifikasi

Typecheck/build, `credit-purchase.spec.ts`, `credit-adjustment.spec.ts`,
`user-dashboard.spec.ts`, serta navigasi yang berubah. Uji hash lama, tab setelah
respons hilang, reload, saldo besar/negatif, asal posting, dan kembali dari detail.
Ikuti [matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Tab/hash/intent dan pembelian/mutasi/sumber | 11/12 awal; run perantara 1/3 dan 2/3; probe 0/1; final 2/2 tanpa skip | `/tmp/opencode/ux-06-browser.log`, `ux-06-rerun.log`, `ux-06-final.log`, `ux-06-hash-debug.log`, `ux-06-store.log` |
| Typecheck/build dan visual/keyboard | lulus; axe/overflow terang/gelap 360/768/1440, panel width dan keyboard | `docs/evidence/ux-dashboard/06/complete/user/`, `06/verified/purchases/`; `/tmp/opencode/ux-06-build.log` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-05 selesai sebelum perubahan ini.

Halaman Kredit memakai tab Base UI dengan hash eksplisit. State pembelian berada
di luar panel dan panel keepMounted; intent tidak dibuat ulang saat tab berubah.
Draf nominal biasa disimpan terpisah di sessionStorage per owner; intent belum
pasti tetap prioritas, memakai key lama setelah reload. Nominal cepat memakai
ToggleGroup, input manual dan batas server tidak berubah.

Riwayat pembelian berupa tabel/item dengan return internal `#pembelian`; mutasi
menjelaskan jenis perubahan dan batas 100 posting, sumber dan penyesuaian tetap.
Allowlist kembali hanya ditambah hash Kredit yang eksplisit. Suite lintas alur,
tab/Back/reload/clipboard serta penyesuaian sedang dijalankan.

Run awal 11/12 lulus. Penyesuaian menemukan pergantian hash native pada dokumen
yang sama tidak memperbarui subscription router; kini tab juga mendengar
hashchange/popstate. Inspeksi visual juga menemukan registry tabs terbaru memakai
selector orientasi yang tidak sesuai versi Base UI proyek: panel terjepit di
samping tab. Selector disesuaikan ke `data-orientation`; assertion arah flex
dan lebar panel ditambah supaya axe/overflow saja tidak memberi rasa aman palsu.
Hasil final menunggu rebuild dan rerun seluruh sumber tersebut.

Probe terarah mengonfirmasi URL `#pembelian` tetapi tab Beli masih terpilih;
hasil tetap merah setelah listener awal. Mirror state/effect dihapus dan hash
browser kini dibaca melalui `useSyncExternalStore`, dengan snapshot SSR tetap
default agar hidrasi konsisten. Probe sementara dihapus; assertion tab terpilih
dipertahankan sebagai regresi. Rerun akhir berjalan.

Selesai 4 Desember 2026. Final 2/2 lulus termasuk hash pada dokumen sama,
penyesuaian/saldo negatif/sumber dan suite Pengguna lengkap. Pembelian/intent
dan navigasi lulus pada run sebelumnya dengan selector final. Bukti tiga tab
diinspeksi; kegagalan perantara dipertahankan jujur, tanpa klaim provider live.
