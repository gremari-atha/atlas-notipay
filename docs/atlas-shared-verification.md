# Bukti verifikasi koneksi internal Merchant Atlas

Tanggal: 2026-12-09. Lingkup: implementasi offline; **bukan** cutover development/
produksi atau sertifikasi pembayaran GoPay live. Panduan operasi:
[atlas-shared-connection.md](atlas-shared-connection.md).

## Bukti dan kriteria penerimaan

Tes hubungan baru berada pada `tests/atlas_shared_connection_test.go`:

| Kriteria spec §9 | Bukti |
| --- | --- |
| Migrasi aditif / dedicated lama / byte event dan ledger | `MigrationPreservesDedicatedHistory`; migrasi 030 diterapkan ulang di DB disposable dengan data dedicated dan pembayaran. |
| Isolasi pemilik dan identity immutable | `AuthorizationPrivacyAndSwitch`; penulisan SQL lintas Pengguna dan perubahan pemilik koneksi ditolak. |
| Admin, Origin, API key, owner palsu, sesi habis | `CandidatesGuardsReadinessAndAudit`, `AuthorizationPrivacyAndSwitch`, `SaveRevalidatesAdminAfterWaiting`. |
| Tidak ada koneksi/token kedua | Hitung row sebelum/sesudah assignment; browser menghitung endpoint auth Admin nol dan koneksi pemilik tetap satu. |
| Batal / respons simpan hilang | Browser memilih tanpa simpan, membatalkan, memilih lagi, lalu kehilangan respons PUT setelah backend commit; reload menemukan hubungan asli. |
| Total bersamaan dan satu polling | `AllocatesAndSettlesAcrossKindsOnce`; satu job dan satu fetch melayani pembayaran biasa dan Kredit. |
| Konsumsi bukti lintas jenis / fee dan Kredit tepat | `RefreshAndCrossKindEvidenceReuse`, `AllocatesAndSettlesAcrossKindsOnce`; pemilik koneksi dipotong fee 50, pembeli lain mendapat pokok 10.000 saja; restart/retry tidak menggandakan posting. |
| Refresh bersama dan stale worker difencing | `RefreshAndCrossKindEvidenceReuse`; satu refresh, dua pembayaran sukses; reconnect pemilik membuat hasil worker lama tidak berlaku. |
| Freeze dan accepted retry/settlement | `FreezeAndSaveSerializeWithCreation`, `AllocatesAndSettlesAcrossKindsOnce`, `AuthorizationPrivacyAndSwitch`; blokir pembayaran biasa berbeda dari freeze. |
| Switch/create commit ordering | `SourceSwitchAndCreateCommitOrder`; source gate ditahan sampai creation terbukti menunggu, creation memakai sumber baru setelah commit; urutan sebaliknya menolak switch. |
| Settlement menunggu ledger bersamaan dengan owner create | `SettlementDoesNotDeadlockOwnerCreation`; worker memegang koneksi, create memegang row pemilik, lalu keduanya selesai setelah lock ledger dilepas. |
| Metadata saat aktif/outage; archive Merchant bukan koneksi | `CandidatesGuardsReadinessAndAudit` dan regresi `TestAtlasMerchantPreservesActiveSourceAndSnapshotsAndCanReconnectSameAccount`. |
| Privasi diagnostik permanen | Canary raw body tidak muncul pada koneksi, Merchant, dashboard, detail pembayaran, API integrasi, termasuk setelah detachment. |
| UI dedicated/internal/pemilik / mobile/desktop/keyboard | `web/tests/credit-purchase.spec.ts`, regresi `merchant.spec.ts` dan `provider-session.spec.ts`; screenshot 360/1440, tanpa overflow dan tanpa pelanggaran axe pada tag WCAG terpilih. |
| Batas QRIS dan live jujur | Validasi payload/CRC lama tetap berlaku. Scope sesi tidak membuktikan akun tujuan QRIS; tidak ditambah pemetaan identitas issuer yang belum terbukti. Konfirmasi Admin dan uji berizin sebelum penggunaan riil tetap wajib. |

Semua nama tes pada tabel pertama berawalan `TestAtlasSharedConnection`.
Kesiapan UI `reauth_required` memakai respons tampilan fixture, sementara penolakan
backend atas keadaan itu diuji terhadap database sebenarnya. Gangguan pencarian
dan respons hilang diinjeksi pada browser. Record pembayaran berasal dari provider
sintetis; proses worker, HTTP, enkripsi penyimpanan, dan database berjalan nyata.

## Eksekusi

