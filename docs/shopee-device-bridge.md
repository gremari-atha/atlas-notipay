# Penghubung perangkat ShopeePay milik pengguna

> **Arsip, 2026-12-08:** provider dan ekstensi telah dihapus (ADR 0004).
> Langkah pemasangan/perintah di bawah tidak berlaku. Gunakan [sesi GoPay](provider-sessions.md).

**Uji terbatas, bukan klaim siap produksi.** Persetujuan pemilik mengizinkan tahap
perangkat memakai browser nyata, tanpa browser automation (ADR 0003). Penerimaan
login penuh dan refresh **belum terbukti live**. OTP kemudian dilaporkan diterima
pemilik; itu bukan jaminan kesesuaian binding report pada semua lingkungan.
Tidak ada nomor/password/OTP asli yang diperlukan untuk memasang atau menguji
fixture. Jangan mengirim rahasia lewat chat, tiket, HAR, trace, screenshot, atau log.

Pembaruan 2026-12-07: pengguna melaporkan OTP asli sudah diterima, tetapi login
berhenti `recovery_required`. Ini membuktikan pengiriman pada percobaan tersebut
menurut laporan pengguna, bukan login/refresh penuh. Kode baru menampilkan baris
**Diagnosis aman** untuk kegagalan berikutnya; percobaan lama tidak memiliki
detail tahap yang bisa dipulihkan secara retrospektif.

Percobaan berikutnya mencapai `account_sso · unsafe_redirect · HTTP 302` menurut
baris diagnosis pemilik: respons verifikasi dan identitas sesi akun lolos validasi
Atlas, lalu redirect SSO ditolak sebelum discovery. Penyebab penolakan/tujuan
aslinya belum tersimpan. Kode kini menambahkan label `redirect … · host … · rute
… · hop …` tanpa query/token atau rute mentah. Ini penambahan observabilitas,
**bukan perbaikan redirect yang sudah terbukti**. Jangan mengulang OTP lama atau
berulang kali meminta OTP; bila pemilik memilih satu uji baru setelah rebuild,
kirim hanya baris diagnosis tersebut. Ekstensi tidak berubah/tidak perlu reload.

## Cara uji manual berizin

1. Rebuild Atlas dengan konfigurasi lokal yang biasa dipakai. Jangan mengganti
   kunci enkripsi/menghapus volume. Agen tidak menyalakan stack live pengguna.
2. Pada Chrome/Chromium desktop, buka `chrome://extensions`, aktifkan Developer
   mode, pilih **Load unpacked**, lalu direktori
   `browser/shopee-device-bridge` dari checkout ini. Ini pemasangan lokal untuk
   uji; belum tersedia di store atau menjadi jalur distribusi produksi.
3. Buka Atlas pada **HTTPS atau localhost**, masuk ke akun milikmu, lalu dari
   onboarding/Merchant/koneksi pilih ShopeePay dan **Siapkan perangkat ShopeePay**.
   Tidak ada request Shopee dari tombol ini. Satu pairing aktif per tab Atlas.
4. Klik ikon ekstensi di tab Atlas. Periksa origin tujuan yang ditampilkan,
   kemudian **Pasangkan dan buka portal resmi**. Tindakan ini membuka portal
   Shopee dan dapat mengirim telemetry perangkat normal oleh SDK portal.
   **Tidak perlu login atau meminta OTP di portal.** Jangan menutup tab Atlas
   atau memuat ulang Atlas selama pairing.
5. Setelah halaman portal selesai dimuat, buka popup ekstensi dan pilih
   **Periksa laporan perangkat**. Bila belum terlihat, jangan meminta OTP.
   Capture hanya aktif pada satu tab yang dibuka penghubung. Bila portal sudah
   login atau tidak mengirim report yang cocok, hentikan dan laporkan status
   tersanitasi; jangan otomatis logout atau mengulang request.
6. Bila laporan tersedia, **Kirim laporan ke tab Atlas**. Tab Atlas kembali aktif.
   Status ini **bukan** konfirmasi bahwa Shopee menerima perangkat. Laporan
   dikonsumsi sekali dan dihapus dari ekstensi sebelum diserahkan.
7. Dalam dua menit sejak capture, isi nomor/password **sendiri di Atlas** lalu
   **Hubungkan akun**. Ini menghubungi provider dan meminta OTP; lakukan hanya
   saat siap menerima kode. Isi OTP sendiri, lalu pilih merchant/outlet eksplisit.
   Agent-assisted live test tetap membutuhkan pemilik standby dan persetujuan
   pada tahap tersebut; persetujuan implementasi bukan izin pembayaran.
8. Jika `device_context_required`, CAPTCHA, atau gangguan lain muncul, berhenti.
   Jangan meminta OTP berulang. Catat hanya failure/state/waktu dan tahap; jangan
   menyalin isi laporan atau token. Gunakan **Batalkan dan hapus** untuk membuang
   pairing, lalu nonaktifkan/hapus ekstensi setelah uji selesai.

