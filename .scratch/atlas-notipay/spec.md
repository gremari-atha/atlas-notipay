# Atlas Notipay — Spesifikasi implementasi platform

Status: ready-for-agent

Spesifikasi ini menyintesis keputusan Q1–Q55 yang telah dikonfirmasi pengguna. Label menyatakan pekerjaan siap dikerjakan berdasarkan ruang lingkup dan kriteria penerimaan di bawah; label tidak menyatakan bahwa integrasi Shopee telah diverifikasi atau aplikasi telah diimplementasikan.

## Problem Statement

Pengguna yang sudah memiliki QRIS statis ingin menerima pembayaran dari aplikasi atau payment link tanpa meminta Pembayar memasukkan nominal secara manual dan tanpa memeriksa setiap pembayaran sendiri di dashboard provider. Pengguna membutuhkan pencatatan transaksi, akses integrasi, dan pemberitahuan hasil pembayaran dalam satu platform.

Catatan pembayaran provider tidak memiliki keterikatan resmi dengan Transaksi pembayaran Atlas Notipay. Platform harus mencocokkan bukti yang tersedia secara konsisten, mencegah pemakaian ulang Transaksi provider, dan menjelaskan keterbatasan pencocokan. QRIS tetap dapat menerima pembayaran setelah tenggat logis Atlas; mengakhiri pengecekan tidak berarti membatalkan QRIS di provider.

Pengguna juga membutuhkan pengelolaan beberapa Merchant, kredensial provider, saldo Kredit, dan gangguan operasional. Admin membutuhkan kontrol akun, konfigurasi biaya, pemberian Kredit, serta penyelesaian masalah tanpa membangun sistem organisasi dan role yang kompleks.

## Solution

Bangun Atlas Notipay sebagai platform penerimaan dan pengenalan pembayaran melalui QRIS milik Pengguna. Backend Go menjadi pusat otorisasi, aturan bisnis, dan akses PostgreSQL 18. Satu frontend TanStack Start SSR menyediakan landing page, dashboard Pengguna, halaman pembayaran publik, dan dashboard Admin dengan bahasa visual Atlas serta shadcn/ui berbasis Base UI.

Pengguna membuat Merchant dari QRIS statis dan Koneksi provider. Atlas mengalokasikan Total pembayaran yang belum digunakan transaksi aktif pada koneksi yang sama, mengonversi QRIS secara lokal, lalu memeriksa provider secara bersama per koneksi. Hasil disediakan melalui API, halaman pembayaran, dan webhook bertanda tangan.

Kredit merupakan saldo layanan: biaya dipotong satu kali setelah pembayaran sukses, berdasarkan Nominal pokok dan tarif yang disimpan saat transaksi dibuat. Tidak ada penahanan Kredit; saldo dapat negatif apabila beberapa transaksi yang sudah diterima berhasil bersamaan. Pengguna membeli Kredit melalui Merchant Atlas atau menerima pemberian Admin.

Versi awal menggunakan ShopeePay merchant, satu Admin penuh, satu domain publik, Caddy, dan Docker Compose. Seluruh state aplikasi persisten berada di PostgreSQL. Penggunaan provider tidak resmi, finalitas expiry, dan risiko salah kait dijelaskan sebagai bagian dari cara kerja produk.

## User Stories

### Penemuan produk dan identitas

1. As a Pengunjung, I want to understand what Atlas Notipay does, so that I can decide whether it fits my payment workflow.
2. As a Pengunjung, I want to understand the Kredit pricing model, so that I can estimate the service cost before registering.
3. As a Pengunjung, I want to understand that Atlas uses my own QRIS, so that I know where payment funds are received.
4. As a Pengunjung, I want to read the matching and expiry limitations, so that I understand the risks of unofficial integration.
5. As a Pengunjung, I want to read terms and a privacy policy, so that I can understand the service conditions and data handling.
6. As a Pengunjung, I want a usable mobile landing page with consistent Atlas branding, so that I can explore the service on my phone.
7. As a Pengguna, I want to register with email and password, so that I can access the service without a Google account.
8. As a Pengguna, I want to verify my email, so that my account becomes eligible for the registration bonus and payments.
9. As a Pengguna, I want to request another verification email when needed, so that I can finish registration after a link expires.
10. As a Pengguna, I want to register and log in with Google, so that I can use my verified Google identity.
11. As a Pengguna, I want a clear error when using a different login method for an existing email, so that I know how to access my account.
12. As a Pengguna, I want the registration bonus exactly once after verification, so that repeated requests do not change my entitlement.
13. As a Pengguna, I want to reset a forgotten password through email, so that I can recover my email/password account.
14. As a Pengguna, I want a password reset to invalidate old sessions, so that previous sessions no longer retain account access.
15. As a Pengguna, I want a persistent but time-limited login session, so that I can use the dashboard without logging in on every page.
16. As a Pengguna, I want to log out, so that I can end access from the browser I am using.
17. As a Pengguna, I want to see my email and login method, so that I understand my account identity.

### Onboarding, Merchant, dan Koneksi provider

18. As a Pengguna, I want to configure my first Merchant before opening the dashboard, so that I start with a payment configuration.
19. As a Pengguna, I want an unfinished setup to appear again in another browser, so that onboarding consistently follows my account state.
20. As a Pengguna, I want the dashboard unlocked after my first Merchant is saved, so that I do not have to make a trial payment to continue.
21. As a Pengguna, I want to keep dashboard access after a token fails or a Merchant is archived, so that I can repair configuration and inspect history.
22. As a Pengguna, I want multiple Merchant configurations in one account, so that I can separate different payment destinations.
23. As a Pengguna, I want a stable Merchant code, so that my application can reliably select the intended Merchant.
24. As a Pengguna, I want to enter a static QRIS payload as text, so that I can configure an existing QRIS directly.
25. As a Pengguna, I want to upload a QRIS image for decoding, so that I do not need a separate decoding tool.
26. As a Pengguna, I want malformed or dynamic QRIS input rejected clearly, so that I can correct configuration that Atlas cannot process.
27. As a Pengguna, I want to create a ShopeePay Koneksi provider with my token, so that Atlas can inspect provider transactions.
28. As a Pengguna, I want several Merchant configurations to share one Koneksi provider, so that the same provider account is not polled separately for each Merchant.
29. As a Pengguna, I want an optional outlet filter, so that a Merchant can use only the intended provider records.
30. As a Pengguna, I want to configure my Kode unik range, so that I can control the additional amount shown to Pembayar.
31. As a Pengguna, I want to configure a WhatsApp contact, so that Pembayar can contact the correct business when payment is problematic.
32. As a Pengguna, I want to configure a webhook URL when I need integration, so that dashboard-only usage does not require an endpoint.
33. As a Pengguna, I want to generate and rotate a webhook secret, so that my application can validate Atlas notifications.
34. As a Pengguna, I want to replace a provider token, so that I can restore access without recreating Merchant history.
35. As a Pengguna, I want to see connection health and credential failures, so that I know when action is required.
36. As a Pengguna, I want known-invalid credentials to stop new payments on affected Merchant configurations, so that new requests do not knowingly depend on rejected credentials.
37. As a Pengguna, I want temporary provider outages distinguished from invalid credentials, so that a timeout does not permanently disable my Merchant.
38. As a Pengguna, I want configuration changes to preserve existing transaction details, so that history remains understandable.
39. As a Pengguna, I want to archive a Merchant while retaining its history, so that I can stop using it without losing records.

### Pembuatan pembayaran dan integrasi

40. As a Pengguna, I want to create a payment from the dashboard, so that I can receive payments without building an integration.
41. As a Pengguna, I want each payment to select a Merchant, so that its QRIS and reconciliation source are unambiguous.
42. As a Pengguna, I want a payment link that I can copy, so that I can send it directly to a Pembayar.
43. As a Pengguna, I want to obtain the generated QRIS payload, so that I can display it in my own application.
44. As a Pengguna, I want insufficient Kredit to produce a clear creation error, so that I understand why a new payment cannot be accepted.
45. As a Pengguna, I want the amount allocator to avoid active Total pembayaran collisions, so that Atlas does not deliberately create indistinguishable requests on one connection.
46. As a Pengguna, I want a clear error when my amount range has no available value, so that I can wait or change configuration.
47. As a Pengguna, I want tariff and expiry settings captured when a payment is created, so that later Admin changes do not alter an existing request.
48. As a Pengguna, I want multiple named API keys, so that I can identify the integrations using my account.
49. As a Pengguna, I want each API key displayed in full only once, so that the dashboard does not repeatedly expose credentials.
50. As a Pengguna, I want to revoke an API key, so that I can end access for an integration.
51. As a Pengembang integrasi, I want to create a payment page through the API, so that my application can redirect a Pembayar to hosted checkout.
52. As a Pengembang integrasi, I want to request a QRIS payload with an expiry timestamp, so that I can build my own checkout display.
53. As a Pengembang integrasi, I want string idempotency keys, so that I can reuse my own request identifiers.
54. As a Pengembang integrasi, I want retries to return the same transaction, so that interrupted responses do not create duplicate payments.
55. As a Pengembang integrasi, I want conflicting reuse of an idempotency key rejected, so that accidental changes are visible.
56. As a Pengembang integrasi, I want a retry to include the latest transaction status, so that I do not receive a stale pending result.
57. As a Pengembang integrasi, I want a reference and bounded metadata attached to a payment, so that I can connect it with my order records.
58. As a Pengembang integrasi, I want several payment attempts to share one reference, so that a customer can retry an order after expiry.
59. As a Pengembang integrasi, I want to retrieve payment status through the API, so that I can recover from a missed webhook.
60. As a Pengembang integrasi, I want to list transactions with filters and pagination, so that I can reconcile activity efficiently.
61. As a Pengembang integrasi, I want to list my Merchant codes and Kredit balance, so that I can select a usable Merchant and detect insufficient balance.

### Pengalaman Pembayar dan hasil pembayaran

62. As a Pembayar, I want to open a payment page without an Atlas account, so that I can complete a purchase easily.
63. As a Pembayar, I want a QRIS with the total amount already included, so that I do not have to enter the amount manually.
64. As a Pembayar, I want to see Nominal pokok, Kode unik, and Total pembayaran, so that I understand the requested amount.
65. As a Pembayar, I want to see the Merchant name and payment instructions, so that I can identify the payment destination.
66. As a Pembayar, I want to see the payment deadline, so that I know how long the payment request remains valid in Atlas.
67. As a Pembayar, I want the QRIS hidden after the deadline, so that the page no longer invites payment on an expired request.
68. As a Pembayar, I want to see when Atlas is still verifying an on-time payment, so that the additional checking window is understandable.
69. As a Pembayar, I want the result to update automatically, so that I do not have to manually reload the page.
70. As a Pembayar, I want a success or expiry result before returning to the merchant application, so that I understand the outcome.
71. As a Pembayar, I want a return button as well as automatic redirection, so that I can continue when I am ready.
72. As a Pembayar, I want an appropriate WhatsApp contact when payment is unconfirmed, so that I can ask the recipient for help.
73. As a Pengguna, I want matching to require the correct amount, successful provider status, source, and time window, so that payment recognition follows defined rules.
74. As a Pengguna, I want a Transaksi provider used at most once, so that one payment does not settle several requests.
75. As a Pengguna, I want multiple valid candidates handled deterministically, so that repeated processing produces a consistent result.
76. As a Pengguna, I want the provider transaction reference retained, so that I can investigate the basis of a successful match.
77. As a Pengguna, I want terminal statuses to remain final, so that my integration can rely on their meaning.
78. As a Pengguna, I want unused final amounts available for new requests, so that old transactions do not exhaust the Kode unik range forever.

### Kredit dan penyelesaian

