# Blokir transaksi dan pembekuan akses akun

Pada UX Desember 2026, hasil pencarian memakai tabel desktop/item berlabel mobile.
Query/ID/cursor tetap dalam URL. Hasil pencarian tidak ditumpuk dengan detail
akun terpilih; kembali dan browser Back memulihkan area pencarian. Detail memperlihatkan perbedaan dampak kedua
pembatasan; dialog konfirmasi menyebut sasaran dan dampak sebelum mutasi. Batal
tidak mengirim perubahan dan mengembalikan fokus. Retry hasil belum pasti tetap
memakai operasi yang sama, bukan meminta konfirmasi untuk tindakan baru.
Identitas dan riwayat dibuka dalam dialog baca-saja. Lihat
[catatan UX](dashboard-merchant-contextual.md) untuk verifikasi terkini.

Admin → **Pengguna dan pembatasan akun** (`/admin/pengguna`) mencari email/ID,
memeriksa saldo/riwayat, lalu memilih tindakan dengan alasan internal wajib.
Blokir dan freeze adalah state terpisah; membuka salah satunya tidak membuka yang lain.

| Operasi | Blokir transaksi | Freeze |
| --- | --- | --- |
| Login baru | Diizinkan | `account_frozen` (403), password maupun Google |
| Sesi yang sudah ada | Tetap berlaku | Dicabut permanen; `unauthenticated` (401) |
| API key yang belum dicabut | Baca/riwayat tetap tersedia | Semua pemakaian ditolak `account_frozen` (403) |
| Pembayaran biasa baru, dashboard/API | `payments_blocked` (403) | Ditolak |
| Pembelian Kredit baru | Diizinkan, termasuk saldo nol/negatif | Ditolak |
| Retry pembayaran yang sudah commit | Status terbaru, snapshot/expiry asli | Ditolak oleh autentikasi/freeze |
| Halaman publik, polling, settlement, expiry, event/webhook aktif | Tetap berjalan | Tetap berjalan |

Unfreeze memungkinkan login baru dan penggunaan API key yang **belum dicabut**.
Sesi sebelum freeze tidak pernah hidup lagi. Freeze tidak mencabut API key secara
permanen, menghapus saldo/ledger, membatalkan pembayaran, atau mengubah snapshot.
Payload QRIS yang sudah dibagikan tidak dapat ditarik kembali.

## HTTP Admin

`POST /api/v1/admin/users/{id}/restrictions` memerlukan sesi Admin yang masih
berlaku, Origin tepat, dan `Idempotency-Key` (1–128 karakter Unicode, tidak kosong
atau mengandung karakter kontrol). Tidak menerima kredensial Pengguna/API key.

```json
{"action":"freeze","reason":"Pemeriksaan operasional"}
```

`action`: `block`, `unblock`, `freeze`, atau `unfreeze`. Alasan di-trim,
maksimal 1.000 byte UTF-8 tanpa karakter kontrol; jangan masukkan rahasia.
201 mengembalikan hasil tindakan baru; 200 memulihkan hasil immutable dengan
key/input sama. Hasil memuat ID, sasaran, tindakan, alasan, `changed`, kedua state
sesudah tindakan, dan waktu. Input berubah pada key sama menghasilkan
`idempotency_conflict` (409). Scope key adalah operasi pembatasan Admin, lintas
akun dan sesi Admin. Kegagalan validasi/rollback tidak mengikat key.

Key dan input yang sama setelah pembukaan pembatasan hanya mengembalikan hasil
lama, **tidak menerapkan ulang pembatasan**. UI mempertahankan intent di
sessionStorage saat respons tidak pasti dan sesudah reload, mengunci input sampai
retry dipastikan. Detail terkini dibaca ulang terpisah dari hasil tindakan lama.

`GET /api/v1/admin/users/{id}` memuat `restrictions`, hingga 100 tindakan terbaru,
serta identitas dan riwayat Kredit yang sudah tersedia. Audit dashboard mencatat
actor `admin`, action `account_block`/`account_unblock`/`account_freeze`/
`account_unfreeze`, sasaran, waktu, alasan, dan hasil. Tindakan yang mengulang state
yang sudah sama dicatat sebagai `unchanged`, tanpa notifikasi perubahan palsu.

## Atomisitas dan akses

Perubahan state, pencabutan sesi, hasil tindakan, audit, dan notifikasi perubahan
commit bersama. Retry serentak memakai satu identitas operasi. Notifikasi hanya
menjelaskan perubahan dan dampaknya, bukan alasan internal; notifikasi freeze
tetap tersimpan untuk dibaca setelah akses dibuka. Tautan inbox menuju dashboard.

Pembuatan pembayaran/top-up dan tindakan pembatasan mengunci baris Pengguna yang
sama. Pembuatan yang commit terlebih dahulu adalah transaksi aktif; perubahan
yang commit dahulu berlaku pada keputusan pembuatan. Backend memeriksa ulang
kredensial sesi/key **di bawah lock dan sebelum retry idempoten**, sehingga request
yang berhenti saat membaca body tidak memakai sesi yang dicabut selama
freeze/unfreeze, maupun key yang telah dicabut. Pemeriksaan ini tidak dipakai
pada worker atau akses token pembayaran publik.

## Bukti otomatis

- `go test -race ./tests -run '^TestAccountRestriction' -count=1 -timeout=15m`:
  matriks sesi/key/top-up/retry, state terpisah, seluruh sesi dicabut, restore,
  restart, race pembuatan/pembatasan dan sesi in-flight, rollback audit/notifikasi,
  idempotensi/konflik, serta settlement/top-up/expiry/webhook selama freeze.
- `node web/scripts/test-stack.mjs tests/account-restriction.spec.ts`: tindakan
  Admin, respons hilang/reload/retry, pesan penolakan pada form lama dan login,
  login baru sesudah unfreeze, pemulihan pembayaran, inbox, aksesibilitas/mobile.
- Suite penuh: `make test GO_TEST_TIMEOUT=90m`. Uji delivery lintas fitur lebih
  menyeluruh tetap bagian tiket 28. Provider/receiver uji bukan bukti Shopee live.
