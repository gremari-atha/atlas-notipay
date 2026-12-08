# 03: Pembuktian settlement dan sesi satu koneksi

Status: ready-for-agent
Progress: complete-offline

**What to build:** Buktikan allocator, job/lease, refresh, settlement lintas jenis, dan privasi menggunakan satu koneksi asli; perbaiki hanya celah konkret.

**Blocked by:** 02 — Pemilihan Admin dan pembelian Kredit melalui koneksi internal.

- [x] Pembayaran biasa/top-up bersamaan mempunyai total aktif berbeda.
- [x] Bukti provider, fee, ledger, dan efek pembayaran diterapkan sekali ke pemilik yang benar.
- [x] Refresh/fencing/restart serta freeze/save/create tidak menyebabkan hasil parsial atau deadlock.
- [x] Pembeli/pemilik koneksi tidak memperoleh transaksi pihak lain lewat diagnostik.
- [x] Pengujian backend terarah dilaporkan.

## Comments

Allocator/worker/refresh/settlement tetap memakai satu ID, tanpa fork algoritma
finansial. Tes mencakup pembeli berbeda, replay record lintas jenis, restart,
refresh tunggal, stale worker sesudah reconnect, freeze dan source-save gate.
Urutan lock dijelaskan pada `docs/atlas-shared-verification.md`.