79. As a Pengguna, I want to see my current Kredit balance, so that I know my remaining service capacity.
80. As a Pengguna, I want service fees calculated from Nominal pokok only, so that Kode unik does not increase the fee.
81. As a Pengguna, I want consistent half-up rounding, so that displayed and charged fees agree.
82. As a Pengguna, I want Kredit deducted only when a payment succeeds, so that unconfirmed requests do not consume service balance.
83. As a Pengguna, I want no temporary Kredit hold, so that pending payments do not reserve my balance.
84. As a Pengguna, I want all already-accepted successful payments recorded even if fees make my balance negative, so that insufficient service balance does not erase payment results.
85. As a Pengguna, I want to purchase Kredit with an empty or negative balance, so that I can restore my ability to create payments.
86. As a Pengguna, I want Kredit purchases between Rp10.000 and Rp5.000.000 in multiples of Rp1.000, so that I can select an appropriate top-up amount.
87. As a Pengguna, I want Kredit purchases paid through Merchant Atlas, so that the purchase is handled within the same product.
88. As a Pengguna, I want the purchased Kredit to equal the purchase principal without another Atlas service fee, so that the top-up result is predictable.
89. As a Pengguna, I want purchases, grants, fees, and adjustments distinguishable in history, so that I can understand every balance change.
90. As a Pengguna, I want to contact Atlas about a paid but expired Kredit purchase, so that the payment can be investigated.
91. As an Admin, I want to resolve a verified expired purchase with a linked Penyesuaian kredit, so that the user receives the appropriate credit without rewriting payment history.
92. As a Pengguna, I want corrections to remain visible separately, so that I can distinguish them from the original transaction.

### Webhook dan Notifikasi pengguna

93. As a Pengembang integrasi, I want webhook events for creation and status changes, so that my application can react to the payment lifecycle.
94. As a Pengembang integrasi, I want a signed timestamp and payload, so that I can verify webhook authenticity.
95. As a Pengembang integrasi, I want stable event IDs across retries, so that I can prevent duplicate processing.
96. As a Pengembang integrasi, I want a transaction status version in each event, so that delayed events do not overwrite newer state.
97. As a Pengguna, I want failed webhook delivery retried for up to one hour, so that temporary endpoint problems can recover automatically.
98. As a Pengguna, I want delivery attempts and outcomes visible, so that I can diagnose integration failures.
99. As a Pengguna, I want to manually resend an event, so that I can recover after the automatic retry window closes.
100. As a Pengguna, I want future delivery attempts to use the latest URL and secret, so that configuration repairs affect pending delivery.
101. As a Pengguna, I want events retained even without a webhook URL, so that I can inspect or resend them later.
102. As a Pengguna, I want redirect query values treated as display hints, so that my integration verifies payments through authoritative channels.
103. As a Pengguna, I want a notification inbox and unread count, so that operational issues are easy to find.
104. As a Pengguna, I want notifications to link to the affected object, so that I can act on them quickly.
105. As a Pengguna, I want to mark notifications individually or collectively as read, so that the inbox reflects what I have reviewed.
106. As a Pengguna, I want one notification per credential incident, so that repeated polling errors do not flood the inbox.
107. As a Pengguna, I want to know when a failed connection actually recovers, so that I can distinguish a saved token from working access.
108. As a Pengguna, I want webhook failures summarized by Merchant, so that high transaction volume does not overwhelm notifications.
109. As a Pengguna, I want notification of a successful Kredit purchase or a newly negative balance, so that I can follow important account changes.
110. As a Pengguna, I want optional messages from Admin Kredit grants, so that I can understand a promotion or other grant.

### Admin dan operasi platform

111. As an Admin, I want to log in with an environment-configured token and TOTP, so that one full-access administrator can operate the platform.
112. As an Admin, I want a one-hour session, so that I do not have to submit the administrator token on every action.
113. As an Admin, I want a Go CLI to initialize or reset TOTP, so that I can recover through server access.
114. As an Admin, I want TOTP recovery to revoke old sessions, so that earlier administrator sessions no longer remain valid.
115. As an Admin, I want to inspect users, payments, balances, and history, so that I can support platform operation.
116. As an Admin, I want to block new payments without stopping existing ones, so that I can restrict activity while preserving payment processing.
117. As an Admin, I want to freeze account access separately, so that I can suspend login and API use without deleting records.
118. As an Admin, I want to reverse a block or freeze, so that access can be restored when appropriate.
119. As an Admin, I want to set the global tariff and payment expiry, so that I can control the service rules for new transactions.
120. As an Admin, I want to manage Merchant Atlas and its support contact, so that users can purchase Kredit and request help.
121. As an Admin, I want to grant Kredit to one user, a selected group, or all eligible users, so that I can run promotions and account adjustments.
122. As an Admin, I want bulk recipients fixed when the action begins, so that registration during processing does not change the audience.
123. As an Admin, I want a required internal reason and an optional user-facing title and message, so that operational records and communication remain distinct.
124. As an Admin, I want bulk grant progress and resumable execution, so that interruptions do not duplicate or lose grants.
125. As an Admin, I want an audit of administrative changes, so that I can investigate when and why changes happened.
126. As an Admin, I want diagnostic information without full credentials, so that I can investigate failures without exposing reusable secrets.
127. As an operator, I want the application to run as five Compose services behind Caddy, so that the initial single-server deployment is straightforward to operate.
128. As an operator, I want all durable application state in PostgreSQL, so that the platform does not require Redis or another database.
129. As an operator, I want restart-safe work and accounting, so that process failures do not lose events or charge twice.
130. As an operator, I want bounded polling shared per connection, so that increasing active payments does not cause one provider loop per payment.
131. As an operator, I want meaningful load tests for 1.000 active payments with varying connection counts, so that capacity claims are based on measurements.
132. As an operator, I want explicit retention policies and adapter verification evidence, so that storage and provider assumptions remain understandable.

## Implementation Decisions

### 1. Ruang lingkup dan keadaan awal

- Ini implementasi greenfield. Repo yang diperiksa berisi dokumen, aset, dan instruksi agen; belum ada aplikasi, manifest backend/frontend, migrasi, atau pengujian yang dapat dijadikan prior art implementasi. Belum ada ADR di area ini.
- Gunakan istilah domain Pengguna, Pembayar, Merchant, Merchant Atlas, Koneksi provider, Transaksi pembayaran, Transaksi provider, Kredit, Pemberian kredit, dan Penyesuaian kredit secara konsisten.
- Backend menggunakan Go dan PostgreSQL 18. Frontend menggunakan TanStack Start SSR, Tailwind CSS, dan shadcn/ui berbasis Base UI.
- Satu codebase frontend melayani seluruh permukaan. Satu codebase dan image Go menyediakan proses HTTP API, worker, dan CLI operasional dengan entry mode berbeda.
- Rincian wire contract, identifier, dan perilaku konkurensi di bawah merupakan perincian teknis hasil sintesis keputusan, bukan klaim bahwa setiap nama field dibahas tersendiri saat wawancara.
- Pemilihan router Go, pembangun query, driver, dan test runner tidak mengubah kontrak produk. Implementor memilih versi yang kompatibel dan mengunci dependensi; tidak memperkenalkan database atau platform tambahan.

### 2. Module, interface, dan seam

| Module | Interface yang diekspos kepada pemanggil | Perilaku yang disembunyikan di dalam implementation |
| --- | --- | --- |
| Identitas dan akses | Registrasi, verifikasi, login/logout, reset password, autentikasi sesi/API key, pembatasan akun, autentikasi Admin | Metode login tunggal, bonus sekali, pencabutan sesi, validasi kepemilikan, penyimpanan kredensial |
| Merchant dan koneksi | Simpan/baca/arsip Merchant, kelola koneksi dan token, baca kesiapan, rotasi webhook secret | Validasi lokal, penggunaan ulang koneksi, snapshot konfigurasi, kunci perubahan saat transaksi aktif |
| Pembayaran | Buat, baca/daftar, terapkan hasil pengecekan, jalankan transisi waktu | Idempotensi, alokasi nominal, konversi QRIS, state machine, deduplikasi, pencocokan dan penjadwalan |
| Kredit | Baca saldo/riwayat, beli Kredit, berikan Kredit, sesuaikan Kredit | Ledger, pemeriksaan kecukupan, perhitungan biaya, posting tepat sekali, penerima massal dan koreksi pembelian |
| Komunikasi | Catat event, kirim/kirim ulang webhook, baca/tandai notifikasi | Outbox, retry, signature, snapshot event, insiden, pengelompokan dan status dibaca |
| Operasi dan presentasi | Pengaturan, ringkasan, audit, proyeksi halaman dan indikator pekerjaan | Agregasi, retensi, serialisasi publik/privat dan kondisi operasional |

- Module membungkus perilaku, bukan menjadi lapisan pass-through untuk setiap tabel. Pemanggil tidak mengoordinasikan sendiri pengurangan Kredit, perubahan status, dan pencatatan event.
- Seam pengujian utama adalah interface HTTP Go dengan PostgreSQL nyata dan worker produksi yang dikendalikan harness. Keputusan domain harus dapat diuji dari interface yang sama dengan pemanggil normal.
- Seam adapter diperlukan pada perilaku yang benar-benar bervariasi: provider nyata versus provider uji, transport email/webhook nyata versus endpoint uji, serta waktu nyata versus waktu terkontrol.
- Pembayaran tidak mengetahui bentuk respons mentah Shopee. Adapter menghasilkan catatan ternormalisasi beserta identitas, nominal, status, waktu, presisi waktu, dan provenance; pemetaan yang didukung capture/konfirmasi pemilik dibedakan dari asumsi operasional yang diterima (§17).
- Frontend tidak mengakses database atau mengimplementasikan ulang kelayakan pembayaran. Semua jalur, termasuk dashboard dan API key, menggunakan aturan domain Go yang sama.

### 3. Identitas, sesi, dan onboarding

- Email unik pada akun. Normalisasi konsisten untuk pencarian identitas; tidak menghapus plus-tag atau titik khusus provider email. Password dan akun Google tidak digabungkan.
- Satu akun memiliki tepat satu metode login: email/password atau Google. Penggunaan metode berbeda untuk email terdaftar ditolak dengan error metode login berbeda.
- Google menggunakan identitas provider yang terverifikasi; klaim email terverifikasi diperiksa, tidak diasumsikan dari keberadaan email saja. Akun yang belum mempunyai email terverifikasi tidak memperoleh bonus atau akses pembuatan pembayaran.
- Registrasi email/password mengirim tautan verifikasi melalui Resend. Alur pengguna adalah registrasi, verifikasi, pemberian bonus, konfigurasi Merchant pertama, kemudian dashboard.
- Login Google pertama dengan email terverifikasi melewati layar verifikasi dan menuju konfigurasi Merchant setelah bonus.
- Bonus 1.000 Kredit diposting tepat sekali per akun dengan identitas operasi unik. Verifikasi berulang, callback OAuth berulang, dan retry email tidak boleh menggandakan bonus.
- Tautan verifikasi berlaku 24 jam. Tautan reset password berlaku 1 jam, hanya sekali pakai; reset berlaku untuk akun email/password dan tidak menambahkan metode password ke akun Google.
- Password disimpan dalam bentuk hash password yang sesuai; token verifikasi/reset dan API key tidak disimpan sebagai kredensial mentah yang dapat dibaca ulang. Sesi direferensikan oleh token opaque dan dipersistenkan di PostgreSQL.
- Sesi Pengguna maksimal 7 hari. Logout mencabut sesi terkait; reset password mencabut sesi lama. Status pembekuan diperiksa pada setiap penggunaan sesi/API key, bukan hanya ketika login.
- Dashboard memerlukan email terverifikasi dan penanda onboarding selesai. Penanda selesai ditetapkan atomik bersama penyimpanan Merchant pertama dan tetap berlaku sesudahnya.
- Draf form onboarding tidak perlu disimpan atau disinkronkan antarbrowser. Membuka browser lain sebelum selesai menampilkan form lagi.
- Tidak ada panggilan provider atau pembayaran percobaan sebagai syarat onboarding. Token invalid setelah onboarding dan pengarsipan Merchant terakhir tidak mengunci dashboard kembali.
- Pemeriksaan akses dilakukan pada HTTP Go selain guard frontend. API key tidak menjadi jalur bypass verifikasi, onboarding, kepemilikan, atau pembekuan.

