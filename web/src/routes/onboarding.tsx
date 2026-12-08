import { createFileRoute } from "@tanstack/react-router"
import { useEffect, useState, type FormEvent } from "react"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldSet, FieldLegend } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { QRISInput } from "@/components/qris-input"
import { AuthError, requireAccount } from "@/lib/session"
import { saveFirstMerchant, type ProviderConnection } from "@/lib/merchant"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { ProviderTokenHelp } from "@/components/provider-token-help"
import { ProviderAuth, type Provider } from "@/components/provider-auth"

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
  const [connected, setConnected] = useState<{id: string; provider: Provider} | null>(null)
  const [connections, setConnections] = useState<Pick<ProviderConnection, "id" | "provider">[]>([])
  useEffect(() => {
    let ignore = false
    async function load() {
      try {
        const response = await fetch("/api/v1/provider-connections", { credentials: "same-origin", cache: "no-store", signal: AbortSignal.timeout(5000) })
        if (!response.ok) return
        const result = await response.json()
        if (!ignore) setConnections(result.data)
      } catch { /* Connecting a new account remains available; no secret is recovered from browser storage. */ }
    }
    void load()
    return () => { ignore = true }
  }, [])
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending || qrisBlocked) return
    const values = new FormData(event.currentTarget)
    if (connected) { values.set("connection_id", connected.id); values.set("provider", connected.provider) }
    setPending(true)
    setError(null)
    try {
      await saveFirstMerchant(values)
      try { sessionStorage.setItem("atlas-merchant-saved", user.id) } catch { /* Saved configuration remains visible on Merchant. */ }
      window.location.assign("/dashboard")
    } catch (error) {
      if (error instanceof AuthError && error.code === "onboarding_complete") {
        window.location.assign("/dashboard")
        return
      }
      const failure = error instanceof AuthError ? error : new AuthError("unexpected_error", "Penyimpanan belum berhasil. Muat ulang untuk memeriksa status akun, lalu coba lagi.")
      setError(failure)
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
    { name: "webhook_url", label: "URL webhook (opsional)", help: "Alamat HTTP/HTTPS penerima pembaruan pembayaran. Dapat diatur nanti.", type: "url", max: 2048 },
  ]
  function renderFields(names: string[]) {
    return fields.filter(field => names.includes(field.name)).map(field => {
      if (field.name === "qris_payload") return <QRISInput key={field.name} disabled={pending} fieldError={error?.fields.qris_payload} onBlockedChange={setQRISBlocked} />
      const invalid = !!error?.fields[field.name]
      return <Field key={field.name} data-invalid={invalid} data-disabled={pending}>
        <FieldLabel htmlFor={field.name}>{field.label}</FieldLabel>
        <Input id={field.name} name={field.name} required={!!field.required} maxLength={field.max} defaultValue={field.value} disabled={pending} aria-invalid={invalid} aria-describedby={`${field.name}-help${invalid ? ` ${field.name}-error` : ""}`} type={field.type ?? "text"} inputMode={field.numeric ? "numeric" : undefined} autoComplete={field.type === "password" ? "new-password" : "off"} />
        <FieldDescription id={`${field.name}-help`}>{field.help}</FieldDescription>
        {invalid && <FieldError id={`${field.name}-error`}>{error!.fields[field.name]}</FieldError>}
      </Field>
    })
  }
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6">
    <div className="flex flex-col gap-3">
      <p className="eyebrow">PENYIAPAN AKUN</p><h1 className="section-heading">Siapkan Merchant pertama</h1>
      <p className="break-all">{user.email}</p>
      <p>Saldo layanan Anda: <strong data-testid="credit-balance">{user.credit_balance.toLocaleString("id-ID")} Kredit</strong>.</p>
    </div>
    <Alert><AlertTitle>Gunakan QRIS khusus Atlas</AlertTitle><AlertDescription>Simpan konfigurasi terlebih dahulu, lalu uji pembayaran secara terkontrol. Penyimpanan belum menguji Koneksi provider atau kepemilikan QRIS.</AlertDescription></Alert>
    <Card>
      <CardHeader><CardTitle>Konfigurasi penerimaan</CardTitle><CardDescription>Hubungkan ShopeePay atau GoPay. Kolom opsional ditandai; kolom lain wajib diisi.</CardDescription></CardHeader>
      <CardContent>
        <form onSubmit={submit} noValidate autoComplete="off">
          <FieldGroup>
            {error && <Alert variant="destructive"><AlertTitle>Merchant belum tersimpan</AlertTitle><AlertDescription>{error.message}{error.code === "network_error" && <a href="/onboarding" className="underline">Periksa status dengan memuat ulang</a>}</AlertDescription></Alert>}
            <FieldSet><FieldLegend>Identitas dan kontak</FieldLegend>{renderFields(["name", "code", "whatsapp"])}</FieldSet>
            <FieldSet><FieldLegend>QRIS dan Koneksi provider</FieldLegend>{renderFields(["qris_payload"])}
              {connections.length > 0 && <Field><FieldLabel htmlFor="onboarding-existing-connection">Koneksi akun yang sudah terhubung</FieldLabel><NativeSelect id="onboarding-existing-connection" value={connected?.id ?? ""} disabled={pending} onChange={event => { const item = connections.find(item => item.id === event.target.value); setConnected(item ? { id: item.id, provider: item.provider } : null) }}><NativeSelectOption value="">Hubungkan akun baru</NativeSelectOption>{connections.map(item => <NativeSelectOption key={item.id} value={item.id}>{item.provider === "gopay" ? "GoPay" : "ShopeePay"} · {item.id}</NativeSelectOption>)}</NativeSelect><FieldDescription>Pulihkan koneksi yang tersimpan sebelum reload; jangan membuat koneksi ganda untuk akun provider yang sama.</FieldDescription></Field>}
              <ProviderAuth prefix="onboarding-provider" disabled={pending} onConnected={(id, provider) => { setConnected({id, provider}); setConnections(items => items.some(item => item.id === id) ? items : [...items, { id, provider }]) }} />{connected && <p className="break-all">Koneksi {connected.provider} siap dipilih: {connected.id}</p>}<details><summary>Token ShopeePay lama (opsi transisi)</summary>{renderFields(["provider_token"])}<ProviderTokenHelp /></details></FieldSet>
            <FieldSet><FieldLegend>Pengaturan pembayaran</FieldLegend><FieldGroup>{renderFields(["outlet_filter", "unique_code_min", "unique_code_max"])}</FieldGroup></FieldSet>
            <FieldSet><FieldLegend>Webhook</FieldLegend>{renderFields(["webhook_url"])}</FieldSet>
            <Button type="submit" disabled={pending || qrisBlocked}>{pending ? "Menyimpan…" : "Simpan Merchant & buka dashboard"}</Button>
          </FieldGroup>
        </form>
      </CardContent>
    </Card>
    <p className="text-sm text-muted-foreground">Kredit membayar biaya layanan, bukan saldo dana pembayaran. Kredit tidak dapat ditransfer, dicairkan, atau direfund.</p>
    <LogoutButton />
  </main>
}
