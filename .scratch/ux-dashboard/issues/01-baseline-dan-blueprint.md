# UX-01: Baseline dan blueprint pelaksanaan

Status: ready-for-agent
Progres: selesai
Blocked by: —

## Hasil

Baseline runtime dan susunan halaman disepakati sebagai acuan sebelum kode
diubah. Ikuti [spec](../spec.md) dan [protokol tracking](../implementation.md).

## Cakupan

- Periksa sumber terkini terhadap audit awal; catat perbedaan yang memengaruhi spec.
- Petakan tugas/primer/sekunder untuk Ringkasan, Transaksi, Merchant, Kredit,
  Integrasi, dan Admin. Sketsa berupa susunan section/kolom desktop dan mobile,
  bukan prototype aplikasi atau redesign warna/font.
- Siapkan data sintetis representatif dan baseline screenshot pada stack uji.
  Panduan token memakai sumber yang telah diperiksa; bila cara memperoleh token
  belum dapat dibuktikan, batasi bantuan pada pengertian/penyimpanan aman dan
  catat batasnya, bukan membuat langkah provider yang diasumsikan.

## Checklist penerimaan

- [x] Inventaris halaman, sumber komponen, dan perbedaan terhadap audit dicatat.
- [x] Blueprint section/kolom dan aksi utama untuk seluruh kelompok halaman tersimpan sebagai lampiran tiket ini; dapat dibaca tanpa menjalankan prototype.
- [x] Fixture mencakup data berisi/banyak, kosong, error, Merchant arsip/koneksi bersama, saldo negatif, serta pembayaran aktif/final.
- [x] Baseline alur/visual yang dapat direproduksi tercatat; keterbatasan lingkungan tidak dianggap sebagai hasil lolos.
- [x] Tidak ada keputusan terbuka yang menghalangi UX-02/03; perubahan arah besar disampaikan untuk persetujuan.

## Verifikasi

Gunakan [matriks](../verification.md). Tiket ini tidak mengubah aplikasi dan tidak
mewajibkan build ulang hanya untuk sketsa Markdown. Runtime baseline memakai
harness terisolasi; catat smoke/perintah yang benar-benar dijalankan.

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Baseline runtime dan blueprint, 4 Desember 2026, `f08ab47` + pengaturan direktori bukti | 7/7 browser lulus; typecheck lulus | `/tmp/opencode/ux-01-baseline-retry.log`, `/tmp/opencode/ux-01-typecheck.log`; [blueprint](../blueprint.md); `docs/evidence/ux-dashboard/01/before/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol. HEAD masih `f08ab47`, sama dengan audit;
perubahan awal hanya dokumen UX yang dibuat pada sesi sebelumnya. Docker tersedia.

Selesai 4 Desember 2026. Perintah: `UX_EVIDENCE_ROOT=../docs/evidence/ux-dashboard/01/before ADMIN_EVIDENCE_STAGE=before TEST_SINGLE_STAGE=1 node web/scripts/test-stack.mjs user-dashboard.spec.ts admin-operations.spec.ts`.
Percobaan pertama dihentikan timeout tool 120 detik, bukan kegagalan aplikasi;
stack uji milik percobaan itu dibersihkan. Rerun dengan batas 30 menit lulus
7/7 tanpa skip, termasuk axe/overflow Pengguna, dan build/typecheck Docker.
Inspeksi screenshot Transaksi desktop dan Operasional mobile sesuai baseline.