### 4. Merchant, Koneksi provider, dan QRIS

- Merchant pengguna memiliki nama, kode, QRIS statis, Koneksi provider, filter outlet opsional, rentang Kode unik, WhatsApp, URL webhook opsional, dan webhook secret yang dibuat sistem.
- Kode hanya menggunakan huruf/angka, tanda minus, dan underscore; tidak mengandung spasi, unik dalam akun, dan tidak berubah setelah dibuat. Merchant yang sudah digunakan diarsipkan; kode historisnya tidak didaur ulang untuk identitas Merchant berbeda.
- QRIS dapat dimasukkan sebagai teks atau gambar. Gambar didekode menjadi payload; gambar unggahan bukan state bisnis yang harus disimpan. Payload teks yang tervalidasi menjadi sumber konfigurasi.
- Nama, kode, QRIS statis, koneksi/provider, konfigurasi Kode unik, dan WhatsApp wajib valid secara lokal. Koneksi baru membutuhkan token tidak kosong. URL webhook boleh kosong.
- Koneksi provider merupakan identitas logis persisten untuk akses satu akun provider. Beberapa Merchant milik Pengguna yang sama dapat memakainya; koneksi tidak dibagikan antarpengguna. Merchant Atlas memiliki koneksi milik platform yang tidak dapat dipilih Pengguna sebagai Merchant penerimaan pembayaran biasa.
- Pergantian token memperbarui kredensial koneksi yang sama, tidak membuat namespace transaksi provider baru. Perubahan token untuk akun provider berbeda bukan rotasi kredensial akun yang sama.
- Token provider dan webhook secret perlu dapat dipakai kembali oleh worker sehingga disimpan terenkripsi, bukan hanya di-hash. Kunci enkripsi berasal dari environment; respons baca konfigurasi dan tampilan Admin menyamarkan rahasia.
- Filter outlet kosong berarti semua catatan yang terbaca dari koneksi boleh menjadi kandidat. Filter terisi mencocokkan identitas/nama outlet yang telah dipetakan adapter secara tepat, bukan substring; catatan tanpa informasi yang diperlukan tidak lolos filter.
- Pada Shopee, nama outlet yang direncanakan adalah `storeName`. Kestabilan dan keunikan nama tersebut bukan fakta yang sudah terbukti; tidak boleh diperlakukan sebagai bukti otoritatif keterkaitan QRIS dengan akun.
- Kondisi koneksi membedakan belum diuji, berhasil digunakan, gangguan sementara, dan kredensial ditolak. Kondisi belum diuji boleh membuat transaksi; gangguan sementara juga tidak otomatis memblokir transaksi baru.
- Kredensial yang jelas ditolak menghentikan pembuatan pembayaran baru pada seluruh Merchant terkait. Pembaruan token memungkinkan percobaan kembali tanpa validasi jaringan wajib; notifikasi pulih menunggu keberhasilan akses nyata.
- Nama dan WhatsApp dapat diperbarui; transaksi lama mempertahankan snapshot informasi saat dibuat. QRIS, koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif terkait. Rotasi token untuk akun yang sama tetap diperbolehkan.
- Arsip menghentikan transaksi baru dan tetap mempertahankan pemrosesan transaksi aktif serta riwayat.
- Merchant dianggap dapat membuat pembayaran bila tidak diarsipkan, konfigurasinya valid secara lokal, koneksinya bukan kredensial-ditolak, dan pembatasan akun/kelayakan Kredit terpenuhi. Ini bukan status verifikasi kepemilikan QRIS.

#### Konversi QRIS

- Konversi berjalan lokal dan deterministik. Payload di-parse sebagai TLV, bukan diganti menggunakan pencarian substring.
- Validasi CRC asli, struktur, tag wajib, dan duplikasi yang tidak diperbolehkan. Input harus QRIS Indonesia dalam IDR dengan tag tipe statis `01=11`; input dinamis ditolak.
- Konversi mengubah tag `01` menjadi `12`, memasukkan atau mengganti tag nominal `54` dengan Total pembayaran rupiah bulat, dan menghitung ulang CRC `63` menggunakan CRC16-CCITT dengan polynomial `0x1021` dan initial value `0xFFFF`.
- Pertahankan tag lain, termasuk informasi Merchant, nested TLV, dan additional data. Validasi kembali payload keluaran dan pastikan hanya perubahan yang disepakati terjadi.
- QRIS hasil konversi tidak memperoleh ID transaksi resmi provider maupun expiry provider. Keberterimaan hasil pada aplikasi Pembayar perlu dibuktikan melalui verifikasi integrasi.

### 5. Nominal, alokasi, dan pembuatan transaksi

- Seluruh pembayaran menggunakan IDR dan rupiah bulat positif. Kredit dan biaya juga bilangan bulat; saldo Kredit boleh negatif. Gunakan integer/decimal tepat, tidak menggunakan floating-point untuk keputusan uang.
- Total pembayaran adalah Nominal pokok ditambah Kode unik. Batas kanal QRIS yang ditemukan adalah Rp10.000.000 per pembayaran, termasuk Kode unik; pembelian Kredit memiliki batas produk lebih rendah sebagaimana diatur di bawah.
- Rentang Kode unik default 0–999 inklusif. Minimum paling kecil 0, maksimum berupa bilangan bulat konkret dan tidak lebih kecil dari minimum; keduanya boleh sama.
- Alokasikan Total pembayaran yang tidak sedang dipakai pada koneksi yang sama, lintas Merchant, selama `pending` atau `verifying`. Keunikan bukan hanya keunikan nilai Kode unik.
- Pemilihan awal boleh acak, tetapi algoritma harus dapat membedakan tabrakan percobaan acak dari rentang yang benar-benar habis. Jangan menyatakan rentang habis hanya karena beberapa random draw bentrok.
- Alokasi dan penyimpanan mempunyai pengaman keunikan di PostgreSQL dan berjalan dalam transaksi database. Tidak membangun daftar seluruh bilangan rentang yang mungkin sangat besar di memori.
- Kandidat nominal di luar batas kanal tidak dapat dialokasikan. Jika tidak ada Total pembayaran valid yang tersedia dalam rentang, kembalikan error yang jelas tanpa meninggalkan transaksi atau alokasi parsial.
- Total pembayaran dilepas ketika transaksi final dan langsung dapat digunakan lagi. ID provider yang sudah dikonsumsi tidak dilepas.
- Pembuatan memeriksa identitas, kepemilikan Merchant, kesiapan konfigurasi, blokir/freeze, dan saldo dibanding biaya yang dihitung. Pemeriksaan dan snapshot tidak memesan atau mengurangi Kredit.
- Simpan Nominal pokok, Kode unik, Total pembayaran, tarif, biaya hasil pembulatan, QRIS hasil konversi, informasi Merchant yang relevan, mode, callback, referensi, metadata, waktu dibuat, expiry, dan akhir pengecekan.
- Tarif global default 0,5%; expiry global default 15 menit. Keduanya hanya diubah Admin dan disimpan pada transaksi saat dibuat. Jendela tambahan tetap 2 menit, bukan konfigurasi expiry per Merchant.
- Perubahan global hanya memengaruhi transaksi baru. Tarif direpresentasikan sebagai decimal tepat; validasi bentuk/nilai mencegah tarif negatif atau hasil aritmetika tidak dapat direpresentasikan.
- Semua jalur pembuatan menulis transaksi, ikatan idempotensi, alokasi nominal, event awal, dan kebutuhan pekerjaan secara atomik. Retry yang kehilangan respons tidak membuat entitas tambahan.

### 6. Status, waktu, dan pencocokan

| Status | Makna dan perilaku |
| --- | --- |
| `pending` | Waktu pembayaran masih berlaku; QRIS boleh ditampilkan |
| `verifying` | Tenggat pembayaran sudah lewat dan pengecekan tambahan belum berakhir; QRIS disembunyikan |
| `success` | Satu pembayaran provider yang memenuhi seluruh aturan telah dikaitkan dan efek internal disimpan |
| `expired` | Jendela pengecekan selesai tanpa pembayaran yang dapat dikonfirmasi |

- `success` dan `expired` final. Tidak ada perubahan otomatis sesudah final, pembatalan, status refund Atlas, atau tombol paksa sukses.
- Perincian waktu untuk implementasi menggunakan rentang pembayaran setengah terbuka: waktu bukti provider harus sama dengan atau sesudah waktu dibuat dan sebelum expiry. Jendela pemeriksaan tambahan juga berakhir pada batas eksklusif akhir pengecekan.
- Simpan waktu sebagai instant UTC; tampilkan dengan zona waktu yang jelas, default WIB. Jangan membandingkan string waktu hasil formatting atau jam browser dengan timestamp provider.
- Makna dan presisi timestamp adapter dicatat beserta sumbernya. Pada Shopee, konfirmasi pemilik memetakan `createTime` sebagai `provider_received`, epoch detik beresolusi 1s: waktu diterima/berhasil untuk status 3, bukan waktu dibuat atau paid_at untuk semua status. Akurasi clock/latensi belum terbukti; aturan waktu Atlas tetap berlaku. Simpan waktu mentah dan presisi untuk investigasi.
- Pada expiry, sembunyikan QRIS dan transisikan ke `verifying`. Setelah tambahan 2 menit, transisikan ke `expired` jika belum sukses. Transisi yang tertunda akibat restart dikejar tanpa memperpanjang kedua batas waktu.
- Pemrosesan saat ini harus masih di dalam jendela pengecekan untuk menerima hasil. Hasil HTTP provider yang baru selesai sesudah batas tersebut tidak membuka kembali kesempatan sukses.
- Kandidat harus berasal dari koneksi/sumber yang benar, lolos filter outlet, mempunyai status provider sukses yang dikenal, mempunyai nominal yang sama tepat, mempunyai waktu dalam rentang, dan mempunyai identitas provider yang belum dikonsumsi.
- Tidak menerima pembayaran kurang/lebih, menjumlahkan pembayaran kecil, atau mencocokkan berdasarkan agregat penjualan provider.
- Jika hasil pengecekan lengkap berisi beberapa kandidat valid, pilih waktu terawal; bila waktu sama, gunakan urutan deterministik ID provider sebagai string. Jangan memilih sebelum kelengkapan pagination untuk pencarian tersebut diketahui.
- Satu Transaksi pembayaran mengonsumsi paling banyak satu Transaksi provider, dan satu identitas provider pada namespace yang benar tidak boleh menyelesaikan lebih dari satu pembayaran atau koreksi pembelian.
- Namespace deduplikasi stabil terhadap pergantian token akun yang sama. Asumsi operasional Shopee: satu Koneksi provider persisten mewakili satu akun, ID transaksi stabil/unik dalam koneksi, dan key konsumsi `(provider, ID koneksi persisten, transactionId string)`. Gunakan ulang koneksi untuk Merchant dengan akun sama; token/hash token/nama outlet bukan namespace. Keunikan lintas akun/sesi belum terbukti dan koneksi duplikat dapat memungkinkan konsumsi ulang lintas namespace; risiko ini diterima menurut ADR 0001, bukan gate bukti tambahan.
- Konflik expiry versus sukses diserialisasi melalui transaksi database dan penguncian status. Periksa kembali finalitas, deadline, dan identitas provider ketika menerapkan hasil; hasil worker lama tidak boleh menimpa hasil yang sudah commit.
- Sukses pembayaran biasa, konsumsi ID provider, potongan biaya, perubahan saldo, pelepasan nominal, event, dan notifikasi yang relevan merupakan satu commit. Pada pembelian Kredit, ganti potongan biaya dengan penambahan Kredit.
- Risiko salah kait dari pembayaran luar Atlas atau salinan QRIS lama tetap ada. Pengguna menyetujui QRIS khusus Atlas dan menerima bahwa pembayaran lain yang memenuhi aturan dapat tetap diakui; sistem tidak mengklaim hubungan resmi dengan invoice provider.

