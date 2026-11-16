import { createRootRoute, HeadContent, Link, Outlet, Scripts, useLocation } from "@tanstack/react-router"
import type { ReactNode } from "react"
import { themeScript } from "@/components/theme-picker"
import { readPublicSettings } from "@/lib/public-settings"
import stylesheet from "@/styles.css?url"
import { isPaymentPath, PaymentShell, PublicCheckoutFailure } from "@/components/payment-shell"
import { SessionNavigation } from "@/components/session-navigation"
import { readNavigationSession } from "@/lib/navigation-session"
import { ApplicationShell } from "@/components/application-shell"
import { isAdminPath } from "@/lib/navigation"

export const Route = createRootRoute({
  beforeLoad: async ({ location }) => ({ navigationSession: isPaymentPath(location.pathname) || isAdminPath(location.pathname) ? null : await readNavigationSession() }),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  loader: async ({ location }) => ({ settings: ["/", "/mulai"].includes(location.pathname) ? await readPublicSettings().catch(() => null) : null }),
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
  const { navigationSession } = Route.useRouteContext()
  if (isPaymentPath(pathname)) return <PaymentShell><Outlet /></PaymentShell>
  if (isAdminPath(pathname)) return <ApplicationShell><Outlet /></ApplicationShell>
  return <SessionNavigation initial={navigationSession ?? { status: "loading" }}><ApplicationShell><Outlet /></ApplicationShell></SessionNavigation>
}

function Document({ children }: { children: ReactNode }) {
  return <html lang="id" suppressHydrationWarning>
    <head><script dangerouslySetInnerHTML={{ __html: themeScript }} /><HeadContent /></head>
    <body>{children}<Scripts /></body>
  </html>
}
