# 02: Pemilihan Admin dan pembelian Kredit melalui koneksi internal

Status: ready-for-agent
Progress: complete-offline

**What to build:** Kandidat koneksi Admin, sumber Merchant Atlas, konfirmasi/alasan/audit, kesiapan dan pembelian Kredit dengan guard freeze serta retry lama.

**Blocked by:** 01 — Hubungan koneksi internal dan invariant data.

- [x] Kandidat terbatas hanya melalui sesi Admin; tidak mengungkap kredensial/feed.
- [x] Simpan atomik memvalidasi pemilik/sumber/scope dan melarang perpindahan saat aktif.
- [x] Freeze pemilik menghentikan pembelian baru, bukan retry atau settlement aktif.
- [x] Tidak membuat koneksi kedua; endpoint auth tidak memperluas hak reconnect.
- [x] Tes otorisasi, audit, kesiapan, dan retry lulus.

## Comments

Endpoint kandidat internal/dedicated, source policy, save atomik dengan audit
details dan revalidasi sesi setelah wait selesai. Scope/owner/konfirmasi diperiksa
ulang; owner tetap asli. Bukti dan hasil regresi: `docs/atlas-shared-verification.md`.