### 7. Polling provider dan ketahanan worker

- Satu penjadwal logis menyeleksi koneksi yang mempunyai transaksi aktif. Worker mengambil pekerjaan per koneksi, bukan per pembayaran; hasil satu pengambilan daftar dipakai bersama.
- Target interval 10 detik per koneksi dengan waktu mulai tersebar. Konkurensi dibatasi dan dapat disesuaikan berdasarkan pengujian. Provider lambat, pagination, dan antrean dapat membuat interval aktual lebih panjang.
- PostgreSQL menyimpan pekerjaan, waktu berikutnya, percobaan, dan kepemilikan pekerjaan. Claim atomik dan lease/fencing mencegah dua worker mempunyai hak menerapkan pekerjaan koneksi yang sama secara bersamaan.
- Jangan menahan transaksi database selama menunggu HTTP provider. Gunakan timeout, batas durasi pekerjaan, dan pembaruan lease yang konsisten; hasil dari kepemilikan pekerjaan yang sudah kedaluwarsa tidak diterapkan.
- Rentang pencarian mencakup transaksi aktif yang relevan dan diulang dengan overlap yang diperlukan, sehingga data provider terlambat muncul tidak terlewat hanya karena cursor/checkpoint sudah bergerak.
- Pagination tetap berada dalam pekerjaan koneksi yang sama. Capture Shopee menunjukkan cursor identik dengan record berbeda; cursor yang pernah terlihat boleh berulang jika ada tuple `(merchantId, storeId, transactionId valid)` baru dalam pencarian. Tuple ini hanya progres, bukan key konsumsi. Tanpa progres, respons tidak lengkap, dan batas pekerjaan menghasilkan pemeriksaan belum lengkap/gagal, bukan kesimpulan tidak ada pembayaran; hasil parsial tidak digunakan.
- Kondisi berhenti pagination harus dibuktikan dari API nyata. Jumlah item lebih sedikit dari ukuran halaman tidak boleh menjadi satu-satunya asumsi berhenti bila cursor masih menyatakan ada data.
- Koneksi tanpa transaksi aktif tidak dipoll, termasuk ketika dashboard atau halaman pembayaran dibuka. Polling browser dan API baca status tidak memicu HTTP provider.
- Gangguan sementara menggunakan backoff. Penolakan kredensial yang terkonfirmasi tidak perlu diulang terus dengan token yang sama; perubahan kredensial memungkinkan pekerjaan aktif dicoba kembali dalam sisa jendelanya. Pekerjaan expiry tetap berjalan.
- Penolakan kredensial hanya berasal dari pola error yang telah diverifikasi, bukan semua timeout, HTTP error, atau respons gagal parsing.
- Restart melanjutkan pekerjaan yang masih relevan. Deadline yang sudah lewat tetap berlaku; restart tidak memberikan tambahan waktu pembayaran atau retry webhook.
- Klaim pemrosesan tepat sekali dibatasi pada efek internal yang dilindungi PostgreSQL. Pengiriman HTTP ke pihak luar dapat berulang dan harus menggunakan identitas event yang stabil.

### 8. Kredit dan pencatatan saldo

- Satu Kredit membayar Rp1 biaya layanan. Kredit bonus, pembelian, dan pemberian memiliki kegunaan sama; tidak dapat ditransfer, dicairkan, atau direfund.
- Biaya sama dengan Nominal pokok dikalikan tarif saat pembuatan, dibulatkan ke Kredit terdekat: pecahan di bawah 0,5 turun; pecahan 0,5 atau lebih naik. Tarif 0 menghasilkan biaya 0. Tidak ada biaya minimum tambahan.
- Contoh pada tarif 0,5%: Rp25.001 menghasilkan 125 Kredit; Rp25.100 menghasilkan 126 Kredit. Kode unik tidak ikut dasar biaya.
- Saat membuat transaksi biasa, saldo harus cukup untuk biaya transaksi tersebut. Tidak ada hold, reservation, atau pemotongan saat dibuat.
- Dua transaksi dapat lolos menggunakan saldo yang sama. Bila keduanya sukses, seluruh biaya dipotong, termasuk bila saldo menjadi negatif. Saldo negatif tidak membatalkan transaksi yang telah diterima.
- Transaksi biasa baru ditolak sampai saldo cukup lagi. Pembelian Kredit tetap diizinkan bagi akun yang tidak dibekukan meskipun saldo kosong/negatif; blokir transaksi biasa tidak menghalangi pemulihan saldo melalui pembelian Kredit.
- Gunakan ledger perubahan saldo dengan sumber operasi unik dan saldo tersimpan yang diperbarui secara atomik. Setiap posting memiliki jenis, delta, saldo sesudahnya, waktu, serta referensi sumber. Saldo harus dapat direkonsiliasi dengan ledger.
- Jenis dibedakan minimal: bonus registrasi, pembelian Kredit, pemberian Admin, biaya layanan, dan Penyesuaian kredit. Jangan menyebut promo gratis sebagai pembelian.
- Koreksi menambah catatan penyesuaian; tidak mengedit atau menghapus posting historis. Alasan dan actor Admin dicatat. Penyesuaian dapat memperbaiki penambahan maupun pengurangan yang keliru.
- Refund uang Pembayar dilakukan langsung oleh Pengguna dan tidak otomatis mengembalikan biaya Atlas. Atlas tidak menyediakan refund pembayaran maupun penarikan saldo Kredit pada versi ini.

#### Pembelian Kredit

- Nominal pokok minimum Rp10.000, maksimum Rp5.000.000, kelipatan Rp1.000. Batas ini adalah keputusan terbaru dan menggantikan gagasan awal tanpa maksimum.
- Pembayaran menggunakan Merchant Atlas, pengalokasian nominal, QRIS, dan state machine yang sama. Tidak dikenai biaya layanan Atlas.
- Kredit yang ditambahkan sama dengan Nominal pokok; Kode unik tidak menjadi Kredit. Pembelian Rp50.000 dengan kode 7 dibayar Rp50.007 dan menambah 50.000 Kredit.
- Penambahan Kredit berjalan dalam commit sukses pembayaran, tidak menunggu webhook eksternal atau browser. Callback, retry, atau refresh halaman tidak boleh menambah Kredit lagi.
- Penambahan saldo secara aritmetika menutup saldo negatif terlebih dahulu; tidak perlu dompet terpisah untuk utang.
- Pembelian yang sudah expired tetap expired. Admin dapat memeriksa pembayaran lalu membuat Penyesuaian kredit tertaut, menyimpan alasan dan referensi pembayaran serta mencegah penyelesaian bukti yang sama dua kali.
- Kontak bantuan pembelian Kredit adalah kontak Merchant Atlas. Merchant pengguna tidak menerima dana top-up dan tidak boleh dipilih sebagai penggantinya.
- Jika Merchant Atlas belum dikonfigurasi atau tidak dapat menerima transaksi baru, tampilkan kondisi pembelian Kredit tidak tersedia; tidak membuat pembayaran tanpa sumber yang valid.

#### Pemberian massal

- Admin memilih satu Pengguna, daftar Pengguna, atau seluruh akun terverifikasi yang ada saat tindakan dimulai. Untuk pilihan semua, snapshot penerima tidak bertambah ketika akun baru terverifikasi di tengah pekerjaan.
- Simpan tindakan dan daftar penerima secara persisten. Satu pasangan tindakan/penerima menghasilkan paling banyak satu posting Kredit.
- Proses dijalankan bertahap, menampilkan total, selesai, gagal, dan sisa; dapat dilanjutkan setelah restart tanpa mengulang penerima yang sudah berhasil.
- Alasan internal wajib. Pesan pengguna opsional; bila digunakan, judul dan isi teks biasa harus sama-sama terisi dan sama untuk seluruh penerima tindakan tersebut.
- Pemberian tanpa pesan tetap tercatat pada riwayat Kredit tetapi tidak membuat notifikasi pemberian.
- Posting Kredit, hasil penerima, dan notifikasi pesan dibuat atomik. Retry tindakan Admin juga mempunyai identitas operasi agar respons yang hilang tidak menciptakan batch baru tanpa sengaja.

### 9. Model data dan invariants PostgreSQL

| Kelompok record | Informasi dan constraint penting |
| --- | --- |
| Pengguna dan identitas | Email unik, metode login tunggal, identitas Google/password, verifikasi, onboarding permanen, blokir transaksi dan freeze terpisah |
| Sesi dan token akun | Pemilik/jenis sesi, hash token, expiry, pencabutan; token verifikasi/reset sekali pakai |
| API key | Pemilik, nama, identifier/prefix tampilan, hash, waktu dibuat/dicabut; tidak dapat membaca ulang rahasia |
| Merchant | Pemilik/kind pengguna atau Atlas, kode tetap unik dalam pemilik, payload, kontak, rentang kode, outlet, koneksi, konfigurasi webhook, arsip |
| Koneksi provider | Pemilik, jenis provider, kredensial terenkripsi/versinya, identitas sumber terverifikasi bila tersedia, kondisi akses dan status insiden |
| Transaksi pembayaran | Jenis pembayaran biasa/top-up, pemilik, Merchant/koneksi, nominal, snapshot tarif/biaya/QRIS/informasi, mode, callback, referensi, metadata, waktu, status/version, public token |
| Alokasi nominal aktif | Keunikan koneksi dan Total pembayaran selama pending/verifying; dilepas bersama status final |
| Idempotensi | Pemilik, operasi, key, representasi/hash intent, referensi hasil; key unik pada scope tersebut |
| Bukti provider | Provider, namespace sumber, ID asli sebagai string, status/nominal/waktu terverifikasi, provenance dan referensi konsumsi unik |
| Saldo dan ledger | Saldo integer bertanda, posting dengan sumber unik, jenis/delta/saldo setelah/ref/waktu; perubahan atomik |
| Pemberian dan penyesuaian | Actor/alasan, snapshot penerima, status per penerima, pesan opsional, referensi pembayaran/koreksi dan identitas operasi |
| Event dan delivery | Body event immutable, event ID/status version, run pengiriman/deadline, attempt/hasil, konfigurasi tujuan yang digunakan tanpa membocorkan secret |
| Notifikasi dan insiden | Pengguna, jenis, judul/isi/tautan, waktu/read state, kunci deduplikasi atau kelompok kejadian |
| Pekerjaan dan pengaturan | Due time, lease/generation, retry, expiry, pengaturan global berversi dan audit |
| Admin | TOTP terenkripsi, generasi autentikasi/sesi dan audit; token login tetap berasal dari environment |

- Gunakan foreign key, uniqueness, dan transaksi database untuk invariants, bukan hanya pemeriksaan aplikasi yang rentan race.
- ID transaksi provider dipertahankan sebagai string; jangan mengubahnya menjadi angka yang menghilangkan presisi atau leading zero.
- Snapshot transaksi tidak berubah ketika konfigurasi Merchant berubah. Pengecualian yang disepakati adalah tujuan/secret webhook terbaru untuk setiap percobaan pengiriman dan kredensial koneksi terbaru untuk akun yang sama.
- Index mendukung daftar transaksi per pemilik/merchant/status/waktu, lookup koneksi aktif, nominal aktif, identitas provider, due jobs, ledger, dan notifikasi belum dibaca. Tidak memindai seluruh riwayat pada setiap tick.
- Frontend tidak mempunyai kredensial database. Worker dan API menggunakan transaksi domain yang sama dan pool koneksi dengan batas yang terukur.

