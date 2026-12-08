# Seluruh dashboard kontekstual — 4 Desember 2026

Status: penerapan dan verifikasi selesai. Belum dipush/dideploy.
Pelaksanaan: [spec dan progres](../.scratch/dashboard-merchant-contextual/spec.md).

## Riwayat keputusan

1. UX-01–11 menyelesaikan pemeriksaan teknis, tetapi review pengguna menilai UX 2/10:
   padat, seperti dokumentasi, aksi sulit ditemukan, disclosure tabel merusak layout.
2. Dibuat tiga prototype interaktif menggunakan fixture tanpa mutasi nyata.
3. Pengguna memilih **Dashboard A** untuk orientasi awal dan **Merchant kartu B**
   untuk konfigurasi milik pengguna. Transaksi tetap cocok untuk tabel.
4. Detail Merchant disepakati **dialog baca-saja**, bukan form atau kumpulan pintu
   edit. Tambah/edit disepakati **halaman sendiri** karena data cukup banyak.
5. Form ber-box diterima. Semua section harus punya batas visual: garis + judul
   + jarak untuk detail; box untuk kelompok form. Tidak perlu kotak bertingkat
   atau garis di setiap field.
6. Pengguna menyetujui prototype untuk diterapkan ke kode nyata dan meminta riwayat.
7. Pengguna menegaskan penerapan **seluruh halaman dashboard**, bukan hanya
   Dashboard/Merchant. Keputusan permukaan lain didelegasikan berdasarkan pola ini.

Keputusan ini menggantikan komposisi Dashboard/Merchant dalam catatan UX sebelumnya,
bukan membatalkan pengaman yang sudah terbukti. Referensi: Atlas Dashboard, `_ref/preview-dashboard-dark.png`,
dan prototype yang sudah direview. Arsip: branch `prototype/dashboard-merchant-approved`,
commit `a72eb60614a139dd30777bd5d9c985a4ff38871d` (lokal, tidak dipush).

## Desain produksi

- `/dashboard`: tiga metrik awal, lima pembayaran terbaru, ringkasan Merchant,
  aksi utama Buat pembayaran, serta kondisi perlu tindakan bila memang terjadi.
  Angka memakai summary server seluruh waktu, bukan menjumlah pratinjau.
- `/merchant`: kartu ringkas, pencarian/status, Detail dan `⋮` per Merchant.
- `/merchant/baru`, `/merchant/:id/edit`: form per halaman; empat box identitas,
  QRIS/koneksi, pengaturan pembayaran, Webhook. Validasi tetap di server dan
  angka rentang dikirim exact, tanpa konversi Number.
- Detail Merchant: baca-saja, bagian identitas, pembayaran, Webhook, koneksi
  dipisahkan garis; edit merupakan navigasi eksplisit.
- Arsip dan rotasi secret adalah tindakan terpisah. Detail tidak menghasilkan,
  menampilkan ulang, atau merotasi secret. Pemulihan token tetap di Koneksi provider.

Desain finansial tidak diganti oleh mock prototype. Penerapan lintas halaman:

| Konteks | Permukaan yang dipilih |
| --- | --- |
| Transaksi Pengguna/Admin, Audit, kegagalan webhook, posting Kredit | Tabel responsif; satu detail/diagnostik dibuka terpisah, tidak memperbesar baris |
| Merchant dan Koneksi provider | Kartu konfigurasi; detail baca-saja dan tindakan token/secret terpisah |
| Transaksi detail | Halaman ber-URL; hasil/tindakan utama di depan, rincian/diagnostik kontekstual |
| Kredit | Saldo + tab Beli/Riwayat/Mutasi, draft/intensi tidak ikut unmount |
| API key | Daftar, dialog buat singkat, secret sekali tampil terpisah dan terlindungi |
| Notifikasi/Akun | Pratinjau/identitas ringkas, isi panjang/tugas keamanan lewat dialog |
| Operasional Admin | Satu area kerja terpilih, bukan empat daftar panjang serentak |
| Pemberian/batch/penyesuaian Kredit, Merchant Atlas, Pengaturan | Halaman kerja khusus dengan box per kelompok; riwayat/diagnostik bukan form inline |
| Onboarding dan buat pembayaran | Halaman form khusus; input opsional tetap jelas, bantuan tidak mendominasi |

