# Verifikasi penghapusan provider — 2026-12-08

GoPay menjadi satu-satunya provider aktif sesuai [ADR 0004](adr/0004-gopay-satu-satunya-provider.md).
Adapter/codec/replay ShopeePay, login/cookie/perangkat, token manual, ekstensi,
pilihan UI, dan endpoint rotasi token dihapus. Migrasi 029 menolak provider baru
selain GoPay tanpa menghapus riwayat instalasi lain. Fixture QRIS lintas issuer
tetap dipertahankan dengan CRC aslinya; bukan deklarasi dukungan provider tersebut.

## Hasil pada source akhir

- `go test -race ./internal/... -count=1`: 64 tes lulus.
- Seluruh 213 fungsi tes HTTP/PostgreSQL pada source akhir lulus dengan race
  detector. Daftar `Test*` dari `tests/*_test.go` diurutkan menurut file lalu dibagi
  menjadi tiga kelompok tidak tumpang tindih, masing-masing 71 fungsi; setiap
  kelompok dijalankan dengan `go test -race ./tests -run '^(nama1|nama2|...)$'
  -count=1 -timeout=30m`. Ketiga proses keluar 0 (sekitar 615–623 detik).
- 42 fungsi tes HTTP/PostgreSQL terpilih dengan race detector: lulus. Mencakup
  migrasi/history, onboarding, integer int64, ownership, koneksi bersama, reconnect,
  fencing, OTP ambigu/crash, refresh CAS, pembelian Kredit, notifikasi, kontrak
  integrasi dan event immutable. Pola pemilihan:

  ```sh
  go test -race ./tests -run '^(TestGoPayOnly|TestFirstMerchant|TestOnboarding|TestMerchantSetup|TestMerchantReads|TestMerchantManagement|TestAtlasMerchant|TestCreditPurchase|TestCreditAdjustmentConcurrentResolution|TestNotification|TestProviderSession|TestGoPay|TestMidtransContract|TestIntegrationProjection)' -count=1 -timeout=25m
  ```

- `go test -race ./tests -run '^(TestSettlement|TestIntegratedBatchGrant)' -count=1 -timeout=15m`:
  seluruh skenario settlement dan batch integrasi terpilih lulus, termasuk
  deduplikasi setelah reconnect, rollback, stale lease, serta restart.
- Tes guard API key, dashboard saldo negatif, dan rollback penyesuaian Kredit
  juga diuji ulang dan lulus setelah klien tes dihubungkan ke fixture koneksi.
- `TEST_SINGLE_STAGE=1 node web/scripts/test-stack.mjs`: 86 tes browser lulus,
  satu capture visual Admin opt-in dilewati. Stack dan kredensial tes disposable;
  worker sintetis memakai sesi GoPay yang benar-benar disimpan terenkripsi.
- `node --test tests/deployment.test.mjs tests/capacity/provider.test.mjs`:
  lima tes lulus. Profil beban kapasitas penuh tidak diulang.
- `go vet ./...`, web typecheck/build, dan staged whitespace check: lulus.
- Audit source `cmd`, `internal` non-test, dan `web/src`: tidak ada referensi
  ShopeePay aktif. Dependensi binary produksi tidak memuat adapter/codec yang
  dihapus atau adapter sintetis. Scan pola secret berkeyakinan tinggi pada
  penambahan staged: tidak menemukan kecocokan; bukan audit kebocoran menyeluruh.

## Koreksi selama verifikasi

Run awal menemukan fixture token terenkripsi yang tidak memenuhi constraint,
assertion audit yang masih menghitung simpan token lama, selector konfirmasi UI
lama, klien tes yang belum terhubung ke fixture koneksi, dan reserialisasi fixture
yang membulatkan integer besar melalui float64.
Fixture kini membuat envelope sebenarnya dan memakai `UseNumber`; batas nominal
serta int64 maksimal diuji ulang melalui HTTP. Seluruh assertion settlement,
deduplikasi, namespace sumber, dan penguncian transaksi aktif tetap dipertahankan.
Run browser awal juga mengalami timeout dashboard; pengulangan terfokus dan
suite browser akhir lulus tanpa mengubah source dashboard atau melonggarkan tes.
Run lengkap pada snapshot awal dihentikan setelah cleanup server sintetis macet
akibat assertion endpoint token yang sudah dihapus; hasil snapshot tersebut tidak
dianggap lulus. Tes notifikasi terkait lulus pada source akhir.

## Batas

Tidak ada login/OTP/pembayaran provider asli, restart stack live, penerapan
migrasi live, atau perubahan data GoPay untuk verifikasi source ini. Pemilik
melaporkan login/transaksi GoPay berhasil; refresh setelah logout sebenarnya
tetap belum diverifikasi live. Migrasi lama serta riset/catatan uji terdahulu
dipertahankan sebagai sejarah, bukan dukungan operasional.