### 10. HTTP API dan idempotensi

- API integrasi memakai versi pertama dan autentikasi API key melalui bearer credential. Semua key Pengguna memiliki akses sama terhadap Merchant miliknya; tidak ada scope granular atau pengelolaan token provider melalui API integrasi awal.
- API dashboard memakai sesi Pengguna; API Admin memakai sesi Admin. Kredensial salah jenis tidak memberi akses ke kelompok endpoint lain.
- JSON dan error mempunyai bentuk konsisten. Error memuat kode mesin stabil, pesan yang dapat ditampilkan, rincian field jika relevan, dan request identifier. Tidak membocorkan kredensial atau keberadaan data milik akun lain.
- Angka nominal API merupakan integer IDR/Kredit; tarif decimal direpresentasikan tepat, misalnya sebagai string decimal. Timestamp memakai RFC 3339 UTC. Definisi bidang didokumentasikan bersama kontrak OpenAPI.

| Operasi integrasi | HTTP interface | Hasil utama |
| --- | --- | --- |
| Buat pembayaran | POST `/api/v1/transactions` | Transaksi baru atau hasil idempoten |
| Detail/status | GET `/api/v1/transactions/{id}` | Status terbaru dan data transaksi milik pemanggil |
| Daftar transaksi | GET `/api/v1/transactions` | Filter dan pagination stabil |
| Daftar Merchant | GET `/api/v1/merchants` | Kode, nama, kesiapan, alasan tidak siap tanpa rahasia |
| Saldo Kredit | GET `/api/v1/credit-balance` | Saldo terkini, termasuk nilai negatif |

- Pembuatan memerlukan `merchant_code`, `amount`, `mode`, dan header `Idempotency-Key`. Nilai `amount` adalah Nominal pokok; pemanggil tidak menentukan Kode unik hasil alokasi.
- `mode` adalah `payment_page` atau `qris_payload`. Mode payment page API memerlukan `callback_url`; mode payload tidak memerlukannya. Dashboard boleh membuat payment page tanpa callback.
- Field opsional: `reference_id`, deskripsi, dan metadata object berukuran terbatas. Perincian awal: referensi maksimal 128 karakter, deskripsi 255 karakter, metadata maksimal 4 KiB setelah encoding JSON UTF-8. Metadata tidak otomatis menjadi konten publik.
- Respons bersama memuat ID, Merchant, mode, status/version, Nominal pokok, Kode unik, Total pembayaran, biaya/tarif tersimpan, referensi/metadata, waktu dibuat, `expires_at`, dan akhir pengecekan. Mode halaman menambah `payment_url`; mode payload menambah `qris_payload` yang asli.
- Payload yang pernah diberikan tidak dapat dicabut dari aplikasi pemanggil. Respons status selalu mengungkap finalitas dan expiry sehingga integrasi dapat menghentikan tampilan; retry tidak menghasilkan QRIS atau waktu berlaku baru.
- Daftar mendukung Merchant, status, rentang waktu, ID transaksi, dan referensi. Gunakan pagination berbatas dengan urutan stabil dan cursor; metadata besar bukan bahan pencarian bebas yang wajib didukung.
- Pembayaran publik dibaca melalui token opaque yang tidak dapat ditebak, terpisah dari izin API Pengguna. Proyeksi publik hanya memuat informasi pembayaran yang diperlukan; tidak memuat saldo, metadata privat, token provider, secret, atau data Pengguna lain.
- API status publik hanya membaca hasil Atlas. Jangan menyediakan jalan pintas yang memanggil provider setiap kali Pembayar memeriksa status.
- Kode error minimum mencakup validasi input, autentikasi/metode login, email belum terverifikasi, akses dibekukan, blokir transaksi, Merchant tidak siap, Kredit tidak cukup, nominal tidak tersedia, dan konflik idempotensi.
- Status HTTP membedakan input tidak valid, tidak terautentikasi, akses ditolak, resource tidak ditemukan, serta konflik bisnis. Konflik idempotensi dan alokasi nominal yang habis menggunakan respons konflik yang terdokumentasi, bukan sukses dengan payload kosong.

#### Kontrak idempotensi

- Key merupakan string tidak kosong, maksimal 128 karakter dan case-sensitive; tidak wajib UUID. Dashboard boleh membuat UUID untuk setiap maksud pembuatan baru.
- Scope adalah pemilik akun dan operasi pembuatan, bukan API key. Rotasi key, dua key berbeda, dan jalur dashboard/API tidak boleh membuat retry dari intent sama menjadi efek tambahan.
- Bandingkan representasi intent yang deterministik: seluruh input yang memengaruhi transaksi, termasuk Merchant, nominal, mode, callback, referensi dan metadata. Urutan properti JSON tidak membuat intent berbeda; jangan memasukkan tarif/config terkini ke fingerprint retry.
- Permintaan serentak key sama harus terserialisasi. Pemenang membuat satu transaksi; pemanggil lain memperoleh hasil yang sama atau dapat mengulang setelah operasi berjalan selesai, tanpa entitas kedua.
- Setelah transaksi terbentuk, key terikat selama catatan disimpan. Key sama dengan intent berbeda ditolak. Retry identik mengembalikan status terbaru dengan snapshot nominal/QRIS/expiry asli.
- Retry tidak mengulang pemeriksaan saldo atau kelayakan pembuatan baru, tetapi autentikasi, pemilik, pencabutan API key, dan freeze tetap berlaku.
- Kegagalan validasi sebelum transaksi terbentuk tidak mengonsumsi key. Input dapat diperbaiki dan dicoba kembali; rollback tidak meninggalkan ikatan key palsu.

### 11. Webhook

- Event dibuat pada pembuatan `pending` dan setiap perubahan status berikutnya. Setiap event mempunyai ID unik, waktu kejadian, versi kontrak, ID transaksi, versi status monoton, dan snapshot data transaksi yang relevan termasuk referensi/metadata.
- Bedakan waktu event dari waktu pengiriman. Body event diserialisasi sekali dan dipertahankan immutable; retry tidak mengganti status di body dengan status terkini.
- Perincian event awal menggunakan jenis yang membedakan pending, verifying, success, dan expired. Status version dimulai dari pembuatan dan bertambah pada setiap transisi aktual; penerima dapat mengabaikan event lama.
- Pencatatan event/outbox berada dalam transaksi database yang sama dengan perubahan status dan efek Kredit. Pengiriman tidak berada dalam transaksi database tersebut.
- Jika URL tersedia saat event dibuat, buat run pengiriman otomatis dengan tenggat satu jam sejak event. Jika tidak tersedia, simpan event tanpa run otomatis; penambahan URL tidak melakukan backfill otomatis.
- Setiap percobaan memakai URL dan webhook secret terbaru yang tersedia ketika percobaan dimulai. Simpan identitas/versi konfigurasi yang dipakai, bukan rahasianya pada log. Body dan event ID tetap.
- Menghapus URL saat run aktif tidak membuat permintaan ke tujuan lama. Run menunggu konfigurasi yang dapat digunakan dalam sisa jendelanya dan tidak memperoleh tambahan tenggat.
- HTTP 2xx dianggap pengiriman diterima; kegagalan jaringan, timeout, serta status non-2xx dicatat dan dapat dicoba ulang. Tidak mengikuti redirect HTTP ke tujuan baru secara diam-diam.
- Perincian jadwal awal: upaya pertama segera, lalu jeda 10, 20, 40, 80 detik dan seterusnya secara eksponensial. Tidak memulai upaya baru sesudah tenggat satu jam. Waktu tunggu/jaringan tidak memperpanjang tenggat; timeout satu permintaan dibatasi, default 10 detik.
- Retry boleh mengirim event yang sudah diproses penerima. Penerima bertanggung jawab atas deduplikasi event ID; tidak ada jaminan urutan kedatangan.
- Kirim ulang manual membuat run baru dengan jendela satu jam dan event ID/body sama. Permintaan manual juga idempoten; tidak menumpuk beberapa run aktif identik karena klik ganda.
- Riwayat menampilkan event, upaya, waktu, tujuan, status HTTP/error yang disanitasi, dan hasil run. Pembelian Kredit diselesaikan melalui transaksi internal, tidak melalui webhook pengguna.

#### Signature yang dapat diimplementasikan

- Gunakan HMAC-SHA256 dengan key berupa byte UTF-8 dari string secret yang diberikan kepada Pengguna, tanpa decoding tambahan yang tidak didokumentasikan.
- Pesan yang ditandatangani adalah timestamp pengiriman Unix dalam detik sebagai teks ASCII, satu titik, lalu byte body HTTP persis sebagaimana dikirim.
- Header membawa event ID, timestamp, dan signature versi pertama: `X-Atlas-Event-Id`, `X-Atlas-Timestamp`, dan `X-Atlas-Signature`. Nilai signature berupa prefix `v1=` diikuti digest heksadesimal lowercase.
- Setiap upaya memakai timestamp dan signature baru; event ID dalam header harus sesuai dengan body yang ditandatangani.
- Panduan penerima menjelaskan verifikasi body mentah, pembandingan signature constant-time, toleransi timestamp awal 5 menit dengan jam tersinkronisasi, dan deduplikasi event ID. Timestamp lama di body event tidak menghalangi kirim ulang karena timestamp pengiriman selalu baru.
- Rotasi berlaku pada upaya berikutnya; request yang sudah dikirim dapat masih menggunakan secret lama. Tidak mengubah event atau membocorkan secret pada callback URL.

### 12. Notifikasi pengguna

- Kanal awal adalah inbox dashboard, bukan email notifikasi operasional. Setiap item memiliki judul, isi, waktu, read state, jenis, dan tautan ke objek terkait.
- Header menampilkan jumlah belum dibaca. Halaman mendukung daftar berhalaman, filter belum dibaca, tandai satu, dan tandai semua dibaca.
- Pemicu: token provider ditolak, koneksi bermasalah benar-benar pulih, webhook gagal setelah jendela retry, pembelian Kredit berhasil, saldo melintasi dari tidak negatif ke negatif, perubahan blokir/freeze, dan pesan pemberian Kredit Admin.
- Jangan mengirim notifikasi individual untuk setiap pembayaran pelanggan yang sukses.
- Insiden token dimulai saat penolakan terkonfirmasi pertama; kegagalan berulang atau token baru yang juga gagal tidak membuat notifikasi per tick. Insiden ditutup setelah akses nyata berhasil; baru insiden berikutnya boleh membuat peringatan baru.
- Gangguan sementara tetap terlihat pada kondisi koneksi; tidak disalahlabeli sebagai token invalid.
- Kegagalan webhook diringkas per Merchant. Perincian pengelompokan awal menggunakan satu notifikasi ringkasan untuk kegagalan run pada Merchant yang sama dalam satu jendela satu jam, dengan jumlah dan tautan ke daftar kegagalan.
- Notifikasi pembelian Kredit dan perubahan saldo negatif ditulis bersama posting yang memicunya. Notifikasi freeze dapat tersimpan walaupun Pengguna baru dapat membacanya setelah akses dibuka kembali.
- Pesan pemberian Kredit hanya dibuat bila judul dan isi diisi, setelah posting berhasil. Alasan internal Admin tidak otomatis diteruskan kepada Pengguna.
- Tautan notifikasi tetap melewati otorisasi dan menangani objek arsip atau log yang sudah melewati retensi dengan tampilan yang jelas.