## Pengaman yang dipertahankan

Auth/loader server, error bukan data kosong, QRIS lokal/validasi server, penguncian
QRIS/koneksi/outlet selama transaksi aktif, koneksi bersama/identitas persisten,
`AKUN SAMA`, secret sekali tampil, error hasil belum pasti, arsip tanpa kehilangan
riwayat, bilangan exact, navigasi kembali internal, seluruh semantik pembayaran/Kredit.

## Hasil verifikasi

Snapshot konfirmasi lulus **86/86 tes browser**, tanpa gagal/skip, dalam 8,3 menit.
Sesudah PostgreSQL benar-benar dihentikan, **3/3 tes outage** lulus dalam 1,2 menit:
sesi tidak dianggap tamu, checkout tidak membocorkan navigasi platform, dan tarif
tidak dikarang ketika sumber data gagal. Build produksi, typecheck, dan
`git diff --check` lulus. Tidak ada retry otomatis untuk menyamarkan kegagalan.

Capture terbaru: [`evidence/contextual-dashboard/confirmed/`](evidence/contextual-dashboard/confirmed/)
(263 gambar fixture); mencakup 360/768/1440 px, tema terang/gelap untuk matriks
Pengguna/Admin utama, plus keadaan form/detail/hasil. Audit axe pada capture
yang diuji tidak menemukan pelanggaran WCAG A/AA; pemeriksaan overflow lulus.
Inspeksi akhir memeriksa Dashboard ringkas, detail/editor Merchant, filter dan
tabel Admin, serta hasil pemberian/penyesuaian tanpa form selesai di depannya.

Log run lokal: `/tmp/opencode/contextual-confirmed.log`; build:
`/tmp/opencode/contextual-production-build.log`. Regresi backend tambahan
`go test -timeout 30m ./...` juga lulus, termasuk suite integrasi `atlas-notipay/tests`
(1.501,365 detik); log `/tmp/opencode/contextual-go-tests-rerun.log`.
Hasil backend terpisah dari hitungan browser di atas.

Percobaan browser pertama terhenti oleh batas waktu proses 120 detik saat setup;
bukan kegagalan skenario atau bukti kelulusan. Diulang dengan batas proses yang
memadai. Tidak menghitung skenario yang diskip sebagai verifikasi.

## Matriks penerapan dan verifikasi

Seluruh baris tercakup regresi gabungan yang lulus dan inspeksi capture. Batas
pengujian fixture versus provider live dijelaskan di bawah.

