# Diagnostik GoPay dan log worker

Label **Gangguan sementara** adalah kondisi feed, bukan kesimpulan bahwa sesi
logout. `last_failure=incomplete` berarti parser/pencarian tidak dapat membuktikan
hasil lengkap. Diagnostik menjelaskan penyebab tanpa melonggarkan aturan
pencocokan pembayaran. Log kegagalan aktif
tanpa flag debug tambahan.

Koreksi setelah [probe live berizin](../research-docs/gopay-live-pagination-diagnosis.md),
2026-12-09: `total` dipakai sebagai jumlah record terfilter merchant/waktu, bukan
panjang array mentah. Pencarian selesai saat identitas unik terfilter mencapai
total, sebelum API mengulang record awal pada offset setelah akhir. Halaman
pendek saja tidak cukup; `[]`/null sebelum total terpenuhi tetap gagal. Alasan
baru dan kegagalan halaman lanjutan tetap dicatat tanpa hasil parsial.

## Setelah image baru dideploy

Pastikan API, worker, dan web memakai release yang memuat patch ini. Tidak perlu
reset database, mengganti kunci enkripsi, atau menghubungkan akun ulang. Tidak ada
migrasi baru. Pengecekan tetap hanya berjalan selama ada transaksi aktif, mengikuti
jadwal/backoff yang sudah ada; membuka halaman atau membaca log tidak memanggil
provider.

```sh
docker compose -f compose.production.yaml logs --since=15m --tail=100 worker
docker compose -f compose.production.yaml logs --follow --tail=50 worker
```

Contoh ilustratif, bukan hasil request provider asli:

```text
level=WARN msg="provider feed check failed" provider=gopay connection_id=<ID-KONEKSI> failure=incomplete reason=transactions_missing http_status=200 response="..."
```

Gunakan `connection_id` untuk menghubungkan log dengan kartu koneksi. Nilai ini
bukan nomor akun provider atau ID transaksi. `response` berisi JSON ringkasan aman,
bukan body asli. Dengan logger default, ringkasan tersebut ditulis sebagai string
JSON yang di-escape. Kegagalan feed dicatat saat percobaan terjadi; bila hasilnya
kalah lease/version fence, log percobaan tetap ada tetapi status database tidak
ditimpa hasil lama.

## Arti alasan

| `reason` | Makna |
| --- | --- |
| `transactions_missing` | Daftar transaksi tidak tersedia; bukan dianggap null/kosong. Null eksplisit adalah halaman tanpa record, bukan bukti total terpenuhi. |
| `from_missing`, `transactions_object`, dan kombinasi field/type lain | Field wajib tidak tersedia atau jenis nilainya tidak sesuai. |
| `from_mismatch` / `size_mismatch` | Offset / ukuran halaman berbeda dari request. |
| `json_invalid` / `root_not_object` / `schema_invalid` | Body bukan JSON valid / bukan object / tidak dapat didekode sesuai kontrak. |
| `response_too_large` / `page_too_large` | Batas respons atau halaman terlampaui. |
| `record_invalid` | Struktur record tidak sesuai, bukan alasan untuk memaksa settlement. |
| `http_unauthorized` | HTTP 401; worker bisa mencoba refresh sesuai aturan sesi. |
| `http_throttled` / `http_unavailable` / `http_unexpected` | HTTP 429 / 408 atau 5xx / status lain (termasuk 403); lihat `http_status`. |
| `transport_dns` / `transport_tls` / `transport_timeout` / `transport_canceled` / `transport_failure` | Gangguan DNS, verifikasi sertifikat, timeout, pembatalan, atau transport lain. |
| `response_read_failed` | Pembacaan body terputus. |
| `search_*` | Batas waktu/record/halaman atau pagination tanpa progres pada pencarian lintas halaman. |
| `total_missing` / `total_string` / `total_out_of_bounds` | Total wajib integer dalam batas pencarian. |
| `search_total_changed` / `search_total_missing` | Total tidak konsisten atau hilang selama scan; retry tanpa kandidat parsial. |
| `search_empty_before_total` | `[]`/null diterima sebelum seluruh record terfilter ditemukan. |
| `search_coverage_exceeds_total` | Identitas unik dalam scope/window melebihi total provider. |
| `search_record_invalid` / `search_record_conflict` | ID/merchant/waktu tidak bisa divalidasi, atau data ID yang sama berubah antarhalaman. |
| `session_decrypt_failed` | Worker tidak bisa membuka envelope; periksa kunci API/worker tanpa mencetak atau menggantinya. |
| `session_decode_failed` | Envelope terbuka tetapi format sesi tidak dapat digunakan. |
| `session_refresh_failed` / `session_reauth_required` | Refresh gagal sementara / pemilik perlu autentikasi ulang. |

Ringkasan mencatat kategori Content-Type (`json`, `html`, `text`, `other`,
`missing`, atau `unavailable`), tipe root, tipe empat field yang dikenal,
offset diminta dan angka pagination
dalam batas 0–10000. Angka di luar batas hanya ditandai `outside_bounds`, tidak
dicetak. Jumlah record hanya dicetak sampai 100. Header mentah, pesan provider,
URL/query/cursor, nama, identitas akun, token, OTP, nominal dan isi record tidak
dicatat. Error transport/dekripsi tidak dicetak mentah.

