# Blueprint pelaksanaan UX-01

Baseline sumber: `f08ab47`, 4 Desember 2026; sama dengan audit. Perubahan awal
sebatas dokumen UX dan pilihan direktori screenshot tes agar bukti lama tidak
ditimpa. Backend/API tidak berubah.

## Susunan yang menjadi acuan implementasi

| Area / sumber `web/src/` | Desktop: urutan primer dan aksi | Mobile / rincian |
| --- | --- | --- |
| Ringkasan (`routes/dashboard.tsx`, `components/dashboard-summary.tsx`) | Judul+Buat pembayaran; perhatian jika ada; saldo; tiga metrik; lima pembayaran | Susunan sama, ringkasan item alih-alih tabel lebar; definisi metrik di rincian |
| Transaksi (`components/payment-history.tsx`, `payment-list.tsx`) | Judul+aksi; Merchant/Status/Periode; jenis+filter tepat lanjutan; chip aktif; tabel; paging | Filter membungkus; item identitas → nominal/status → Merchant/waktu → detail |
| Buat/detail (`components/payment.tsx`) | Form singkat; hasil/status/total/tautan; waktu; rincian biaya; teknis | Satu kolom, copy manual fallback; checkout tetap mandiri |
| Penyiapan (`routes/onboarding.tsx`) | Identitas/kontak; QRIS/koneksi; lanjutan; simpan+langkah berikut | Section, bukan wizard; default lanjutan tetap dikirim; error membuka kelompok |
| Merchant (`components/merchant-management.tsx`) | Cari nama/kode+arsip; Nama/Kode/Kondisi/Koneksi/Aksi; satu editor terpilih | Item ringkas; rincian/webhook dibuka pada item; fokus kembali ke tombol edit |
| Kredit (`routes/kredit.tsx`, `components/credit-*`) | Saldo; navigasi Beli/Riwayat/Mutasi; isi section terkait | Navigasi membungkus, state form tidak ikut unmount; hash lama dipertahankan |
| Koneksi/key (`components/provider-connection.tsx`, `api-key.tsx`) | Kondisi/pemakai/dampak/tindakan; daftar key; buat key ketika diminta | Diagnostik dan ID sekunder; secret sekali tampil tetap khusus |
| Pesan/webhook (`components/notification.tsx`, `webhook-history.tsx`) | Filter/belum dibaca; item ringkas; tujuan; rincian upaya | Isi penuh dapat dibuka keyboard, status pengiriman dibedakan dari pembayaran |
| Admin (`components/admin-operations.tsx`, `operational-list.tsx`) | Perhatian dan metrik; toolbar; tabel investigasi; detail; kembali | Item berlabel, teknis disclosure; URL menyimpan filter efektif |
| Admin mutasi (`components/admin-credit-*`, `credit-adjustment.tsx`, `account-restriction.tsx`, `atlas-merchant.tsx`, `global-settings.tsx`) | Sasaran/saldo; field wajib; opsional; dampak; aksi; hasil | Section semantik; draf finansial tetap hidup ketika panel ditutup |

## Fixture dan bukti

- `user-dashboard.spec.ts`: akun sintetis, kosong awal, 12 pembayaran, sepuluh
  halaman Pengguna, error baca, desktop/mobile dan axe terang/gelap.
- `admin-operations.spec.ts`: ringkasan, transaksi, kredit, batch, operasional;
  konteks kembali, filter cursor, pending/error/kosong/retensi.
- Data variasi tambahan telah tersedia melalui `merchant.spec.ts` (koneksi
  bersama/arsip/>100), `dashboard.spec.ts` (saldo negatif melalui settlement
  worker), serta fixture harness (pembayaran pending/expired dan penyesuaian).
  Ini inventaris fixture, bukan klaim seluruh suite tersebut sudah dijalankan.
- Screenshot runtime baseline diarahkan ke `docs/evidence/ux-dashboard/01/before/`;
  data/urutan tugas pada capture setelah perubahan harus mengikuti suite yang sama.
  Secret tidak ditangkap. Baseline yang gagal harus dicatat, bukan diakui lulus.

## Batas panduan token

`research-docs/shopeepay-merchant-transaction.md` menjelaskan token pada request,
bukan prosedur resmi mendapatkan token. Tidak ada langkah portal terkini yang
terverifikasi pada audit ini. Bantuan UI akan menjelaskan fungsi token akun QRIS,
penyimpanan aman, akun sama, serta bahwa simpan bukan tes akses. Prosedur mengambil
token provider tidak akan dikarang atau dipublikasikan sebagai panduan resmi.

Tidak ada perubahan arah desain atau kontrak yang memerlukan keputusan pengguna
untuk UX-02/03. Komponen bersama mengikuti Base UI/shadcn yang sudah dipakai repo.
