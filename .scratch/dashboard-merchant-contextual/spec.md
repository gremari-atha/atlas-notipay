# Penerapan dashboard kontekstual yang disetujui

Status: ready-for-agent
Progres: implementasi seluruh halaman dan verifikasi selesai
Otorisasi: 4 Desember 2026, pengguna menyetujui prototype dan meminta penerapan
ke kode nyata dengan riwayat tercatat; berhenti hanya pada blocker/keputusan nyata.

## Dasar penerimaan

Pekerjaan UX-01–11 sebelumnya lulus pengujian fungsi, tetapi **ditolak pada review
UX pengguna**. Ini revisi arah, bukan bukti bahwa checklist lama memenuhi kebutuhan.
Prototype terisolasi kemudian direview dan disetujui: Dashboard A, Merchant kartu B,
detail baca-saja, halaman tambah/edit dengan box per kelompok, garis antarsection
detail. Lihat [catatan desain](../../docs/dashboard-merchant-contextual.md).

## Lingkup dan urutan

1. Rekam keputusan, arsipkan sumber prototype pada branch terpisah.
2. Implementasikan komposisi Dashboard A dengan data riil dan ringkasan server.
3. Merchant kartu, detail dialog baca-saja, menu kontekstual; tambah/edit route sendiri.
4. Pertahankan pengaman dan kemampuan lama, termasuk QRIS/upload, arsip, rotasi
   secret, koneksi bersama, penguncian transaksi aktif, bilangan exact, akses server.
5. Sesuaikan tes perilaku, jalankan build/typecheck dan regresi terarah tanpa skip;
   inspeksi visual/aksesibilitas, lalu catat hasil beserta batasan.

Koreksi lingkup oleh pengguna: **seluruh halaman dashboard Pengguna dan Admin**,
bukan hanya Dashboard/Merchant. Pola yang disetujui diterapkan menurut konteks tiap
halaman, tanpa memerlukan review prototype terpisah untuk setiap menu.
Backend, kontrak, finansial, otorisasi, dan deploy tidak termasuk lingkup.

## Penerimaan

- Tiga metrik awal: pembayaran aktif, pembayaran berhasil, saldo Kredit.
- Maksimal lima pembayaran terbaru dan ringkasan Merchant di bawah metrik.
- Masalah aktual tetap terlihat sebelum metrik, bukan disembunyikan dalam dialog.
- Definisi ringkasan serta nominal pokok/total tetap dapat ditelusuri secara kontekstual.
- Daftar Merchant tidak berisi form/disclosure; kartu punya Detail dan menu `⋮`.
- Detail menampilkan identitas/pembayaran/Webhook/koneksi baca-saja dengan garis.
- Tambah/edit dapat dibuka langsung melalui URL; daftar dan form tidak tampil bersamaan.
- Simpan/batal menjaga konteks daftar; input invalid tidak hilang dan field error terlihat.
- Secret hanya tersedia pada tindakan khusus, tidak pada detail, tidak disimpan ke storage.
- Bukti dan status penyelesaian harus berdasarkan hasil yang benar-benar dijalankan.
- Pengguna: Transaksi/detail/form, Kredit, Koneksi, API key, Webhook, Notifikasi,
  Akun, dan onboarding mengikuti hierarki serta pemisahan detail/tindakan/form.
- Admin: Ringkasan, Transaksi, Operasional, Audit, Pengguna, pemberian/batch/
  penyesuaian Kredit, Merchant Atlas, dan Pengaturan mengikuti pola yang sama.

## Comments

- Mulai penerapan 4 Desember 2026. Tidak mereset atau menimpa perubahan di luar lingkup.
- Verifikasi dan pointer branch prototype akan dicatat pada dokumen implementasi.
- Prototype disimpan di branch `prototype/dashboard-merchant-approved`, commit
  `a72eb60614a139dd30777bd5d9c985a4ff38871d`. Kode throwaway tidak dipromosikan.
- Implementasi mencakup seluruh matriks Pengguna/Admin pada dokumen riwayat,
  bukan hanya dua halaman awal. Route tambah/edit Merchant memakai data riil.
- Regresi gabungan pertama 81 lulus/3 gagal; kegagalan dan perbaikan dicatat,
  bukan dihapus dari riwayat. Verifikasi visual opt-in diperluas ke semua halaman
  Admin, tiga ukuran layar, kedua tema.
- Snapshot konfirmasi lulus 86/86 browser tanpa skip, lalu 3/3 outage database
  nyata. Build/typecheck/whitespace lulus. Bukti terbaru berada di
  `docs/evidence/contextual-dashboard/confirmed/` (263 capture fixture).
- Regresi backend `go test -timeout 30m ./...` lulus, termasuk suite integrasi.
  Percobaan awal timeout 10 menit tetap tercatat pada riwayat, bukan dihapus.
- Belum push/deploy. Kelulusan teknis ini tidak menggantikan penilaian UX pengguna
  atau verifikasi provider live.