## Batas keamanan dan operasi

- Ekstensi tanpa dependency, remote code, analytics, cookie permission,
  clipboard, debugger, blocking webRequest atau akses semua situs. `activeTab`
  memberi akses sementara ke tab Atlas yang dipilih pengguna. Izin host tetap
  diperlukan untuk origin akun resmi dan issuer report; listener body hanya
  endpoint report tepat, initiator akun resmi, frame utama, metode POST, tab
  yang dipatok. Tidak membaca endpoint password/OTP atau response body.
- Tidak mengeksekusi/inject script di portal Shopee atau mengubah requestnya.
  SDK portal berjalan biasa. Hanya report ASCII nonkosong maksimal 256 KiB
  diterima; format lain berhenti, bukan didekode dengan tebakan.
- Report hanya di `chrome.storage.session` (memori ekstensi, bukan sync/local),
  kemudian ref memori Atlas. Pairing maksimal lima menit; report maksimal dua
  menit. Alarm/cek pada setiap akses membuang material kedaluwarsa; saat browser
  tidur alarm bisa tertunda tetapi report lama tidak boleh digunakan. Penutupan
  tab terkait/cancel/error juga membuang material. Akses session tidak dibuka ke
  content script. Tidak menjanjikan penghapusan fisik byte dari RAM/DevTools.
- Handoff dipatok origin + tab + document ID + nonce, tidak memakai URL atau
  clipboard, dan memerlukan penerimaan DOM oleh modul Atlas yang sama. Web tidak
  mendapat endpoint messaging ekstensi. Nonce DOM bukan rahasia autentikasi;
  penyerang yang sudah mengeksekusi kode di origin Atlas tetap di luar jaminan.
- Tidak melakukan login, mengirim OTP, atau mengulang request otomatis dari
  ekstensi. **Hubungkan akun** tetap tindakan terpisah; backend punya Origin,
  sesi pemilik/Admin, idempotency, throttle dan TTL yang sama.
- Backend mempertahankan report body dan UA browser yang diberikan pengguna;
  header `szdet` memakai waktu capture. Ini hipotesis wire, **bukan** bukti bahwa
  timestamp/cookie/IP/TLS cocok dengan SDK. Backend melakukan permintaan report
  sendiri ke issuer untuk memperoleh risk-token; tidak mengimpor token browser.
  Guard degraded tetap aktif, report mentah tidak disimpan dalam Session.
  UA dipersistenkan bersama sesi terenkripsi untuk kelanjutan HTTP.
- Body mulai auth dibatasi 384 KiB, report 256 KiB; OTP/scope dan JSON lain tetap
  16 KiB. Metadata report caller-supplied tidak menjadi attestation server.
- Jika provider mengikat report ke browser/cookie/IP secara tak dapat dipindahkan,
  penghubung ini mungkin **tidak cukup**. Jangan menyamarkan backend sebagai
  perangkat yang diverifikasi atau menonaktifkan kontrol provider. Hentikan dan
  evaluasi integrasi yang didukung provider.
- Sebelum produksi: buktikan OTP/login/discovery/refresh/reconnect/restart pada
  akun berizin, periksa kepatuhan provider, review keamanan ekstensi, distribusi
  bertanda tangan/update dan kompatibilitas browser. Jangan menjual metode ini
  sebagai integrasi resmi atau jaminan bebas challenge/error.

## Pengujian offline

```sh
node --test browser/shopee-device-bridge/bridge.test.mjs browser/shopee-device-bridge/background.test.mjs
node web/scripts/test-shopee-device-extension.mjs
go test -race ./internal/providersession -count=1
go test -race ./tests -run '^TestShopeeOwnerDeviceContextHTTPBoundsIdempotencyAndRecovery$' -count=1 -timeout=5m
node web/scripts/test-stack.mjs --grep 'Shopee and GoPay OTP'
```

Tes ekstensi Chromium nyata menguji requestBody capture dan handoff isolated-world
pada **halaman Atlas sintetis** dengan seluruh jaringan lain diblokir; dua URL
provider diganti loopback dan permission loopback hanya ada di salinan uji
sementara. Handler capture/popup juga diuji dengan adapter API browser fixture,
bukan SDK/provider asli. Tes UI menyuntik report sintetis ke seam DOM;
tes Go menjalankan report → risk issuer fixture → OTP fixture, batas JSON,
idempotent retry dan penolakan report basi. Ini tidak membuktikan capture nyata
di portal, izin toolbar `activeTab` end-to-end, atau OTP terkirim.

Referensi platform: [webRequest](https://developer.chrome.com/docs/extensions/reference/api/webRequest),
[storage.session](https://developer.chrome.com/docs/extensions/reference/api/storage),
[activeTab](https://developer.chrome.com/docs/extensions/develop/concepts/activeTab),
[scripting](https://developer.chrome.com/docs/extensions/reference/api/scripting),
[alarm](https://developer.chrome.com/docs/extensions/reference/api/alarms).
