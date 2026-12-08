# 09 — Verifikasi offline menyeluruh

Status: ready-for-agent
Progress: complete-offline; full-race-browser-restart-and-retention-passed

Dependensi: 01–08. Spec: §6.

Jalankan tes Go/race HTTP/PostgreSQL, adapter fixture, frontend typecheck/build
dan browser. Pertahankan invariants settlement/Kredit/expiry/dedup/replay. Catat
perintah, hasil dan keterbatasan. Tidak boleh mengakses provider atau credential
asli; test browser hanya aplikasi lokal dengan provider fixture.

## Comments

2026-12-05: internal race 234 tes lulus; HTTP/PostgreSQL fokus integrasi/sesi/
restriction lulus, browser terfokus lulus sebelum/sesudah restart. Regresi penuh
Go/race/browser terakhir lulus. Temuan cookie scope, UI containment, OTP
consumption/crash, guard sesi dicabut dan fixture egress didokumentasikan pada
`docs/multiprovider-verification.md`. Run sebelum perbaikan fixture berpotensi
mencoba provider dengan token palsu; tidak memakai kredensial nyata dan tidak
dihitung sebagai bukti live.

Hasil akhir: `go test -race ./... -count=1 -timeout=45m` lulus (paket tes
PostgreSQL/HTTP 1.706 detik); internal run terbaru 234 tes lulus. Browser penuh
86 lulus/1 opt-in skip sebelum restart, 86 lulus/1 opt-in skip sesudah restart,
3 tes retensi lulus. Typecheck/build/vet/diff check serta referensi OpenAPI lulus.
Belum ada izin/credential asli atau pembayaran baru; login ShopeePay tetap
terhambat mekanisme device context sah dan GoPay Merchant belum terbukti live.