### 13. Pengalaman frontend

#### Bahasa desain dan aturan styling

- Gunakan referensi Atlas Dashboard yang sudah diperiksa: palet cyan/teal, Inter untuk teks, Montserrat untuk heading, kartu membulat, sidebar desktop, dan panel navigasi mobile.
- Gunakan logo SVG yang diberikan pengguna serta pilihan tema light/dark/system. Pertahankan keterbacaan QRIS dengan latar dan kontras yang sesuai pada seluruh tema.
- shadcn/ui menggunakan Base UI. Project referensi visual yang memakai Radix tidak menjadi alasan membawa Radix ke implementasi baru.
- Class kustom Tailwind tidak memakai arbitrary value; nilai tambahan didefinisikan sebagai token tema CSS global yang dapat digunakan kembali. Arbitrary value bawaan komponen shadcn boleh dipertahankan; modifikasi komponen mengikuti aturan kustom.
- Form memiliki label, validasi field, status submit, pesan error, fokus yang jelas, dan perilaku keyboard. Daftar memiliki loading, empty, error, dan pagination states. Hindari mengandalkan warna saja untuk membedakan status pembayaran.

#### Landing page dan akun

- Landing page menjelaskan produk, QRIS milik pengguna, proses konfigurasi sampai pembayaran, model Kredit, provider awal, serta keterbatasan pencocokan dan expiry.
- Tersedia halaman syarat dan ketentuan serta kebijakan privasi yang mencerminkan perilaku produk dan retensi. Tidak mengklaim integrasi resmi, jaminan invoice provider, atau penegakan expiry QRIS oleh provider.
- Harga/tarif yang ditampilkan konsisten dengan konfigurasi global yang berlaku, dengan penjelasan bahwa transaksi menyimpan tarif ketika dibuat.
- Halaman login/registrasi menampilkan dua metode yang disediakan dan error metode berbeda. Verifikasi dan reset memiliki kondisi token invalid/expired dan jalur meminta tautan baru yang sesuai.
- Onboarding terpusat dan diutamakan untuk ponsel; tidak menyediakan bypass dashboard sebelum Merchant pertama disimpan.

#### Halaman pembayaran

- Halaman publik diakses melalui public token opaque tanpa login Pembayar. Tampilkan Merchant, deskripsi yang memang ditujukan publik, rincian nominal, QRIS selama berlaku, tenggat, instruksi, status, serta kontak WhatsApp yang tepat.
- Jangan menampilkan metadata privat, saldo, API key, token provider, atau detail akun Pengguna.
- Hitung tampilan countdown dari expiry server dengan memperhitungkan waktu server; jam browser bukan sumber keputusan status. QRIS disembunyikan saat expiry walaupun polling terakhir masih pending.
- Selama verifying tampilkan bahwa Atlas masih memeriksa pembayaran yang dilakukan tepat waktu. Setelah expired, gunakan kalimat pembayaran tidak terkonfirmasi dalam batas waktu, bukan pernyataan bahwa uang pasti tidak terkirim.
- Browser memeriksa API Atlas setiap 10 detik saat transaksi aktif dan tab terlihat. Jeda ketika tab tersembunyi; ketika kembali terlihat, periksa segera. Finalitas menghentikan polling.
- Pemeriksaan provider tetap berlangsung tanpa browser. Dua interval 10 detik dapat menambah jeda mendekati 20 detik selain latensi jaringan/provider; ini bukan SLA waktu deteksi maksimum.
- Setelah success atau expired, tampilkan hasil 5 detik lalu redirect jika callback ada. Tersedia tombol kembali sekarang; tidak redirect selama verifying. Tanpa callback, tetap tampilkan hasil.
- Callback merupakan URL kembali browser yang diberikan pemanggil. Tambahkan ID transaksi dan petunjuk status melalui query dengan encoding yang benar sambil mempertahankan query lain; tidak mengirim secret atau menganggap query sebagai bukti pembayaran.
- Kegagalan fetch menampilkan masalah koneksi dan mencoba kembali; tidak mengubah pembayaran menjadi expired/sukses berdasarkan kesalahan jaringan browser.

#### Dashboard Pengguna

- Ringkasan: Kredit, transaksi aktif, sukses, Nominal pokok berhasil, dan masalah koneksi. Angka Nominal pokok dibedakan dari Total pembayaran termasuk kode.
- Transaksi: daftar/filter/detail, buat transaksi, salin payment link/payload, bukti provider yang relevan, event dan upaya webhook, serta kirim ulang.
- Merchant: tambah, ubah yang diperbolehkan, dan arsip. Koneksi provider: kelola token sekali untuk Merchant yang berbagi koneksi dan tampilkan kondisi serta waktu pengecekan terakhir.
- Kredit: buat pembelian, lihat status/history, dan lihat semua posting pembelian, bonus/pemberian, biaya, serta penyesuaian.
- API key: nama, pembuatan/tampilan sekali, identifier yang disamarkan, dan pencabutan. Tidak menyediakan tombol membaca ulang key mentah.
- Notifikasi: inbox dan unread badge yang diperbarui setiap 30 detik saat dashboard aktif, serta saat kembali ke tab.
- Akun: email/metode login dan pengelolaan password untuk akun yang memang menggunakan password.
- Tombol pembuatan mengikuti readiness dan saldo yang diketahui untuk UX, tetapi backend tetap menjadi otoritas; respons konflik aktual ditampilkan tanpa menciptakan pembayaran kedua.

#### Dashboard Admin

- Ringkasan: pengguna, transaksi, pembelian Kredit, biaya layanan, dan masalah operasional.
- Pengguna: identitas, saldo/riwayat, blokir transaksi, freeze, dan pembukaan pembatasan.
- Transaksi: pencarian transaksi biasa/top-up, snapshot, status, dan bukti pencocokan.
- Kredit: pemberian tunggal/massal, pesan opsional, progres, hasil per penerima, dan penyesuaian tercatat.
- Merchant Atlas: konfigurasi pembayaran pembelian Kredit dan kontak bantuan.
- Operasional: koneksi, pekerjaan pengecekan, waktu keberhasilan/gagal terakhir, run webhook, dan ringkasan error yang disanitasi.
- Pengaturan: tarif dan expiry global untuk transaksi baru. Audit: actor, tindakan, waktu, alasan, sasaran, serta hasil.
- Tampilan diagnostik tidak menampilkan kredensial utuh. Satu Admin memiliki akses penuh; tidak ada role, undangan admin, atau hierarki izin.

### 14. Pembatasan akun dan autentikasi Admin

- Blokir transaksi menghentikan pembayaran biasa baru, tetapi mengizinkan login, riwayat, pembelian Kredit, dan kelanjutan transaksi aktif/webhook.
- Freeze merupakan tindakan terpisah yang mencabut sesi Pengguna dan menolak API key selama freeze. Pembayaran baru dan pembelian Kredit baru dihentikan; saldo, riwayat, halaman pembayaran yang sudah dibagikan, transaksi aktif, dan webhook dipertahankan.
- Membuka freeze memungkinkan login baru dan penggunaan key yang belum dicabut; sesi lama yang telah dicabut tidak hidup kembali.
- Admin login menggunakan token environment dan TOTP. Sesi Admin opaque disimpan di PostgreSQL, maksimal 1 jam, dengan cookie berbeda dari sesi Pengguna. Token environment tidak dikirim ulang pada setiap operasi dashboard.
- Konfigurasi TOTP disimpan terenkripsi di PostgreSQL dengan kunci dari environment. Tidak ada login Admin yang melewati TOTP karena konfigurasi belum dibuat.
- CLI Go menyediakan inisialisasi dan reset TOTP melalui akses server. Reset mengganti konfigurasi serta mencabut seluruh sesi Admin lama secara konsisten.
- Penggantian token Admin dilakukan melalui environment lalu pemuatan ulang proses terkait. Pemulihan TOTP tidak membutuhkan metode login Admin tambahan atau role lain.
- Audit dicatat untuk perubahan konfigurasi, pembatasan akun, pemberian/penyesuaian Kredit, perubahan Merchant Atlas, dan pemulihan Admin; rahasia tidak dimasukkan dalam alasan/log.

### 15. Deployment, routing, dan state persisten

- Target awal satu server dengan lima service Docker Compose: Caddy, frontend web, Go API, Go worker, dan PostgreSQL. API dan worker memakai image sama dengan mode proses berbeda.
- Caddy menjadi pintu masuk satu origin publik. Semua request pada `/api` dan turunannya menuju Go dengan prefix tetap; request lain, termasuk aset dan halaman SSR, menuju TanStack Start.
- Routing API mencakup autentikasi, dashboard Pengguna, Admin, dan API integrasi versi pertama. Halaman pengguna, Admin, dan pembayaran mempunyai kelompok path masing-masing pada frontend.
- Request API tidak dikenal tetap memperoleh respons API dari Go, bukan HTML fallback frontend. Prefix tidak dihapus secara tidak sengaja oleh proxy.
- Browser memakai URL API relatif. SSR dapat memanggil Go melalui alamat internal dengan meneruskan konteks sesi yang diperlukan; URL publik/callback dibangun menggunakan origin publik yang dikonfigurasi.
- Satu origin menghindari kebutuhan CORS lintas domain antara dashboard dan API. Cookie Pengguna/Admin berbeda dan operasi berbasis sesi tetap menerapkan pemeriksaan asal/CSRF yang sesuai.
- Seluruh data aplikasi persisten, termasuk sesi, idempotensi, lease pekerjaan, saldo/ledger, event, retry, notifikasi, dan konfigurasi, berada di PostgreSQL. Tidak memerlukan Redis, database in-memory tambahan, broker, atau penyimpanan sesi berbasis RAM saja.
- Sertifikat TLS dan state operasional Caddy memakai volume persisten; hal ini berbeda dari database aplikasi. PostgreSQL juga mempunyai volume data persisten.
- Worker/API berkomunikasi melalui state database; frontend bukan coordinator pekerjaan. Batas pool dan konkurensi mencegah worker menghabiskan seluruh koneksi yang dibutuhkan request interaktif.
- Health/readiness dan penghentian proses memungkinkan operasi melihat API/worker/database yang bermasalah. Shutdown menghentikan claim baru dan meninggalkan pekerjaan dalam keadaan yang dapat dipulihkan.
- Domain produksi, kredensial Google/Resend/provider, token Admin, dan kunci enkripsi merupakan konfigurasi deployment. Tidak menyimpannya sebagai konstanta source atau contoh rahasia nyata.

### 16. Retensi dan kapasitas

| Data | Kebijakan |
| --- | --- |
| Transaksi, ledger Kredit, penyesuaian, bukti minimum pencocokan | Tidak dihapus otomatis |
| Ikatan idempotensi dan identitas provider yang sudah digunakan | Mengikuti riwayat transaksi |
| Body event webhook | Dipertahankan bersama transaksi agar dapat dikirim ulang |
| Log upaya webhook | 30 hari |
| Notifikasi pengguna | 90 hari |
| Respons mentah provider untuk diagnostik | 7 hari; bukti minimum yang mendukung pembayaran tetap disimpan |

- Pembersihan tidak menghapus deduplikasi, bukti pembukuan, atau body event hanya karena attempt log sudah lewat retensi. Tampilan riwayat membedakan data yang memang telah dibersihkan dari tidak adanya kejadian.
- Respons mentah diagnostik disanitasi dan dibatasi; tidak menyimpan kredensial request. Tidak menggandakan snapshot identik tanpa kebutuhan diagnostik pada setiap polling.
- Target uji awal adalah 1.000 transaksi aktif bersamaan. Laporkan jumlah koneksi provider, jumlah halaman provider, distribusi Merchant, browser aktif, request rate, latensi, dan pemakaian database; angka transaksi saja bukan ukuran beban lengkap.
- Ini target pengujian, bukan batas produk maupun janji kapasitas yang telah terbukti. Skala ratusan ribu/jutaan memerlukan evaluasi berdasarkan hasil pengukuran dan arsitektur server berikutnya.

