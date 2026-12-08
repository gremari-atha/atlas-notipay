# 05 — Adapter transaksi GoPay Merchant

Status: ready-for-agent
Progress: verified-offline; GoPay-Merchant-wire-awaiting-authorized-live-test

Spec: §4.4. Dependensi: 02.

Gunakan source MerchantID/YURIPAY sebagai hipotesis wire, bukan bukti live.
Parser strict ID/nominal minor-unit/mata uang/status/kanal/waktu/scope; pagination
lengkap dan bounded. Tidak ada fallback gross/net, timestamp invalid atau hasil
parsial. Target live GoPay Merchant satu outlet, bukan mengganti target GoBiz.

Seam: adapter Fetch/Search + worker. Selesai: fixture multi-page/errors/unknown/
overflow/ID panjang/race settlement dan isolasi provider; provenance terdokumentasi.
