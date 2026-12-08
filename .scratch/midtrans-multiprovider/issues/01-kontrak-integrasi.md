# 01 — Kontrak integrasi v1 bergaya Midtrans

Status: ready-for-agent
Progress: implemented-offline; contract-and-race-tests-passed

Spec: [rencana](../spec.md), §3. Dependensi: tidak ada.

Implementasikan serializer khusus integrasi, order ID unik per Pengguna,
read/order lookup/list, error datar dan webhook transaksi selaras. Pertahankan
snapshot, HMAC, idempotensi, proyeksi dashboard dan status internal.

Seam pengujian yang disepakati spec: HTTP integrasi + database/worker, representasi
transaksi dan event durable. Menangkap kontrak/isolation/retry; bukan bukti provider live.

Selesai: contoh payload, OpenAPI dan panduan sesuai; fixture status/uang/waktu,
conflict concurrent, replay immutable, dan dashboard tetap lulus.

## Comments

2026-12-05: serializer, order uniqueness/lookup, error datar, list dan webhook
skema 2 terpasang. Tes HTTP raw mencakup historical no-order bound retry dan
waktu settlement konsisten lintas GET/list/retry/event. Regresi race terfokus
lulus; regresi menyeluruh terakhir dicatat di `docs/multiprovider-verification.md`.
