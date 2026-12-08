# Inbox dan insiden koneksi

## Tampilan UX Desember 2026

Inbox menampilkan judul/waktu WIB/status baca/tautan sumber. Isi panjang mendapat
pratinjau 180 karakter dan **Baca pesan lengkap** melalui dialog dengan fokus keyboard;
teks lengkap tidak dibuang. Tandai dibaca hanya mengubah pesan, bukan memulihkan
insiden. **Kegagalan webhook** tetap di `/webhook-gagal`, menjelaskan pengiriman
gagal final dan tautan transaksi dengan tujuan kembali internal. Perbaikan
konfigurasi/replay tidak menghapus kegagalan historis. Marker retensi, objek
arsip/tidak tersedia, polling dan otorisasi di bawah tetap. Bukti:
[catatan UX](dashboard-merchant-contextual.md).

## Permukaan pengguna dan HTTP

Lonceng header ada di halaman dashboard pengguna, termasuk pengelolaan dan
transaksi. `/notifikasi` memerlukan verifikasi, onboarding, dan sesi pengguna.
API key/Admin tidak dapat membaca inbox. Blokir transaksi, saldo negatif, dan
arsip Merchant tidak menutup akses riwayat; pembekuan akses tetap diperiksa.

| Endpoint sesi | Hasil |
| --- | --- |
| `GET /api/v1/dashboard/notifications?unread=true&cursor=…` | `{data:{items,unread_count,next_cursor}}`, maksimal 20 item |
| `GET /api/v1/dashboard/notifications/unread-count` | `{data:{unread_count}}` |
| `POST /api/v1/dashboard/notifications/{id}/read` | `{data:{marked_read:true}}` |
| `POST /api/v1/dashboard/notifications/read-all` | `{data:{marked_read:true}}` |

POST memerlukan JSON `{}` dan `Origin` tepat. Penandaan aman diulang, dan
penandaan satu mempertahankan waktu dibaca pertama. Read-all berlaku ke seluruh
inbox milik sesi, bukan hanya halaman/filter. Pesan yang baru commit sesudah
snapshot statement read-all tetap belum dibaca. Baca ulang sesudah respons hilang.
ID asing/tidak ada sama-sama 404; ID akun di query tidak memilih pemilik lain.

Urutan `(created_at,id)` menurun, cursor posisi opaque, tanpa OFFSET. Cursor
tidak memerlukan row anchor tetap ada setelah pembersihan; tiap request tetap
dibatasi pemilik sesi. Cursor/filter rusak menghasilkan 400. Satu transaksi baca
repeatable-read memberikan daftar dan jumlah konsisten. Perubahan antarhalaman
tetap mungkin; halaman bukan snapshot seluruh riwayat yang dibekukan.

Browser memperbarui setiap **30 detik** saat tab terlihat dan langsung saat tab
kembali terlihat. Di inbox, jumlah header berasal dari respons daftar yang sama;
tidak ada polling count tandingan. Di halaman dashboard lain hanya count yang
dipoll. Pindah filter/halaman, keluar dashboard, atau tab tersembunyi membatalkan
hasil fetch lama. Error menampilkan keadaan belum tersedia, bukan angka nol atau
daftar kosong palsu. Membaca Atlas tidak menyeleksi pekerjaan atau memanggil provider.

Judul/isi adalah teks biasa, bukan HTML. Link dibentuk ulang dari tipe/identitas
objek dengan join kepemilikan, bukan redirect bebas dari isi pesan. Tipe target
saat ini: pembayaran, koneksi, Merchant, atau riwayat Kredit akun. Objek asing,
hilang, atau tipe belum didukung mendapat `object_state=unavailable` dan link
kosong. Merchant arsip tetap tertaut dan ditandai `archived`. Detail koneksi
membedakan diagnostik belum tersedia dan sudah dibersihkan dari bukti permanen.
Endpoint tujuan tetap menerapkan otorisasi sendiri.

## Pemicu dan satu commit

- `credential_rejected`: penolakan terkonfirmasi dari adapter memulai satu row
  `provider_credential_incidents`. Unique index parsial membatasi satu insiden
  terbuka per koneksi. Status koneksi, insiden, notifikasi, dan penjadwalan commit
  bersama setelah pengecekan credential-version/generation/lease worker.
- Token yang sama berhenti dipoll setelah ditolak. Rotasi membuat akses boleh
  dicoba kembali tetapi **tidak** menutup insiden. Token pengganti ditolak dan
  gangguan sementara mempertahankan insiden/notifikasi lama, juga setelah restart.
