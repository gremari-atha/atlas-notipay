import { createRootRoute, HeadContent, Link, Outlet, Scripts, useLocation } from "@tanstack/react-router"
import type { ReactNode } from "react"
import { ThemePicker, themeScript } from "@/components/theme-picker"
import { readPublicSettings } from "@/lib/public-settings"
import stylesheet from "@/styles.css?url"
import { NotificationBell, NotificationProvider } from "@/components/notification"
import { isPaymentPath, PaymentShell, PublicCheckoutFailure } from "@/components/payment-shell"

export const Route = createRootRoute({
  loader: async ({ location }) => ({ settings: isPaymentPath(location.pathname) ? null : await readPublicSettings().catch(() => null) }),
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { title: "Atlas Notipay — QRIS Anda, alur lebih tertata" },
      { name: "description", content: "Kenali pembayaran melalui QRIS milik Anda. Pahami cara kerja, Kredit, serta batas pencocokan Atlas Notipay." },
    ],
    links: [{ rel: "stylesheet", href: stylesheet }, { rel: "icon", href: "/logo.svg", type: "image/svg+xml" }],
  }),
  component: Layout,
  shellComponent: Document,
  notFoundComponent: RootNotFound,
  errorComponent: RootError,
})

function RootNotFound() {
  const pathname = useLocation({ select: location => location.pathname })
  if (isPaymentPath(pathname)) return <PublicCheckoutFailure missing />
  return <main id="main" className="page-section"><h1>Halaman tidak ditemukan</h1><Link to="/">Kembali ke beranda</Link></main>
}

function RootError() {
  const pathname = useLocation({ select: location => location.pathname })
  if (isPaymentPath(pathname)) return <PaymentShell><PublicCheckoutFailure /></PaymentShell>
  return <main id="main" className="page-section"><h1>Halaman belum dapat dimuat</h1><a href="/">Coba lagi</a></main>
}

function Layout() {
  const pathname = useLocation({ select: location => location.pathname })
  if (isPaymentPath(pathname)) return <PaymentShell><Outlet /></PaymentShell>
  return <NotificationProvider>
    <a href="#main" className="skip-link">Lewati ke konten</a>
    <header className="border-b bg-background">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-5 sm:px-8">
        <Link to="/" aria-label="Atlas Notipay — beranda" className="flex items-center gap-3 font-heading font-semibold">
          <img src="/logo.svg" alt="" className="size-9" width="36" height="36" />Atlas Notipay
        </Link>
        <ThemePicker />
        <NotificationBell />
        <nav aria-label="Navigasi utama" className="flex w-full flex-wrap gap-5 text-sm sm:w-auto">
          <a href="/#cara-kerja">Cara kerja</a><a href="/#kredit">Tarif & Kredit</a><a href="/#batasan">Batasan</a><Link to="/akun">Akun</Link><Link to="/masuk">Masuk</Link><Link to="/mulai">Mulai</Link>
        </nav>
      </div>
    </header>
    <Outlet />
    <footer className="border-t bg-muted/40">
      <div className="mx-auto flex max-w-6xl flex-col gap-5 px-5 py-8 text-sm sm:px-8 md:flex-row md:justify-between">
        <p className="text-muted-foreground">Atlas Notipay · QRIS milik Anda, bukan penampungan dana.</p>
        <nav aria-label="Informasi layanan" className="flex flex-wrap gap-5"><Link to="/syarat">Syarat & ketentuan</Link><Link to="/privasi">Privasi</Link><Link to="/mulai">Kontak & mulai</Link></nav>
      </div>
    </footer>
  </NotificationProvider>
}

function Document({ children }: { children: ReactNode }) {
  return <html lang="id" suppressHydrationWarning>
    <head><script dangerouslySetInnerHTML={{ __html: themeScript }} /><HeadContent /></head>
    <body>{children}<Scripts /></body>
  </html>
}
