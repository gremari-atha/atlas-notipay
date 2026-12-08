# 04: UI sumber koneksi Admin dan penanda pemilik internal

Status: ready-for-agent
Progress: complete-offline

**What to build:** Pilihan dedicated/internal, pencarian dan pemilihan eksplisit, konfirmasi dan status, serta penanda pada koneksi pemilik tanpa hak reconnect Admin.

**Blocked by:** 03 — Pembuktian settlement dan sesi satu koneksi.

- [x] Pemilihan/batal tidak mengubah konfigurasi sampai disimpan; respons hilang dapat dipastikan dengan baca ulang.
- [x] Sesi tidak siap, sumber terkunci, pemulihan melalui pemilik, dan perpindahan dedicated jelas.
- [x] QRIS dipilih terpisah dengan batas verifikasi yang jujur; token tidak ditampilkan.
- [x] Typecheck/build, browser terarah, serta review mobile/desktop/keyboard lulus.

## Comments

Pilihan dedicated/internal, pencarian eksplisit/cursor/konfirmasi dan status
internal selesai. Reconnect tetap pemilik; warning tampil pada kartu koneksi.
Browser terdampak 5 lulus; run akhir internal 1 lulus dengan build/typecheck,
keyboard Enter/ArrowDown/Tab, error pencarian, cancel, respons PUT hilang,
settlement biasa/Kredit, lock aktif, recovery fixture, serta kembali dedicated
existing. Screenshot 360/1440 ditinjau dan axe/overflow lulus. Rincian:
`docs/atlas-shared-verification.md`.