| Halaman | Penerapan | Pengaman / bukti yang diperiksa |
| --- | --- | --- |
| Dashboard Pengguna | Tiga metrik, lima transaksi, ringkasan Merchant, definisi dalam dialog | Summary seluruh waktu, saldo exact, masalah aktual, error bukan kosong |
| Merchant | Kartu, menu sekunder, detail baca-saja, tambah/edit route sendiri | QRIS teks/gambar, shared connection, angka >2^53, arsip, simpan/batal/fokus/filter |
| Koneksi provider | Kartu, detail/diagnostik dan ganti token kontekstual | Token tersamar, `AKUN SAMA`, identitas persisten, insiden masih terbuka |
| Transaksi Pengguna | Tabel, filter sesuai kebutuhan, detail ber-URL, form khusus | Paging/Back, retry intent, snapshot historis, biaya sekali, bukti owner-only |
| Kredit | Tab beli/pembelian/mutasi; mutasi berupa tabel | Draft owner-scoped, hash/Back, intent tak pasti, nominal pokok versus Kode unik |
| API key | Dialog buat singkat; daftar + identitas kontekstual | Secret sekali tampil, blocker navigasi, pencabutan, respons hilang |
| Kegagalan webhook | Tabel run, detail upaya terpisah | Gagal final versus retry, retensi, link ke transaksi |
| Notifikasi | Pratinjau ringkas, dialog pesan panjang | Baca bukan pemulihan layanan, polling, paging, objek diarsipkan/hilang |
| Akun | Identitas dalam box, tugas password lewat dialog | Email tidak diedit, reset mengeluarkan sesi lama |
| Onboarding | Kelompok form ber-box, bantuan token kontekstual | Verifikasi email, QRIS, tidak menyatakan koneksi teruji saat simpan |
| Ringkasan Admin | Metrik + perhatian + detail nominal terpisah | Summary platform bukan subset tabel, Kredit bukan dana pencairan |
| Transaksi Admin | Tabel dan halaman investigasi; snapshot/bukti/event terpisah | Read-only, posting/penyesuaian terpisah, kembali ke hasil semula |
| Operasional | Tab area kerja dengan batas visual, tabel tiap area | URL filter/cursor/area, diagnostik tersanitasi, error bukan kosong |
| Audit | Tabel, alasan/kode dalam dialog | Kode tindakan tepat, alasan lengkap, link sumber |
| Pengguna Admin | Tabel pencarian, area detail terpisah dari hasil | Blokir versus beku, konfirmasi, intent/retry, riwayat berhalaman |
| Pemberian Kredit | Pilih penerima di tabel, form khusus berkelompok | Penerima exact, pesan opsional, idempotensi, respons hilang/reload |
| Batch Kredit | Halaman khusus penerima/form/progres; hasil/riwayat kontekstual | Snapshot tetap, resume gagal, retry tanpa duplikasi |
| Penyesuaian Kredit | Tabel pembelian, pemeriksaan asal, form berkelompok | Finalitas expired, deduplikasi bukti, posting baru, bukan refund |
| Merchant Atlas | Halaman form ber-box | QRIS/koneksi terkunci, akun sama versus koneksi baru, kontak historis |
| Pengaturan global | Form ber-box, riwayat kontekstual | Tarif exact, versi stale, alasan audit, transaksi lama tidak berubah |

## Catatan implementasi

- `ContextPanel` memakai dialog bernama dan menjaga anak tetap mounted untuk
  draft/recovery. Diagnostik Admin tanpa draft boleh unmount. Filter di dalam form
  tetap disclosure lokal agar input masih termasuk submit form yang sama.
- Section form memakai box; detail Merchant memakai separator eksplisit 1px.
- Operasional memilih satu area; pilihan area serta filter/cursor disimpan di URL.
- Secret Merchant hanya melalui menu tersendiri; tutup/Escape/backdrop tidak
  membuang secret yang belum ditutup eksplisit atau respons yang sedang diproses.
- Tidak ada perubahan backend, kontrak provider, otorisasi, atau deploy.
- Prototype sudah diamankan di branch arsip; kode fixture, konfigurasi Vite
  terpisah, dan script `prototype:ux` dikeluarkan dari perubahan produksi.

### Run antara (bukan penerimaan akhir)

- Pengguna/Merchant awal: 14 lulus, 5 gagal. Selain penyesuaian locator dialog,
  konfirmasi token ternyata masih di belakang modal; dipindahkan ke dalam modal.
- Admin awal: 12 lulus, 5 gagal, 1 capture visual tidak dijalankan. Perubahan
  interaksi dialog membutuhkan close eksplisit sebelum tindakan di halaman induk.
- Dua run paralel sempat berbagi direktori artefak dan menyebabkan `ENOENT` trace;
  `TEST_RESULTS_ROOT` sekarang memisahkan hasil, bukan mengganti logika aplikasi.
- Regresi gabungan pertama: 81 lulus, 3 gagal, 1 capture visual opt-in diskip.
  Dua kegagalan adalah judul Merchant lama pada tes navigasi; satu tes masih
  mencoba klik salin link di belakang dialog teknis. Locator/urutan diperbaiki.
- Inspeksi screenshot awal: tabel ringkasan desktop terlalu memecah tanggal;
  Merchant digabung ke kolom pembayaran dan waktu diberi lebar minimum. Form
  Merchant mempertahankan min/max sejajar seperti prototype yang disetujui.
