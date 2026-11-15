import type { ReactNode } from "react"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { buttonVariants } from "@/components/ui/button"

export function isPaymentPath(pathname: string) {
  return /^\/pay(?:\/|$)/.test(pathname)
}

export function PaymentShell({ children }: { children: ReactNode }) {
  return <div className="min-h-svh bg-muted/30">
    <a href="#main" className="skip-link">Lewati ke pembayaran</a>
    <header className="mx-auto flex max-w-lg items-center justify-center gap-2 px-5 pt-6 text-xs font-medium text-muted-foreground">
      <img src="/logo.svg" alt="" className="size-5" width="20" height="20" />Atlas Notipay
    </header>
    {children}
  </div>
}

export function PublicCheckoutLoading() {
  return <main id="main" className="mx-auto max-w-lg px-4 pt-6 pb-10 sm:px-6">
    <Card><CardHeader><CardTitle><h1>Memuat pembayaran</h1></CardTitle></CardHeader><CardContent><p role="status">Mohon tunggu…</p></CardContent></Card>
  </main>
}

export function PublicCheckoutFailure({ missing = false }: { missing?: boolean }) {
  return <main id="main" className="mx-auto max-w-lg px-4 pt-6 pb-10 sm:px-6">
    <Card>
      <CardHeader><CardTitle><h1>{missing ? "Link pembayaran tidak ditemukan" : "Pembayaran belum dapat dimuat"}</h1></CardTitle><CardDescription>{missing ? "Periksa kembali link yang Anda terima." : "Koneksi atau layanan sedang bermasalah."}</CardDescription></CardHeader>
      <CardContent className="flex flex-col items-start gap-4">
        <p>{missing ? "Minta link pembayaran yang benar kepada pengirim." : "Coba lagi untuk melihat status terbaru. Kendala ini tidak menentukan hasil pembayaran Anda."}</p>
        {!missing && <a href="" className={buttonVariants({ variant: "outline" })}>Coba lagi</a>}
      </CardContent>
    </Card>
  </main>
}