Log `provider search failed` kini juga mencatat `http_status`, `page_number`,
`requested_from`, `record_count`, `new_id_count`, `invalid_id_count`,
`covered_count`, `expected_total`, dan `response_total`. Nilai total -1 berarti
belum tersedia/di luar batas. Tidak mencetak cursor, record atau identitas provider.

Kode lama seperti `transactions_null`, `total_changed`, `page_empty_nonterminal`,
dan `page_exceeds_total` dapat masih terlihat pada snapshot historis sampai
diganti/expired; adapter baru tidak lagi mengeluarkannya.

Log `provider session refreshed` berarti sesi baru tersimpan, **bukan feed sehat**.
Log `provider feed recovered` hanya keluar setelah commit hasil feed lengkap
membersihkan kegagalan sebelumnya, termasuk setelah reconnect. Poll sukses rutin tidak
menghasilkan log per detik; kegagalan mengikuti backoff yang sudah ada. Retensi
stdout mengikuti pengaturan logging deployment, terpisah dari retensi database.

## Di dashboard

**Koneksi → Detail koneksi → Diagnostik koneksi** menampilkan status HTTP, alasan
yang sama beserta label Indonesia, dan ringkasan tersanitasi. Pada koneksi yang
pernah dipakai Merchant Atlas, body tetap disembunyikan untuk melindungi pembeli
lain; kode alasan dan status HTTP tetap terlihat. Rincian struktural tersedia
di log worker milik operator. Snapshot diagnostik database mengikuti retensi tujuh
hari; snapshot identik tidak memperpanjang retensi. Feed sukses mengganti alasan
gagal lama, tetapi tidak memalsukan keberhasilan transaksi pembayaran.

Verifikasi lokal menggunakan server HTTP sintetis dan PostgreSQL disposable:

```sh
go test -race ./internal/provider/... ./internal/payment/... -count=1
go test -race ./tests -run '^TestGoPay(FeedDiagnostics|WorkerSession)' -count=1 -timeout=5m
TEST_SINGLE_STAGE=1 node web/scripts/test-stack.mjs provider-session.spec.ts merchant.spec.ts
```

Tes otomatis tersebut tidak melakukan login/OTP/pembayaran GoPay asli. Probe
feed lokal berizin terpisah tercatat pada dokumen diagnosis live di atas.

## Hasil verifikasi patch — 2026-12-09

### Koreksi total terfilter setelah diagnosis live

- `go test -race ./internal/... -count=1`: 144 tes lulus, termasuk count
  terfilter vs array mentah, deduplikasi/konflik identitas, tepat 100/200 record,
  batas jendela wire, invalid/missing total dan halaman lanjutan gagal.
- Suite HTTP/PostgreSQL diagnostik terpilih lulus dengan race detector, termasuk
  larangan settlement saat total belum terpenuhi dan pemulihan tepat sekali.
  Suite sesi, koneksi bersama Atlas, settlement, dan notifikasi yang lebih luas
  juga lulus (`TestGoPayFeed|TestGoPayWorkerSession|TestProviderSessionWorker|TestProviderSessionGoPay|TestAtlasShared|TestSettlement|TestNotification`).
- Dua tes browser `provider-session.spec.ts` lulus, termasuk label
  `search_empty_before_total`, privasi sesi, dan layout mobile/desktop.
- Typecheck, `go vet ./...`, pemeriksaan whitespace, dan lima tes Node
  deployment/provider kapasitas lulus. Build web dijalankan oleh stack browser.
- Probe live read-only berizin dengan kode koreksi: window awal yang sebelumnya
  gagal dan window luas masing-masing lengkap dalam satu GET. Tidak ada OTP,
  refresh, transfer nyata, atau deployment produksi. Lihat ledger bukti pada
  dokumen diagnosis live.

### Patch diagnostik awal (sebelum koreksi pagination)

- `go test -race ./internal/... -count=1`: 99 tes lulus, termasuk respons null,
  field hilang/salah tipe, HTML 200, pagination berubah, HTTP error, DNS/TLS/timeout,
  batas pencarian, dan penanda rahasia yang wajib tidak muncul dalam log.
- 34 fungsi tes HTTP/PostgreSQL terpilih lulus dengan race detector:
  `-run '^(TestGoPayFeedDiagnostics|TestGoPayWorkerSession|TestProviderSessionWorker|TestProviderSessionGoPay|TestAtlasShared|TestSettlement|TestNotification)'`.
  Tes diagnostik akhir diulang setelah penambahan log pemulihan setelah reconnect.
- Empat tes browser pada `provider-session.spec.ts` dan `merchant.spec.ts` lulus,
  termasuk alasan kegagalan yang dibaca kembali dari API dan dialog mobile/desktop.
- Typecheck/build web, `go vet ./...`, pemeriksaan whitespace, dan lima tes Node
  deployment/provider kapasitas lulus. Suite backend/browser penuh tidak diulang.