- `connection_recovered`: pencarian adapter lengkap tanpa kegagalan menutup
  insiden dan menulis satu pesan pulih. Tidak memerlukan pembayaran cocok; akses
  provider yang berhasil sudah cukup. Respons parsial, timeout, dan error tidak
  membuktikan pulih. Hasil stale tidak dapat membuka/menutup insiden. Koneksi idle
  tidak dipoll hanya untuk pemulihan; perlu pembayaran aktif agar akses dicoba.
- `negative_balance`: posting biaya mengunci saldo. Hanya crossing `before >= 0`
  dan `after < 0` menulis pesan dalam transaksi sukses yang sama dengan debit,
  konsumsi bukti provider, event, dan pelepasan nominal. Biaya selanjutnya ketika
  tetap negatif tidak menambah pesan. Setelah saldo pulih, crossing baru boleh
  membuat pesan baru melalui sumber posting berbeda.
- `credit_purchase`: [pembelian Kredit](credit-purchases.md) berhasil menambah
  pokok dan menulis satu notifikasi dalam commit yang sama.
- `admin_grant`: [pemberian individual](credit-grants.md) hanya menulis satu
  notifikasi bila Admin mengisi judul dan isi pesan bersama. Pesan teks biasa
  dipertahankan tanpa alasan internal; link menuju riwayat Kredit akun. Posting,
  saldo, hasil, audit dan notifikasi commit bersama; rollback tidak mengirim pesan.
- Tidak ada pesan untuk setiap sukses pembayaran pelanggan, atau email
  operasional. [Pembatasan akun](account-restrictions.md) mengirim pesan tanpa
  alasan internal. [Ringkasan webhook](admin-operations.md#ringkasan-webhook-di-inbox)
  hanya menghitung run gagal final per Merchant/jam deadline; kegagalan sementara
  tidak mengirim pesan. Hitungan tambahan memperbarui item yang sama tanpa
  mereset tanda dibaca.

Proyeksi koneksi/dashboard/detail pembayaran menyertakan `credential_incident`
(`id`, `opened_at`, atau null) dari record worker yang sama. Browser tidak
menyimpulkan insiden dari status token atau parsing error provider.

## Extension point dan migrasi

Produsen berikutnya memakai `notification.Record` di transaksi posting/domain
yang sama. `source` harus identitas operasi stabil (misalnya jenis + ID posting),
bukan ID request/tick. Constraint `(user_id,source_id)` dan `ON CONFLICT DO NOTHING`
membuat retry tidak menggandakan pesan. Produsen bertanggung jawab memproyeksikan
judul/isi pengguna tanpa alasan internal atau secret. Input `Message` memakai
field bernama dan `Target{Type,ID}`; produsen tidak mengetahui URL presentasi.
Target akun `credit_history` mengarah ke riwayat Kredit. Kolom link lama hanya
dipertahankan untuk migrasi; link publik dibentuk oleh proyeksi inbox. Tidak ada
endpoint publik untuk membuat notifikasi sewenang-wenang.

Job ringkasan webhook memakai upsert hitungan, bukan `Record` yang insert-only:
marker pada run dan penambahan jumlah commit bersama. Target tetap bertipe
Merchant, dan proyeksi inbox membangun link daftar kegagalan dengan memeriksa
kepemilikan; produsen tidak menyimpan URL presentasi.

Migrasi `016_notifications.sql` mempertahankan notifikasi saldo lama, menambahkan
identitas target, dan membentuk insiden/pesan sekali untuk koneksi yang sudah
ditolak sebelum migrasi. Riwayat insiden terpisah dari pesan: penghapusan pesan
tidak boleh membuka insiden baru. [Job retensi](retention.md) menghapus pesan
setelah 90 hari dan menyimpan `pruned_count` pada proyeksi inbox agar pesan yang
dibersihkan tidak dianggap belum pernah ada. Daftar dan unread count berubah
dalam satu commit/snapshot; sumber operasi/insiden domain tidak ikut dibersihkan.

## Bukti

Seam yang disetujui: HTTP Go + PostgreSQL 18 nyata + worker produksi dengan
provider/waktu terkontrol, serta browser melalui stack Caddy nyata. SQL fixture
hanya menyiapkan state/fault injection; assertions melalui API/UI. Tes mencakup
konkurensi/retry, rollback notifikasi, crossing saldo, isolasi, read-all lintas
halaman/restart, stale worker, pemulihan sesudah akses berhasil, plain text,
tautan/pagination/filter/badge, error baca, dan interval/visibility terkontrol.
Adapter sintetis bukan bukti validitas token, error, atau pembayaran Shopee live.
