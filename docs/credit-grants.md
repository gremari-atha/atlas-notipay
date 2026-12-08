# Pemberian Kredit individual (tiket 20)

## Tampilan UX Desember 2026

Pencarian penerima memakai tabel; identitas/riwayat dibuka dalam dialog baca-saja.
Form mengelompokkan jumlah dan alasan internal, terpisah dari pesan opsional.
Ringkasan sebelum submit menyebut email penerima, jumlah Kredit, serta ada/tidaknya
pesan inbox. Hasil persisten memiliki **Periksa Pengguna setelah pemberian**;
jika berasal dari investigasi, rantai kembali ke hasil Transaksi dipertahankan.
Tidak ada perubahan kontrak maupun pemulihan key di bawah. Bukti terkini:
[catatan UX](dashboard-merchant-contextual.md).

Admin → **Pemberian Kredit** (`/admin/kredit`) mencari email lengkap/sebagian
atau ID tepat, memilih satu Pengguna, dan memeriksa identitas, status akun,
saldo serta hingga 100 posting terbaru. Pencarian literal case-insensitive
untuk email, case-sensitive untuk ID, maksimal 50 hasil per halaman dengan
kelanjutan menurut email unik. Tidak ada akses credential atau HTTP provider.

## Input dan posting

- `amount`: integer positif, maksimal 9.007.199.254.740.991 (integer tepat
  yang dapat dikirim browser). Saldo sesudah harus tetap dalam signed int64;
  overflow ditolak `credit_balance_overflow` (409), tanpa efek parsial.
- `reason`: alasan internal wajib, di-trim, maksimal 1.000 byte UTF-8 tanpa
  karakter kontrol. Jangan memasukkan password, token, atau rahasia.
- `title` / `body`: opsional sebagai pasangan. Keduanya kosong berarti tanpa
  pesan; jika digunakan keduanya harus nonblank. Judul maksimal 200 byte,
  isi maksimal 4.000 byte. Isi boleh baris baru/tab; kontrol lain ditolak.
  Teks dipertahankan persis, di-render React sebagai teks, bukan HTML aktif.
- Pengguna yang ada dapat menerima pemberian, termasuk belum verifikasi /
  onboarding, diblokir, atau dibekukan. Pemberian **tidak mengubah** status
  tersebut, metode login, atau sesi Pengguna. Guard inbox/dashboard tetap berlaku.

Satu transaksi PostgreSQL menambah saldo bertanda, memposting `admin_grant`
dengan sumber unik `admin_grant/<ID tindakan>`, menyimpan snapshot penerima
dan hasil, menulis audit `admin_credit_granted`, serta membuat notifikasi
opsional. Seluruh efek rollback bila salah satu gagal. Saldo negatif tetap
ditambah secara aritmetika; tidak ada reset utang, penghapusan riwayat,
dompet promo terpisah, pembelian, atau penyesuaian terselubung.

Tanpa pesan, tidak ada notifikasi pemberian. Dengan pesan, satu posting
menghasilkan satu notifikasi `admin_grant` ke `/dashboard#kredit`. Alasan
internal tidak diteruskan otomatis. Audit menyimpan actor, tindakan, waktu,
penerima, alasan dan hasil, bukan body request, kredensial atau pesan pengguna.
Error database mentah tidak dikembalikan. Seperti semua input bebas, larangan
memasukkan rahasia juga tanggung jawab operator; sistem tidak dapat mengenali
semua secret yang ditempelkan ke alasan atau pesan.

## HTTP dan pemulihan hasil

Lihat [OpenAPI](openapi.yaml):

- `GET /api/v1/admin/users?q=…[&cursor=…]`
- `GET /api/v1/admin/users/{id}`
- `POST /api/v1/admin/credit-grants` dengan `Idempotency-Key` dan JSON
  `{user_id, amount, reason, title?, body?}`
- `GET /api/v1/admin/credit-grants/{id}` untuk hasil persisten khusus Admin.

Semua memakai sesi Admin yang masih berlaku, bukan cookie Pengguna, Bearer
API key, atau token environment langsung. Mutasi memerlukan Origin tepat dan
menolak `Sec-Fetch-Site: cross-site`. Respons tidak di-cache.

Key nonblank, maksimal 128 karakter Unicode tanpa kontrol, case-sensitive, dalam scope
operasi pemberian Admin tunggal lintas sesi. Advisory transaction lock dan
unique constraint menyerialisasi request bersamaan. Request sama menghasilkan
satu tindakan/posting/audit/notifikasi; perubahan penerima, jumlah, alasan
setelah trim, judul atau isi pada key sama ditolak `idempotency_conflict` (409).
Validasi gagal/rollback tidak mengikat key. Retry memeriksa otorisasi lagi,
bukan menambah saldo atau menjalankan ulang kelayakan. Respons pertama 201,
retry 200; `balance_after` tetap hasil posting asli, bukan saldo terkini.

Hasil, pencarian, dan riwayat menyertakan `balance_exact` atau
`balance_after_exact` berupa string desimal signed int64, di samping field
integer API yang sudah ada. Admin dan dashboard penerima memformat string
tersebut melalui BigInt, bukan membulatkan saldo besar melalui JavaScript
Number. Batas jumlah per operasi tidak membatasi akumulasi saldo ke rentang
safe-integer browser; akumulasi tetap mengikuti signed int64 PostgreSQL.

Form menyimpan intent belum pasti dan key pada `sessionStorage` tab Admin.
Network error, respons tak terbaca, 503, konflik atau sesi kedaluwarsa tidak
membuka editing/mengganti key. Setelah reload, ulangi intent yang sama.
Sesi kedaluwarsa: masuk Admin lagi lalu buka halaman pemberian pada tab sama.
Setelah sukses, ID hasil disimpan untuk dibaca ulang dari server saat reload;
**Pemberian baru** mengakhiri intent tersebut dan membuat identitas baru.
Tanpa browser storage, pemulihan key bertahan selama form masih terbuka saja.
Jangan menghapus storage/menutup tab saat hasil belum pasti tanpa mencatat
key/input dan memeriksa riwayat sebelum membuat operasi baru.

## Bukti dan batas

`go test -race ./tests -run '^TestAdminCreditGrant' -count=1` menguji pencarian,
pagination, identitas tersanitasi, otorisasi/Origin/expiry, saldo negatif,
tanpa/dengan pesan, input invalid, retry/concurrency/restart/conflict,
posting berbeda bersamaan, rollback pada ledger/hasil/audit/notifikasi,
overflow, key 128 karakter Unicode, saldo di atas safe-integer browser,
dan status akun yang tidak berubah. SQL hanya mengatur fixture
dan fault injection; assertion melalui HTTP produksi, bukan query privat.

`node web/scripts/test-stack.mjs tests/admin-credit-grant.spec.ts` memakai
PostgreSQL nyata dan Chromium melalui Caddy: pencarian/pilihan, validasi
pasangan pesan, submit tanpa pesan, hasil, respons hilang/reload/retry,
dashboard/inbox penerima, teks HTML inert, Axe, dan layout mobile. Diulang
setelah restart stack. Sesi disposable dihasilkan lewat login dua faktor
produksi oleh harness; login UI diuji suite Admin yang sudah ada. Ini bukan
bukti browser/perangkat fisik lain, pemberian massal, atau pengiriman email.
