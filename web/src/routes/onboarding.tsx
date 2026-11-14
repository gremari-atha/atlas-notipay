import { createFileRoute } from "@tanstack/react-router"
import { useState, type FormEvent } from "react"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { QRISInput } from "@/components/qris-input"
import { AuthError, requireAccount } from "@/lib/session"
import { saveFirstMerchant } from "@/lib/merchant"

export const Route = createFileRoute("/onboarding")({
  beforeLoad: () => requireAccount("/onboarding"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Merchant pertama — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Onboarding,
})

function Onboarding() {
  const { user } = Route.useRouteContext()
  const [error, setError] = useState<AuthError | null>(null)
  const [pending, setPending] = useState(false)
  const [qrisBlocked, setQRISBlocked] = useState(false)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || qrisBlocked) return
    const values = new FormData(event.currentTarget)
    setPending(true)
    setError(null)
    try {
      await saveFirstMerchant(values)
      window.location.assign("/dashboard")
    } catch (error) {
      if (error instanceof AuthError && error.code === "onboarding_complete") {
        window.location.assign("/dashboard")
        return
      }
      setError(error instanceof AuthError ? error : new AuthError("unexpected_error", "Penyimpanan belum berhasil. Muat ulang untuk memeriksa status akun, lalu coba lagi."))
      setPending(false)
    }
  }
  const fields = [
    { name: "name", label: "Nama Merchant", help: "Nama usaha yang ditampilkan kepada Pembayar.", max: 100, required: true },
    { name: "code", label: "Kode Merchant", help: "Identitas tetap: 1–64 huruf/angka, minus, atau underscore. Unik dalam akun dan tidak dapat diubah.", max: 64, required: true },
    { name: "qris_payload" },
    { name: "provider_token", label: "Token ShopeePay", help: "Token disimpan terenkripsi. Penyimpanan tidak menguji akses atau membuktikan kepemilikan QRIS.", type: "password", max: 8192, required: true },
    { name: "outlet_filter", label: "Filter outlet (opsional)", help: "Kosong berarti semua outlet. Jika diisi, nama/identitas outlet harus cocok persis, bukan sebagian.", max: 255 },
    { name: "unique_code_min", label: "Minimum Kode unik", help: "Batas inklusif, bilangan bulat paling kecil 0.", value: "0", numeric: true, required: true },
    { name: "unique_code_max", label: "Maksimum Kode unik", help: "Batas inklusif, setidaknya sebesar minimum; boleh sama.", value: "999", numeric: true, required: true },
    { name: "whatsapp", label: "WhatsApp", help: "Kontak usaha untuk Pembayar. Gunakan +628… atau nomor lokal 08….", type: "tel", required: true },
    { name: "webhook_url", label: "URL webhook (opsional)", help: "URL HTTP/HTTPS tanpa kredensial atau fragmen. Boleh kosong; pengiriman webhook belum tersedia.", type: "url", max: 2048 },
  ]
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <div className="flex flex-col gap-3">
      <p className="eyebrow">EMAIL TERVERIFIKASI · MERCHANT PERTAMA</p><h1 className="section-heading">Siapkan Merchant pertama</h1>
      <p className="break-all">{user.email}</p>
      <p>Saldo layanan Anda: <strong data-testid="credit-balance">{user.credit_balance.toLocaleString("id-ID")} Kredit</strong>.</p>
    </div>
    <Alert><AlertTitle>Cukup simpan konfigurasi yang valid</AlertTitle><AlertDescription>Tidak ada panggilan Shopee atau pembayaran percobaan. Gunakan QRIS khusus Atlas: integrasi provider tidak resmi dan pencocokan bukan bukti resmi keterkaitan invoice. Draf hanya ada di halaman ini, tidak disinkronkan ke browser lain.</AlertDescription></Alert>
    <Card>
      <CardHeader><CardTitle>Konfigurasi penerimaan</CardTitle><CardDescription>Provider awal: ShopeePay. Kolom opsional ditandai; kolom lain wajib diisi.</CardDescription></CardHeader>
      <CardContent>
        <form onSubmit={submit} noValidate autoComplete="off">
          <FieldGroup>
            {error && <Alert variant="destructive"><AlertTitle>Merchant belum tersimpan</AlertTitle><AlertDescription>{error.message}{error.code === "network_error" && <a href="/onboarding" className="underline">Periksa status dengan memuat ulang</a>}</AlertDescription></Alert>}
            {fields.map(field => {
              if (field.name === "qris_payload") return <QRISInput key={field.name} disabled={pending} fieldError={error?.fields.qris_payload} onBlockedChange={setQRISBlocked} />
              const invalid = !!error?.fields[field.name]
              const props = { id: field.name, name: field.name, required: !!field.required, maxLength: field.max, defaultValue: field.value, "aria-invalid": invalid, "aria-describedby": `${field.name}-help${invalid ? ` ${field.name}-error` : ""}` }
              return <Field key={field.name} data-invalid={invalid}>
                <FieldLabel htmlFor={field.name}>{field.label}</FieldLabel>
                <Input {...props} type={field.type ?? "text"} inputMode={field.numeric ? "numeric" : undefined} autoComplete={field.type === "password" ? "new-password" : "off"} />
                <FieldDescription id={`${field.name}-help`}>{field.help}</FieldDescription>
                {invalid && <FieldError id={`${field.name}-error`}>{error!.fields[field.name]}</FieldError>}
              </Field>
            })}
            <Button type="submit" disabled={pending || qrisBlocked}>{pending ? "Menyimpan…" : "Simpan Merchant & buka dashboard"}</Button>
          </FieldGroup>
        </form>
      </CardContent>
    </Card>
    <p className="text-sm text-muted-foreground">Kredit membayar biaya layanan, bukan saldo dana pembayaran. Kredit tidak dapat ditransfer, dicairkan, atau direfund.</p>
    <LogoutButton />
  </main>
}
