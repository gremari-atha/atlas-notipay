# 17: Pemulihan pengiriman webhook

**What to build:** Pengguna memperbaiki URL, merotasi secret, serta mengirim ulang event lama dari dashboard tanpa mengubah event asli atau menggandakan hasil pembayaran.

**Blocked by:** 16 — Webhook bertanda tangan dengan retry otomatis.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 33, 99–100; Implementation Decisions 4 dan 11.

- [x] Pengaturan Merchant menyediakan perubahan URL dan rotasi secret; respons baru dapat digunakan integrator, sedangkan readback konfigurasi rutin menyamarkan rahasia.
- [x] Percobaan yang baru dimulai memakai URL/secret terbaru dengan body/event ID asli. Request yang telah terkirim tidak dianggap dapat ditarik kembali atau ditandatangani ulang di penerima.
- [x] Jika URL dihapus saat run aktif, tidak ada request ke tujuan lama; run dapat memakai URL baru dalam sisa deadline tanpa tambahan waktu otomatis.
- [x] Kirim ulang manual dari event tersimpan membuat run baru maksimal satu jam, termasuk event yang awalnya tidak mempunyai URL. Tidak ada backfill otomatis karena perubahan konfigurasi.
- [x] Operasi manual idempoten dan mencegah run aktif identik berlebihan akibat klik ganda/request bersamaan. History membedakan run otomatis dan manual dengan event yang sama.
- [x] Replay event lama menggunakan timestamp pengiriman baru sehingga signature dapat diverifikasi tanpa mengubah waktu kejadian/status snapshot.
- [x] Replay, rotasi, atau pergantian URL tidak mengubah status transaksi, saldo, deduplikasi provider, atau biaya.
- [x] UI menjelaskan hasil, konfigurasi belum lengkap, dan run aktif. Backend mengotorisasi pemilik, bukan hanya menyembunyikan tombol.
- [x] Tes HTTP/PostgreSQL serta endpoint penerima membuktikan rotasi saat retry, penghapusan URL, event lama, idempotensi replay, dan tidak ada efek finansial tambahan; browser membuktikan alur perbaikan lengkap.

## Comments

### Implementasi — 2026-11-14

- Baseline bersih `7625b8fa931dabe774668876c1477fdae2975258`; Pengguna menyetujui seam HTTP Go + PostgreSQL nyata + worker/penerima/provider/waktu terkontrol, serta browser melalui stack nyata. Suite penuh akhir memakai `make test GO_TEST_TIMEOUT=60m` sesuai permintaan Pengguna, tanpa mengubah default Makefile.
- Endpoint sesi pemilik `POST /api/v1/dashboard/transactions/{id}/events/{eventId}/replay` mengotorisasi event dan pembayaran, memerlukan Origin tepat serta Idempotency-Key. Lock pemilik yang sama dengan mutasi konfigurasi mengecek freeze dan menserialisasi intent. Migrasi 015 menyimpan asal run (`automatic`/`manual`) dan key→event/run secara persisten; retry key lama tetap merujuk run lama sesudah selesai/deadline/restart. Key berbeda memakai run aktif yang sama, termasuk otomatis, tanpa reset upaya/deadline; key sama untuk event lain 409.
- Replay tanpa run aktif membuat jendela satu jam dari waktu replay, termasuk event lama tanpa URL, memakai worker/signature event tersimpan yang sama. Riwayat menambah `kind`, `active` menurut jam server, dan kesiapan URL/secret terkini; tidak ada mutasi pembayaran, ledger, atau konsumsi provider. Konfigurasi tidak di-backfill dan request yang sudah terkirim tetap memakai signature lamanya.
- Detail transaksi menyediakan link perbaikan Merchant, antrean konfigurasi belum lengkap, penjelasan hasil/batas jendela dan run aktif, serta tombol kirim ulang dengan key stabil saat respons hilang. UI tidak menyimpan secret di storage/loader. Run otomatis dan manual dibedakan. Readback konfigurasi tetap tersamar, rotasi tetap memakai implementasi tiket 16.
- Red→green dibuktikan pada endpoint replay (405), coalescing run otomatis (201 alih-alih 200), metadata dashboard, dan browser callout konfigurasi yang belum ada. `go test -race ./tests -run '^TestWebhook' -count=1 -timeout=15m` lulus **15 tes**: termasuk lima tes recovery baru untuk event berusia 24 jam/tanpa URL, konkurensi, window/key, otorisasi/Origin/arsip/blokir/freeze, snapshot/biaya/ledger/deduplikasi provider tetap, dan konfigurasi diganti saat receiver in-flight.
- Browser terarah `node web/scripts/test-stack.mjs webhook.spec.ts` lulus **2 sebelum restart + 2 sesudah restart + 1 outage**: antrean tanpa URL, perubahan URL melalui form, receiver salah secret (401), rotasi dan signature diterima (204), respons replay sengaja dihilangkan lalu retry key sama tanpa run tambahan, body/ID/saldo/status tetap, secret sekali tampil, riwayat otomatis, Axe, viewport 360/1440. Ini bukan bukti layanan pihak ketiga atau pembayaran Shopee live.
- Dokumentasi README, OpenAPI 0.17.0, dan `docs/webhooks.md` menjelaskan pemulihan/idempotensi/konfigurasi/in-flight dan batas klaim. Lint OpenAPI valid dengan dua pengecualian lama (`no-empty-servers`, `security-defined`), **33 warning lama**. `make check` serta diff whitespace lulus.
- Review Standards awal: **0 temuan actionable**. Review Spec awal menemukan key intent yang hilang ketika polling history gagal dan komponen replay di-unmount. Tes browser gabungan membuktikan red: respons POST hilang → GET history 503 → worker menyelesaikan run → history pulih, tombol konfirmasi hilang. Perbaikan mempertahankan child/intent sambil menyembunyikan history stale saat error, bukan membuang event terakhir. Browser terarah diulang dan lulus sebelum/sesudah restart + outage; konfirmasi tetap memakai key lama dan tidak menambah run sesudah delivery selesai.
- Review Standards ulang sesudah perbaikan: **0 temuan actionable**; mempertahankan child tersembunyi menyimpan intent tanpa state abstraction tandingan, dan regresi browser memakai seam yang disetujui.
- Review Spec ulang sesudah perbaikan: **0 temuan actionable**; seluruh acceptance criteria diperiksa terhadap implementasi backend, migrasi, UI, fixture, tes dan dokumentasi, termasuk intent yang bertahan ketika polling riwayat gagal.
- Full suite akhir `make test GO_TEST_TIMEOUT=60m` **lulus** setelah perbaikan review: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **738,918 detik**), **43 tes browser sebelum restart + 43 sesudah restart + 1 outage = 87 eksekusi**. Harness membersihkan container/network/volume project tes. Log lokal: `/tmp/opencode/atlas-notipay-17-full-test.log`.
