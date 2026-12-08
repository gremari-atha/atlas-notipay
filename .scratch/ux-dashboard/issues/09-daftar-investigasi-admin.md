# UX-09: Daftar dan investigasi Admin

Status: ready-for-agent
Progres: selesai
Blocked by: 06, 08

## Hasil

Admin memindai Transaksi, Pengguna, Audit, dan masalah operasional, lalu memeriksa
sumber tanpa mengulang pencarian dari awal.

## Cakupan dan titik masuk

`web/src/components/admin-operations.tsx`, `operational-list.tsx`, bagian
pencarian/detail baca di `account-restriction.tsx`, route Admin terkait, dan
`web/src/lib/admin-operations.ts`. Tindakan mutasi ditangani UX-10.

## Checklist penerimaan

- [x] Transaksi/Pengguna/Audit/hasil operasional menggunakan tabel desktop dan item mobile dengan kolom identitas, waktu, status, nominal/progres sesuai objek, dan aksi.
- [x] Ringkasan Admin tetap fokus metrik/masalah; detail nominal/audit panjang tidak kembali memenuhi halaman awal.
- [x] Nama/email/jenis/status menjadi informasi primer; ID mentah dan snapshot tetap tersedia di rincian. Label aksi/hasil audit berbahasa Indonesia, kode asli dapat dilihat/disalin; fallback kode belum dikenal tetap jujur.
- [x] Filter/paging efektif berada dalam URL pada daftar investigasi yang disentuh; kontrol dan hasil sinkron setelah Back/reload. Cursor API tetap opaque dan tidak memberi total/sorting palsu.
- [x] Alur Transaksi → Pengguna → Transaksi → hasil semula mempertahankan filter/halaman; sumber koneksi/webhook/audit bisa ditelusuri tanpa return URL eksternal.
- [x] Filter tindakan audit menyediakan pilihan terbaca untuk kode yang didukung dan akses kode tepat di lanjutan; pencocokan backend tetap.
- [x] Kondisi koneksi, webhook retry vs gagal final, pekerjaan terjadwal, dan batch tidak diberi interpretasi kesehatan/heartbeat yang tidak didukung data.
- [x] Loading/gagal/kosong/retensi dibedakan; diagnostik tersanitasi tetap ada dan tidak membocorkan secret.

## Verifikasi

Typecheck/build, `admin-operations.spec.ts`, baca/navigasi
`account-restriction.spec.ts`, `retention.spec.ts`, dan `navigation.spec.ts`
relevan. Buktikan perjalanan antarobjek, deep link dan error per daftar, serta
render pada skala data panjang. Ikuti [matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Daftar/URL/paging/investigasi/retensi | 16/16 tanpa skip | `/tmp/opencode/ux-09-browser.log` |
| Typecheck/build dan visual/keyboard | lulus; axe, tiga viewport, Admin terang/gelap | `docs/evidence/ux-dashboard/09/after/lists/`, `09/after/admin/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-08 selesai sebelum tiket ini.

Transaksi, Pengguna, Audit, Koneksi, Run webhook Admin, pekerjaan dan batch memakai
tabel/item berlabel. Rincian diagnostik tetap dapat dibuka. Audit mendapat
label tindakan/hasil Indonesia, kode asli+alasan di disclosure, pilihan kode
yang diketahui dan input kode tepat lanjutan; kode tidak dikenal tetap eksplisit.
Tidak ada nama sasaran yang ditebak dari ID jika endpoint tidak menyediakannya.

OperationalList menyimpan filter/cursor efektif dalam URL untuk tiga route
investigasi Admin, memakai prefix per kelompok di Operasional agar tidak saling
menimpa. Filter baru menghapus cursor; reload cursor tunggal dilabeli halaman
lanjutan, bukan nomor halaman palsu. Pengguna menyimpan q/user/cursor dan hasil
per halaman, tanpa menggabungkan daftar tak terbatas. Tes Back/reload/cursor,
perjalanan antarobjek, keadaan baca/retensi dan tiga viewport sedang dijalankan.

Selesai 4 Desember 2026. Suite final 16/16 lulus. Cursor/reload/Back memakai
fixture transport khusus; perjalanan objek, pembatasan dan retensi memakai stack
sintetis nyata. Screenshot daftar diperiksa: nominal rata kanan, identitas
panjang membungkus, item mobile berlabel. Tidak ada klaim data/provider live.