- `go test -race ./internal/... -count=1 -timeout=10m`: **64 lulus** di 15 paket.
- Regresi HTTP/PostgreSQL terpadu dengan `-race`, pola
  `^(TestAtlasSharedConnection|TestCreditPurchase|TestAtlasMerchant|TestMerchantManagement|TestAccountRestriction|TestSettlement|TestProviderSession|TestGoPayOnly)`:
  **68 lulus**, timeout 25 menit.
- Sembilan skenario `TestAtlasSharedConnection` lulus melalui run terpadu dan
  penguatan terarah berikut, bukan satu klaim full-suite.
- Source switch dan revalidasi sesi setelah menunggu: **2 lulus**.
- Penguatan privasi/migrasi/freeze: **3 lulus**.
- Balapan settlement/owner create pada lock deterministik: **1 lulus**.
- Regresi kontrak/integrasi/audit/webhook dengan `-race`, pola
  `^(TestMidtransContract|TestIntegrationPayment|TestAdminOperationsReads|TestWebhookSettlementOutbox|TestWebhookReplayAndRotation)`:
  **42 lulus**, timeout 12 menit.
- Regresi browser `credit-purchase.spec.ts provider-session.spec.ts merchant.spec.ts`:
  **5 lulus**, termasuk kedua jenis settlement dan kembali dedicated existing.
- Perluasan browser picker, pembatalan, error pencarian, respons hilang, keyboard,
  recovery dan outlet tersimpan: **1 lulus** pada run terarah akhir.
- Build frontend produksi dan `npm run typecheck`: lulus di harness browser.
- `go vet ./...`: lulus.
- Parse YAML OpenAPI dan resolusi **527 referensi lokal**: lulus.
- `git diff --check`: lulus.

Tidak mengulang seluruh suite aplikasi/browser atau load test 1.000 transaksi;
gate di atas terarah pada perubahan keuangan dan jalur terdampak. Full release
gate tetap mengikuti kebijakan maintainer saat merge/rilis.

Screenshot picker dan sumber tersimpan ditinjau pada 360 dan 1440 piksel. Kontrol
panjang memakai native select; identitas pilihan ditulis kembali sebagai teks
yang membungkus. Header ditangkap dari posisi atas agar screenshot panjang tidak
menaruh navigasi di tengah formulir. Bukti sementara run browser ada di
`/tmp/opencode/atlas-shared-reviewed/initial/`; artefak dapat dibuat ulang oleh tes.

## Catatan desain dan perbaikan selama pengujian

- Sumber ditulis langsung pada singleton Merchant Atlas, tanpa ACL generik.
- Gate advisory `(193701,20)` diambil sebelum row pembeli: creation memakai shared,
  konfigurasi/restriction memakai exclusive. Tidak ada lock kedua atas pemilik
  internal setelah lock pembeli. Lock singleton lama tetap dipertahankan.
- Row Pengguna untuk creation/configuration/reconnect memakai `NO KEY UPDATE`:
  mutasi tetap terserialisasi, tetapi FK notifikasi settlement tidak membentuk
  siklus antara row Pengguna dan koneksi bersama.
- Audit sebelumnya hanya menerima hasil enum. Detail hubungan ditambah pada
  kolom JSON `details`, bukan dimasukkan ke `result` atau teks kredensial.
- Kandidat dibatasi 50 dengan cursor; pratinjau pemakaian 10 kode. Pergantian
  halaman membersihkan pilihan/konfirmasi agar nilai tersembunyi tidak tersimpan.
- Riwayat sharing immutable mempertahankan sanitasi diagnostik setelah lepas.
- Uji awal memakai deadline fixture yang tidak di-advance oleh `Poll`; diperbaiki
  dengan jalur produksi `AdvanceDeadlines`. Login browser tambahan menggunakan
  sesi Admin harness agar tidak bergantung pada counter TOTP yang sudah dipakai.
- Penanda sharing dipasang langsung pada kartu halaman koneksi pemilik, bukan
  hanya panel detail yang mungkin tidak dibuka.

## Tindakan manusia sebelum penerimaan riil

Belum dilakukan backup/cutover/login/OTP/pembayaran GoPay live, penggabungan
koneksi historis, commit, atau push. Setelah izin baru dan pemilik tersedia:
ikuti runbook, tunggu pembayaran sumber lama final, verifikasi QRIS/tujuan,
pilih koneksi existing, lalu periksa satu pembayaran pelanggan serta satu
pembelian Kredit dan posting-nya. Riwayat dua ID lama tidak dikonsolidasi.