### 17. Kontrak Shopee dan penerimaan risiko bukti terbatas

- ShopeePay merchant adalah satu-satunya provider awal dan menggunakan HTTP API, bukan browser automation. Adapter mengambil daftar dengan pagination dan detail hanya bila diperlukan oleh bukti/hasil yang memang digunakan.
- Riset awal pihak ketiga tetap ilustratif. Tiket 02 kini menyediakan [kontrak executable](../../docs/shopeepay-contract.md), capture manual berwenang, konfirmasi semantik pemilik, dan replay offline; ini bukan pengujian live oleh agen atau dokumentasi API resmi.
- Pemilik memilih melanjutkan platform dari tes terbatas dengan HTTP langsung yang meniru portal, bukan browser automation. [ADR 0001](../../docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md) mencatat trade-off: ketidakcocokan ditangani saat ditemukan, bukti menyeluruh bukan syarat mulai implementasi.
- Amount string grouped-dot adalah bruto Pembayar; status 1 processing/3 success/5 failed berdasarkan konfirmasi, capture nyata baru status 3. Kode 2/4/lain unknown. Makna waktu dan namespace mengikuti §6; cakupan token, identitas permanen, rotasi, format/enum lain, serta latensi masih batas bukti, bukan gate tiket 02.
- Request list: pageSize 30, paymentMethodList [80058001], transactionTypeList [1], serviceList [1,3], sorter createTime descend; header Origin/Referer/User-Agent/X-Timestamp-Ms mengikuti kontrak. Semua outlet diambil, lalu persamaan tepat storeName di Atlas. Jalur normal list-only; tidak memanggil detail untuk dekorasi.
- Capture berurutan memakai pageSize 10: 10+10+4 record lalu terminal; cursor request halaman 2–4 identik dan asli menurut pemilik. Terminal menghilangkan list/next_position, menyisakan last_position serta tiga agregat string; halaman pendek masih memerlukan request selanjutnya. Cursor/progres serta batas 100 halaman pada probe mengikuti kontrak, tanpa mengklaim snapshot atau HTTP stateless telah terbukti.
- Jangan menormalisasi nominal dengan membuang semua titik/koma. Nilai seperti `15000.00` tidak boleh menjadi 1.500.000. Parser harus mengikuti format yang terbukti dan menolak format ambigu sebagai hasil yang belum dapat dicocokkan.
- Jangan menyamakan waktu pembuatan dengan waktu pembayaran berhasil. Uji batas sebelum/sesudah expiry dan data yang baru muncul belakangan secara terkontrol; pengamatan nyata yang tersedia dicatat pada tiket 10 tanpa memaksakan kondisi provider yang tidak dapat dikendalikan.
- ID/nama outlet, token, atau contoh ID konkret tidak membuktikan identitas akun permanen ataupun keunikan global. Pertahankan namespace koneksi saat token akun sama berubah; akun berbeda bukan rotasi. Token portal adalah rahasia, bukan API key resmi/Atlas; riwayat belum berubah bertahun-tahun tidak menjamin permanen.
- Status atau format yang tidak dikenal menghasilkan diagnostik dan tidak membuat transaksi sukses. Ketidaklengkapan adapter tidak boleh ditutupi dengan tebakan agar tes happy path lulus.
- Uji QRIS hasil konversi pada alur pembayaran nyata yang terkontrol. Dukungan provider/aplikasi Pembayar tidak dianggap terbukti hanya karena TLV dan CRC valid.
- HTTP 200 + integer code 200020 teramati untuk token sengaja salah, bukan bukti expiry. Timeout/429/5xx berbeda dari penolakan token; error tak dikenal tidak dianggap sukses atau otomatis memblokir kredensial. Gunakan struktur envelope untuk gagal aman tanpa menebak enum error.
- Tiket 02 selesai sebagai kontrak offline; tidak menunggu capture tambahan/rotasi/enum lain. Adapter HTTP dan QRIS hasil Atlas tetap tiket 10, provider uji tiket 09. Akses live yang benar-benar belum tersedia atau ketidakcocokan konkret dilaporkan spesifik; fixture tidak menggantikan klaim pembayaran nyata dan risiko diterima tidak melonggarkan uang/waktu/finalitas.

## Testing Decisions

### Seam utama dan prinsip

- Seam utama adalah interface HTTP Go terhadap PostgreSQL 18 nyata, dengan worker yang menjalankan jalur produksi. Harness mengatur waktu, restart, dan respons provider/email/webhook eksternal tanpa menambah endpoint produksi khusus tes.
- Test yang baik memeriksa perilaku yang dapat diamati: respons, status, saldo/riwayat, payload QRIS, event yang diterima endpoint uji, notifikasi, dan hasil sesudah restart. Hindari menguji nama fungsi privat, susunan layer, jumlah panggilan repository, atau SQL tertentu.
- PostgreSQL tidak diganti map in-memory untuk pengujian transaksi/konkurensi; uniqueness, rollback, lock, dan durabilitas adalah bagian perilaku yang wajib dibuktikan.
- Provider uji mengendalikan halaman, waktu munculnya data, status, nominal, identitas, timeout, dan penolakan kredensial. Gunakan adapter nyata dengan HTTP fixture ketika memverifikasi parsing provider, bukan hanya fake yang sudah mengembalikan data ternormalisasi ideal.
- Tambahkan browser end-to-end pada perjalanan yang hanya dapat dibuktikan melalui UI dan routing. Jangan menduplikasi seluruh matriks backend melalui browser.
- Tidak ada prior art pengujian aplikasi dalam repo saat ini. Project Atlas Dashboard hanya referensi visual, bukan dasar untuk mengasumsikan test harness atau komponen Radix dapat digunakan ulang.

### Matriks penerimaan backend

1. Registrasi dan verifikasi berulang hanya membuat satu akun serta satu bonus 1.000 Kredit; callback Google berulang juga tidak menggandakan bonus.
2. Email terdaftar pada satu metode menolak metode lain. Reset password tidak mengubah akun Google menjadi akun dua metode.
3. Link expired/terpakai tidak dapat digunakan; reset mencabut sesi lama; sesi Pengguna dan Admin tidak dapat saling menggantikan.
4. Pengguna belum verifikasi/onboarding tidak dapat melewati guard melalui request langsung. Merchant pertama yang valid lokal membuka dashboard tanpa satu pun request provider.
5. Browser kedua sebelum onboarding selesai melihat form; setelah selesai, arsip Merchant terakhir atau token invalid tidak mengunci dashboard kembali.
6. QRIS teks/gambar menghasilkan konfigurasi setara; CRC rusak, input dinamis, duplikasi tag, dan payload malformed ditolak. Periksa QRIS hasil API memakai validator independen untuk nominal, tipe, CRC, dan preservasi tag.
7. Beberapa Merchant berbagi satu koneksi tanpa pekerjaan provider per Merchant. Filter outlet terisi tidak menerima catatan outlet lain; kosong menerima sumber koneksi sesuai ketentuan.
8. Merchant/QRIS/koneksi tidak dapat dipindah ketika transaksi aktif; rotasi token akun yang sama tidak mereset konsumsi ID provider.
9. Nominal pokok berbeda dengan Kode unik berbeda tetapi total sama tidak dapat dialokasikan bersamaan pada koneksi sama. Koneksi berbeda dapat memakai total sama.
10. Permintaan bersamaan tidak melewati constraint alokasi. Rentang tunggal, rentang habis, kandidat di atas batas kanal, dan random collision tanpa exhaustion menghasilkan perilaku benar.
11. Setelah final, nominal dapat digunakan kembali; selama verifying tetap terkunci. Pemakaian ulang nominal tidak melepaskan deduplikasi ID provider.
12. Retry dengan key sama, lintas API key dan pada request serentak, hanya membuat satu pembayaran/event/alokasi. Key sama dengan payload berbeda ditolak setelah terikat.
13. Validasi gagal sebelum pembuatan tidak mengikat key. Respons hilang setelah commit lalu retry mengembalikan transaksi/status terbaru dengan nominal dan expiry asli.
14. Retry existing setelah saldo turun atau Merchant diarsipkan tidak membuat efek baru; key dicabut atau akun freeze tetap menolak akses.
15. Perubahan tarif/expiry global tidak mengubah transaksi lama. Perhitungan half-up mencakup tepat 0,5, sedikit di bawahnya, tarif nol, biaya nol, dan Nominal pokok tanpa kode.
16. Saldo 1.000 menerima dua transaksi berbiaya 750 tanpa hold. Keduanya sukses, saldo akhir −500, masing-masing biaya hanya sekali; pembayaran baru yang memerlukan saldo ditolak.
17. Ledger dan saldo tetap cocok setelah posting bersamaan, retry, rollback, bonus, top-up, pemberian massal, dan penyesuaian.
18. Pembelian Kredit memvalidasi minimum, maksimum, kelipatan, tanpa biaya, tanpa tambahan Kredit dari kode, dan keberhasilan tepat sekali.
19. Top-up dapat memulihkan saldo negatif. Blokir transaksi biasa tidak menghentikan top-up; freeze menghentikan pembuatan keduanya tetapi tidak menghentikan hasil transaksi yang sudah ada.
20. Pembelian expired tetap expired setelah penyesuaian; upaya mengoreksi bukti yang sama dua kali tidak menambah saldo lagi.
21. Sukses memerlukan semua syarat: sumber/outlet, status, nominal, waktu, identitas, dan jendela penerapan. Kurang/lebih/pecahan pembayaran serta status unknown tidak lolos.
22. Beberapa kandidat, termasuk yang berada pada halaman provider berbeda, dipilih berdasarkan hasil lengkap dengan tie-break deterministik.
23. ID provider sama pada beberapa halaman, beberapa poll, atau dua worker tidak menghasilkan settlement ganda. Scope ID diuji sesuai asumsi operasional koneksi persisten (§6/17), termasuk token akun sama berubah; tes terkontrol bukan bukti kestabilan provider lintas rotasi nyata.
24. Batas waktu diuji tepat sebelum, tepat pada, dan sesudah created/expiry/akhir pengecekan, termasuk presisi timestamp provider yang berbeda.
25. Pembayaran sebelum expiry yang terdeteksi dalam 2 menit tambahan dapat sukses; pembayaran setelah expiry atau hasil yang baru dapat diterapkan setelah akhir pengecekan tidak sukses.
26. Race expiry/sukses menghasilkan satu status final dan efek saldo yang sesuai. Tidak ada transaksi expired yang kemudian sukses karena job lambat.
27. Restart sebelum/sesudah commit status dan posting tidak menggandakan biaya/Kredit atau menghilangkan event. Restart setelah deadline tidak memperpanjang masa berlaku.
28. Koneksi tanpa transaksi aktif tidak menimbulkan request provider. Seribu transaksi pada satu koneksi menggunakan satu pekerjaan polling terkoordinasi.
29. Gangguan satu koneksi tidak menghentikan seluruh koneksi lain. Lease kedaluwarsa, worker lama, pagination tidak selesai, cursor berulang dengan/tanpa progres, batas pekerjaan, serta respons lambat ditangani tanpa settlement parsial yang salah.
30. Kredensial invalid memblokir transaksi baru terkait dan menghasilkan satu insiden. Pembaruan token mengizinkan percobaan tetapi baru akses sukses menghasilkan notifikasi pulih.
31. HTTP timeout sementara tidak dianggap token invalid dan tidak otomatis memblokir pembuatan.
32. Event pending/verifying/success/expired mempunyai versi monoton, body immutable, dan komitmen atomik dengan efek domain.
33. Webhook tanpa URL tetap mempunyai event tetapi tidak dikirim otomatis ketika URL baru ditambahkan. Kirim ulang manual bekerja menggunakan event yang sama.
34. Verifikasi HMAC memakai byte body asli; perubahan satu byte, timestamp, atau secret membuat validasi gagal. Retry memakai event ID sama dengan timestamp/signature baru.
35. Retry webhook mematuhi jadwal dan berhenti pada satu jam; timeout, non-2xx, respons hilang setelah penerima memproses, serta urutan event terbalik tidak menggandakan efek internal.
36. URL/secret diubah di tengah retry: upaya baru memakai konfigurasi baru dengan body/event lama. Request yang sudah terkirim tidak diasumsikan dapat ditarik kembali.
37. Manual replay mendapat run baru tanpa mengganti event ID atau memotong/menambah Kredit. Klik ganda tidak membuat run identik berlebihan.
38. Bulk grant memakai snapshot penerima; pendaftaran/verifikasi selama proses tidak menambah penerima. Restart tidak menggandakan posting/notifikasi dan progres akhirnya sesuai hasil.
39. Pesan opsional memerlukan judul dan isi bersama; alasan internal tidak bocor. Tanpa pesan tidak ada notifikasi pemberian.
40. Deduplikasi insiden token, pengelompokan kegagalan webhook, negative-balance crossing, dan read/unread bekerja meskipun event diulang.
41. Blokir dan freeze mempunyai efek berbeda, tetap mempertahankan transaksi aktif serta webhook. Pembukaan freeze tidak menghidupkan sesi yang sudah dicabut.
42. CLI reset TOTP mengganti konfigurasi dan mencabut sesi Admin; konfigurasi belum diinisialisasi tidak memberi login tanpa TOTP.
43. Pengguna tidak dapat membaca/mengubah transaksi, saldo, Merchant, key, atau notifikasi akun lain. Public token hanya mengembalikan proyeksi publik.
44. Retensi membersihkan log/notifikasi/raw response yang waktunya habis tanpa menghapus ledger, consumed IDs, ikatan idempotensi, bukti minimum, atau event untuk replay.