- Bantuan batas gambar/QRIS dipindahkan ke konteks bantuan; petunjuk wajib singkat
  tetap di dekat kontrol, validasi dan perilaku decoder tidak diubah.
- Pemeriksaan lanjutan menambahkan browser Back/Forward pada detail Pengguna
  Admin, URL tab Operasional, separator detail Merchant 1px di dua tema, dan
  perlindungan Escape/Back secret Webhook. Form pemberian/penyesuaian yang sudah
  berhasil tidak ditampilkan lagi sebagai form nonaktif di depan hasil.
- `go test ./...` melampaui timeout bawaan 10 menit saat suite HTTP sedang
  menyiapkan database per skenario, bukan assertion domain yang gagal. Diulang
  dengan `go test -timeout 30m ./...`; seluruh paket bertes lulus, termasuk suite
  integrasi yang selesai dalam sekitar 25 menit. Tidak ada perubahan backend.
- Run tambahan baru menemukan dua kesalahan pada assertion yang baru ditambahkan:
  label alasan masih `Alasan internal`, bukan `Alasan pembatasan`; klik tab yang
  sudah aktif tidak mengubah pilihan/URL. Tes kini benar-benar berpindah tab dahulu.
  Rerun terarah keduanya lulus **2/2**; Back/Forward detail akun terbukti pulih.
- Percobaan lintas halaman dengan capture Admin aktif: **81 lulus, 5 gagal**.
  Dua kegagalan di atas dan satu assertion URL Merchant tanpa query sudah
  diperbaiki. Dua lainnya mengungkap urutan tes: pengisian login dimulai sebelum
  halaman tujuan siap, serta Back dari navigasi dokumen diuji sebagai navigasi
  internal. Tes menunggu judul login dan menguji blocker internal maupun
  `beforeunload` secara terpisah. Tahap outage belum berjalan pada percobaan ini
  karena harness berhenti setelah tahap normal gagal; tidak dihitung sebagai lulus.
- Inspeksi visual menambahkan batas box pada filter investigasi dan keadaan API
  key kosong, serta mencegah hasil audit pendek pecah per huruf. Bukti percobaan
  sebelumnya tetap tersimpan; run konfirmasi memakai direktori terpisah.
- Rerun pemulihan lulus **3/3**: login invalid, sesi gagal/habis, dan secret Webhook
  (Escape, Back internal, batal reload, reload yang diizinkan, pengiriman nyata
  ke receiver fixture). Tidak ada pelemahan assertion status HTTP atau isi secret.

### Reproduksi verifikasi akhir

```sh
npm --prefix web run typecheck
npm --prefix web run build
git diff --check
TEST_SINGLE_STAGE=1 TEST_OUTAGE_GREP=. ADMIN_EVIDENCE_STAGE=after \
  TEST_RESULTS_ROOT=test-results/contextual-confirmed \
  UX_EVIDENCE_ROOT=../docs/evidence/contextual-dashboard/confirmed \
  node web/scripts/test-stack.mjs
go test -timeout 30m ./...
```

Typecheck, build produksi, pemeriksaan whitespace, browser 86/86, outage 3/3,
dan regresi backend lulus pada snapshot konfirmasi. Direktori
artefak tiap percobaan terpisah; indeks capture ada di
[`evidence/contextual-dashboard/README.md`](evidence/contextual-dashboard/README.md).

### Batas verifikasi

- API/PostgreSQL/worker yang diuji nyata, tetapi transport email/Google/provider
  dan receiver Webhook memakai fixture terkontrol. Bukan verifikasi provider live.
- Capture visual dan audit aksesibilitas otomatis membantu pemeriksaan teknis;
  bukan persetujuan UX baru dari pengguna atau jaminan audit aksesibilitas manual.
- Tidak ada push/deploy. Perubahan kerja sebelumnya tetap dipertahankan; arsip
  prototype lokal bukan commit hasil produksi ini.
