# 11: Kelola beberapa Merchant dan koneksi bersama

**What to build:** Pengguna mengelola beberapa Merchant, berbagi Koneksi provider, memperbarui token, dan mengarsipkan konfigurasi tanpa merusak transaksi aktif atau riwayat lama.

**Blocked by:** 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 21–23, 28–31, 34–39; Implementation Decisions 4–7 dan 13. Perilaku dapat dibuktikan dengan provider uji; adapter live tiket 10 bukan prasyarat.

- [x] Dashboard Merchant mendukung daftar, tambah, edit yang diperbolehkan, dan arsip; dashboard Koneksi provider menampilkan koneksi yang dipakai bersama, readiness, serta waktu/hasil pengecekan terakhir.
- [x] Merchant baru dapat memilih koneksi milik akun yang sama atau membuat koneksi baru. Koneksi akun lain dan Merchant Atlas tidak dapat dipilih.
- [x] Beberapa Merchant dengan koneksi sama berbagi pekerjaan polling dan constraint Total pembayaran aktif; filter outlet kosong/terisi mengikuti aturan tepat yang disepakati.
- [x] Kode tetap dan unik; kode Merchant historis tidak didaur ulang. Nama/WhatsApp baru hanya memengaruhi snapshot transaksi yang dibuat kemudian.
- [x] QRIS, pemilihan koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif. Penguncian backend menutup race dengan pembuatan transaksi bersamaan.
- [x] Token untuk akun provider yang sama dapat diganti saat transaksi aktif tanpa membuat namespace atau menghapus konsumsi ID provider. Readback tetap menyamarkan token; perubahan membuka percobaan akses kembali.
- [x] Perubahan token bukan bukti pemulihan koneksi; hasil akses nyata/adapter menentukan kondisi pulih. Salah akun tidak dianggap rotasi identitas yang sah.
- [x] Arsip menolak pembayaran baru, mempertahankan proses transaksi aktif, dan tidak menutup dashboard meskipun Merchant terakhir diarsipkan.
- [x] Tes membuktikan dua Merchant satu koneksi, isolasi akun, filter outlet, collision total lintas Merchant, penguncian perubahan, snapshot historis, rotasi token, dan arsip ketika pembayaran masih aktif.

## Comments

### Implementasi — 2026-11-14

- Pengguna menyetujui seam HTTP Go + PostgreSQL nyata + worker/provider terkontrol dan browser melalui Caddy. Baseline sebelum implementasi: `9fab9b68689eb1b56816018ee9f555357c91be81`.
- `/merchant` menyediakan daftar/tambah/ubah/arsip dengan konfirmasi AlertDialog; `/koneksi` menampilkan keanggotaan Merchant per koneksi, kondisi dan waktu/hasil akses terakhir, diagnostik tersanitasi, serta rotasi token. Simpan/baca konfigurasi tidak melakukan validasi jaringan atau pembayaran percobaan. Mutasi sesi memerlukan Origin tepat, verifikasi/onboarding, dan akses tidak dibekukan; konfigurasi tetap dapat diperbaiki saat Kredit negatif atau transaksi diblokir.
- Penyimpanan bersama onboarding dan Merchant tambahan menggunakan helper transaksi yang sama. Pemilihan koneksi dibatasi owner/kind; koneksi Atlas/akun lain ditolak sebagai tidak ditemukan. Kode tetap unik termasuk arsip. QRIS/koneksi/filter terkunci selama pending maupun verifying melalui owner lock yang juga dipakai pembuatan pembayaran; snapshot historis dan namespace bukti lama tetap tidak berubah setelah sumber dapat diganti.
- Sharing memakai pekerjaan/alokasi per koneksi yang sudah ada, bukan loop baru per Merchant. Tes menegaskan collision Total pembayaran lintas pokok/Kode unik berbeda, satu fetch untuk dua Merchant, filter kosong menerima outlet tak bernama dan filter terisi menolak substring/nama kosong sampai ada kecocokan persis.
- Rotasi mengenkripsi token baru, menaikkan credential version dan job generation, mengosongkan lease/backoff dan membuka percobaan aktif kembali; hasil in-flight lama tidak dapat commit. ID koneksi dan konsumsi provider tidak berubah. Status simpan `untested` tidak mengklaim pulih; waktu/hasil akses sebelumnya tetap riwayat. `healthy` hanya setelah akses lengkap sungguhan. Notifikasi insiden/pulih tetap tiket komunikasi.
- Sesuai ADR 0001, kontrak provider belum memberikan identitas permanen otoritatif. Rotasi mewajibkan pernyataan akun sama (`same_account_confirmed: true`, UI ketik `AKUN SAMA`), bukan mengklaim verifikasi identitas. Akun berbeda memerlukan koneksi baru; pernyataan pengguna yang salah tidak dapat dibuktikan otomatis dengan kontrak saat ini. Batas ini juga dijelaskan kepada pengguna sebelum implementasi dan di README/UI.
- Review **Standards** memperbaiki tiga komposisi UI dan duplikasi penyimpanan. Review **Spec** menemukan daftar 100 record tanpa kelanjutan; ditambahkan cursor owner-scoped `(created_at,id)`, index dan pemuatan seluruh halaman untuk pengelolaan/pilihan Merchant. Regresi HTTP mencakup 100 arsip lama; browser membuktikan Merchant/koneksi ke-101 tetap dapat dikelola. Kedua reviewer memeriksa ulang dan tidak menemukan masalah tersisa.
- Tes terarah Merchant/onboarding: 50 hasil `-race` lulus. Browser manajemen: dua skenario lulus sebelum restart + dua setelah restart + satu outage; meliputi sharing, edit, sumber terkunci, masking/rotasi, arsip terakhir, riwayat, viewport 360px dan axe. Fixture bukan bukti token atau pembayaran Shopee live. OpenAPI lint preset minimal valid dengan warning metadata yang sudah ada.
- Regresi race edit/create, rotasi dengan hasil in-flight, dan retry/deduplikasi rotasi diulang tiga putaran: sembilan eksekusi `-race` lulus.
- Verifikasi akhir `make test` lulus penuh: Go vet, TypeScript, seluruh tes Go `-race ./... -count=1` (paket integrasi PostgreSQL 809,417 detik), dan browser 28 sebelum restart + 28 sesudah restart + 1 outage (57 eksekusi). Seluruh container/network/volume project tes terisolasi dibersihkan, tanpa mengubah deployment/data lokal. `git diff --check` lulus; OpenAPI valid dengan 40 warning metadata sebelumnya. Review Standards dan Spec setelah perbaikan tidak menyisakan temuan.