### Pengujian browser dan deployment

- Perjalanan inti: registrasi/verifikasi/onboarding, login Google melalui adapter identitas uji, form Merchant dan error lokal, pembuatan pembayaran, serta pembelian Kredit.
- Halaman publik: tampilan rincian, QRIS tersembunyi pada expiry meskipun status poll tertunda, verifying, hasil final, redirect 5 detik/tombol kembali, dan transaksi tanpa callback.
- Interval browser 10 detik, pause/resume visibility, final stop, dan notifikasi 30 detik diuji dengan waktu terkontrol; tidak menggunakan sleep panjang.
- Dashboard: filter/pagination, salin link/payload, API key sekali tampil, webhook replay, inbox/read state, dan akses tetap setelah Merchant diarsipkan.
- Admin: login token/TOTP uji, perubahan tarif/expiry hanya untuk transaksi baru, block/freeze, pemberian massal dengan pesan, serta penyesuaian tertaut.
- Periksa responsif mobile/desktop, akses keyboard, label form, dan tema light/dark/system pada halaman representatif. Review visual dibandingkan referensi desain tanpa mengunci setiap pixel atau class bawaan library.
- Smoke deployment melalui Caddy membuktikan frontend SSR/aset, routing API dengan prefix tetap, API 404 tidak menjadi HTML frontend, cookie Pengguna/Admin, dan callback autentikasi menggunakan origin publik.
- Restart API/worker dengan database yang sama membuktikan sesi, pekerjaan, dan catatan transaksi tetap persisten. Worker tidak memerlukan frontend atau browser tetap hidup.

### Pengujian kapasitas dan kontrak provider

- Uji 1.000 transaksi aktif menggunakan provider terkontrol dengan setidaknya profil satu koneksi padat, banyak koneksi sedang, dan banyak koneksi kecil. Sertakan pagination serta koneksi lambat/gagal.
- Ukur request provider per koneksi, antrean, interval aktual, latensi API, waktu settlement, penggunaan pool, dan kestabilan saldo/event. Jangan mengklaim SLA dari target jumlah transaksi saja.
- Beban browser mencakup polling status 10 detik dan inbox 30 detik sesuai jumlah halaman aktif, terpisah dari jumlah transaksi yang tetap dipantau tanpa browser.
- Fixture Shopee menguji normalisasi nominal, waktu, status, ID dan pagination berdasarkan capture/konfirmasi pemilik serta asumsi yang tercatat; fixture sintetis dibedakan dari pengamatan provider. Parsing fixture melalui adapter nyata harus menghasilkan keputusan domain yang sama dengan ekspektasi independen.
- Bukti integrasi nyata dan QRIS yang dapat dibayar dicatat sebagai hasil verifikasi tersendiri; fake provider tidak dianggap membuktikan perilaku Shopee.

## Out of Scope

- Provider selain ShopeePay merchant, browser automation provider, dan penerimaan webhook dari aplikasi pembaca notifikasi Android pada versi awal.
- Integrasi resmi PJP, penerbitan invoice provider, QRIS yang expiry-nya ditegakkan provider, jaminan keterikatan pembayaran dengan invoice, atau jaminan tidak ada salah kait.
- Penampungan/pencairan dana pembayaran Pengguna oleh Atlas, refund uang Pembayar, refund/transfer/penarikan Kredit, dan KYC tambahan.
- Penahanan Kredit, saldo yang dijamin tidak pernah negatif, tarif khusus per Pengguna, serta expiry yang diatur Pengguna/Merchant.
- Pembayaran parsial, penggabungan beberapa pembayaran, toleransi nominal kurang/lebih, pembatalan, paksa sukses, dan pembukaan kembali status final.
- Penggabungan/penautan metode login pada satu email, organisasi/tim Pengguna, multi-Admin, RBAC Admin, dan izin granular per API key.
- Notifikasi operasional melalui email, push, atau WhatsApp otomatis. WhatsApp yang ditampilkan adalah kontak bantuan, bukan integrasi pengiriman pesan.
- Redis, database in-memory persisten tambahan, broker eksternal, Kubernetes, serta janji kapasitas ratusan ribu/jutaan pada peluncuran awal.
- SSE/WebSocket untuk pembaruan browser pada versi awal; interval HTTP polling telah disepakati.
- Menyalin implementation Radix dari referensi visual, CMS marketing, atau fitur tambahan yang tidak tercakup user stories dan keputusan ini.
- Menetapkan identitas legal, domain produksi, kredensial nyata, atau menyatakan syarat produk sebagai opini hukum. Nilai operasional tersebut disediakan saat deployment.
- Membuat aplikasi, migrasi, atau provisioning server sebagai bagian dari tugas penerbitan spesifikasi ini.

## Further Notes

### Sumber keputusan

- [Glosarium domain](../../GLOSSARY.md) menjadi acuan istilah.
- [Catatan Q1–Q55](./discussion-decisions.md) mempertahankan asal keputusan dan koreksi selama grilling. Spesifikasi ini merupakan dokumen kanonis untuk implementasi; rekomendasi lama yang ditolak tidak boleh dihidupkan kembali.
- [Konsep awal](../../research-docs/README.md), [riset Shopee](../../research-docs/shopeepay-merchant-transaction.md), dan [konversi QRIS](../../research-docs/qris-static-to-dynamic.md) menyediakan konteks awal. Keputusan terbaru dalam spesifikasi ini mengatasi konflik dengan konsep awal.
- [Logo SVG](../../research-docs/logo.svg) sudah tersedia. Referensi visual yang ditemukan adalah project Atlas Dashboard di `/home/arrosa/projects/atlas/atlas-dashboard`, bukan lokasi relatif awal yang tertulis pada konsep.
- Repo referensi provider diperiksa pada [commit 4fbcbd0ad380cc232890e563bcabfec0ad313faa](https://github.com/ahmadzakiyox/shoppepay-api-gateway/tree/4fbcbd0ad380cc232890e563bcabfec0ad313faa). Tidak ditemukan rekaman respons mentah/fixture yang membuktikan namespace ID, format nominal, identitas akun, atau arti waktu keberhasilan. Source publik terobfuscasi tidak dijalankan.
- Sumber primer batas kanal: [PADG 24/1/PADG/2022](https://www.bi.go.id/id/publikasi/peraturan/Pages/PADG_240122.aspx), berlaku 1 Maret 2022, dan [halaman QRIS Bank Indonesia](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/kanal-layanan/QRIS/default.aspx) yang saat diperiksa masih menyebut maksimum Rp10 juta per transaksi. Limit aktual provider/akun tetap dapat membatasi kemampuan membayar.
- Rujukan deployment yang diperiksa: [Caddy handle](https://caddyserver.com/docs/caddyfile/directives/handle), [reverse proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy), [Automatic HTTPS](https://caddyserver.com/docs/automatic-https), dan [jaringan Docker Compose](https://docs.docker.com/compose/how-tos/networking).

### Batas bukti dan urutan pengerjaan

- Pengguna telah menyatakan pengujian Shopee memberikan hasil konsisten. Dokumen yang tersedia belum cukup untuk menyimpulkan seluruh kontrak data; kedua pernyataan tersebut tidak bertentangan.
- Kontrak tiket 02 membedakan capture, konfirmasi pemilik, dan asumsi operasional. Pemilik menerima risiko bukti terbatas untuk melanjutkan HTTP langsung; jangan meminta ulang pembuktian pendekatan, identitas lintas akun, atau rotasi sebagai gate pengerjaan.
- Mulai dengan kontrak adapter/fixture serta fondasi identitas, Merchant, PostgreSQL, dan seam pengujian. Lanjutkan satu jalur lengkap pembuatan–pencocokan–Kredit–event sebelum memperluas dashboard dan operasi massal.
- Fakta provider yang belum dapat dibuktikan dicatat sebagai batas bukti/risiko diterima, bukan otomatis blocker integrasi. Blocker hanya untuk akses live yang diperlukan atau ketidakcocokan konkret; implementasi tidak boleh menyatakan pembayaran nyata lulus hanya karena fake provider lolos.
- Spesifikasi siap untuk agent mencakup pekerjaan verifikasi tersebut. Bukti eksternal yang belum tersedia tidak boleh dilabeli sebagai hasil pengujian yang sudah lulus.
- Trade-off yang layak dicatat sebagai ADR saat implementation dirancang adalah pencocokan tidak resmi dengan expiry final dan biaya sukses tanpa penahanan Kredit. Pemilihan library kecil atau konfigurasi proxy yang mudah diganti tidak otomatis memerlukan ADR.

### Definisi selesai

- User stories dan matriks penerimaan yang relevan tercakup oleh implementasi serta pengujian perilaku; seluruh perubahan saldo/status/event memiliki bukti konkurensi dan restart-safe yang memadai.
- Kontrak HTTP/OpenAPI, signature webhook, error bisnis, konfigurasi deployment, dan operasi CLI sesuai dengan keputusan di atas serta dapat digunakan oleh integrator tanpa membaca implementation.
- Jalur email, identitas, dan provider mempunyai bukti pengujian yang dibedakan antara fixture dan integrasi nyata. Ketergantungan deployment yang belum diberikan dinyatakan secara eksplisit.
- Review UI mencakup semua permukaan, tema, responsivitas, dan aturan Tailwind/Base UI. Hasil uji kapasitas melaporkan profil beban dan temuan, bukan hanya angka lulus.
- Data bisnis tetap hanya di PostgreSQL, tidak ada perubahan keputusan produk yang disisipkan diam-diam, dan pekerjaan integrasi yang belum terverifikasi tetap terlihat sampai diselesaikan.
