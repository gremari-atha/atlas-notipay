import { Link, useLocation, useRouter } from "@tanstack/react-router"
import { useEffect, useRef, useState, type ReactNode } from "react"
import { Menu } from "lucide-react"
import { AccountUnavailable, LogoutButton } from "@/components/account"
import { AdminLogout } from "@/components/admin"
import { NotificationBell, NotificationProvider } from "@/components/notification"
import { AccountCTA, useNavigationSession } from "@/components/session-navigation"
import { ThemePicker } from "@/components/theme-picker"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet"
import { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupContent, SidebarGroupLabel, SidebarHeader, SidebarMenu, SidebarMenuButton, SidebarMenuItem } from "@/components/ui/sidebar"
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from "@/components/ui/breadcrumb"
import { adminNavigation, userNavigation, isAdminPath, isUserPath, isMarketingPath } from "@/lib/navigation"
import { paymentReturnTo } from "@/lib/payment-search"
import { adminReturnTo } from "@/lib/admin-operations"

export function Brand() {
  return <Link to="/" aria-label="Atlas Notipay — beranda" className="flex items-center gap-3 font-heading font-semibold"><img src="/logo.svg" alt="" className="size-9" width="36" height="36" />Atlas Notipay</Link>
}

function WorkspaceNavigation({ admin = false }: { admin?: boolean }) {
  const pathname = useLocation({ select: location => location.pathname })
  const active = (href: string) => pathname === href || (href !== "/admin" && pathname.startsWith(`${href}/`))
  return <nav aria-label={admin ? "Navigasi Admin" : "Navigasi Pengguna"} className="flex flex-col gap-6">{(admin ? adminNavigation : userNavigation).map(group => <SidebarGroup key={group.label}>
    <SidebarGroupLabel>{group.label}</SidebarGroupLabel>
    <SidebarGroupContent><SidebarMenu>{group.items.map(([href, label]) => <SidebarMenuItem key={href}><SidebarMenuButton isActive={active(href)} render={<Link to={href} activeOptions={{ exact: href === "/admin" || href === "/dashboard", includeSearch: false }} aria-current={active(href) ? "page" : undefined} />}>{label}</SidebarMenuButton></SidebarMenuItem>)}</SidebarMenu></SidebarGroupContent>
  </SidebarGroup>)}</nav>
}

function focusPageHeading() {
  const heading = document.querySelector("h1")
  heading?.setAttribute("tabindex", "-1")
  heading?.focus({ preventScroll: true })
}

function MobileMenu({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false)
  const trigger = useRef<HTMLButtonElement>(null)
  const navigating = useRef(false)
  const returnToPage = useRef(false)
  const router = useRouter()
  useEffect(() => router.subscribe("onResolved", () => {
    if (!navigating.current) return
    navigating.current = false
    requestAnimationFrame(focusPageHeading)
  }), [router])
  useEffect(() => {
    const desktop = window.matchMedia("(min-width: 1024px)")
    const close = () => { if (desktop.matches) setOpen(false) }
    desktop.addEventListener("change", close)
    return () => desktop.removeEventListener("change", close)
  }, [])
  return <Sheet open={open} onOpenChange={value => {
    if (value) { navigating.current = false; returnToPage.current = false }
    setOpen(value)
  }}>
    <SheetTrigger ref={trigger} render={<Button variant="outline" size="lg" className="lg:hidden" />} aria-label="Buka menu"><Menu data-icon="inline-start" aria-hidden="true" />Menu</SheetTrigger>
    <SheetContent side="left" className="overflow-y-auto" finalFocus={() => {
      if (returnToPage.current) { returnToPage.current = false; focusPageHeading(); return document.querySelector("h1") }
      return trigger.current
    }}>
      <SheetHeader><SheetTitle>Menu navigasi</SheetTitle></SheetHeader>
      <div className="flex flex-col gap-6 px-4 pb-6" onClickCapture={event => {
        const link = (event.target as Element).closest("a")
        if (!link || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
        navigating.current = !link.hash
        returnToPage.current = navigating.current
        setOpen(false)
      }}>{children}</div>
    </SheetContent>
  </Sheet>
}

function WorkspaceAccount({ admin }: { admin: boolean }) {
  const { session } = useNavigationSession()
  return <SidebarFooter className="mt-auto items-start border-t pt-5">
    {!admin && session.status === "authenticated" && <><p className="max-w-full break-all text-sm text-muted-foreground">{session.user.email}</p><p className="text-sm">{session.user.login_method === "google" ? "Google" : "Email dan password"}</p></>}
    {!admin && session.status === "loading" && <p role="status" className="text-sm text-muted-foreground">Memeriksa sesi…</p>}
    {admin ? <AdminLogout /> : <LogoutButton />}
  </SidebarFooter>
}

function WorkspaceShell({ children, admin = false }: { children: ReactNode; admin?: boolean }) {
  const router = useRouter()
  useEffect(() => {
    if (!admin) return
    const refresh = () => { if (document.visibilityState === "visible") void router.invalidate() }
    window.addEventListener("focus", refresh)
    document.addEventListener("visibilitychange", refresh)
    return () => { window.removeEventListener("focus", refresh); document.removeEventListener("visibilitychange", refresh) }
  }, [admin, router])
  const navigation = <><SidebarHeader><p className="eyebrow">{admin ? "RUANG ADMIN" : "RUANG PENGGUNA"}</p></SidebarHeader><SidebarContent><WorkspaceNavigation admin={admin} /></SidebarContent><WorkspaceAccount admin={admin} /></>
  return <>
    <header className="app-header"><div className="flex flex-wrap items-center gap-3"><MobileMenu>{navigation}</MobileMenu><Brand /></div><div className="flex flex-wrap items-center gap-3">{!admin && <NotificationBell />}<ThemePicker /></div></header>
    <div className="app-workspace">
      <Sidebar className="app-sidebar hidden lg:flex">{navigation}</Sidebar>
      <div className="app-content"><WorkspaceBreadcrumb admin={admin} />{children}</div>
    </div>
  </>
}

function WorkspaceBreadcrumb({ admin }: { admin: boolean }) {
  const pathname = useLocation({ select: location => location.pathname })
  const returnTo = useLocation({ select: location => admin ? adminReturnTo(location.search.returnTo) : paymentReturnTo(location.search.returnTo) })
  const home = admin ? "/admin" : "/dashboard"
  if (pathname === home) return null
  const label = (admin ? adminNavigation : userNavigation).flatMap(group => group.items).find(([href]) => href === pathname)?.[1]
  const transactionDetail = pathname.startsWith(admin ? "/admin/transaksi/" : "/transaksi/")
  const merchantEditor = !admin && pathname.startsWith("/merchant/")
  if (merchantEditor) return <Breadcrumb aria-label="Jalur halaman" className="px-5 pt-6 sm:px-8"><BreadcrumbList><BreadcrumbItem><BreadcrumbLink render={<Link to="/dashboard" />}>Dashboard</BreadcrumbLink></BreadcrumbItem><BreadcrumbSeparator /><BreadcrumbItem><BreadcrumbLink render={<Link to="/merchant" />}>Merchant</BreadcrumbLink></BreadcrumbItem><BreadcrumbSeparator /><BreadcrumbItem><BreadcrumbPage>{pathname === "/merchant/baru" ? "Tambah Merchant" : "Edit Merchant"}</BreadcrumbPage></BreadcrumbItem></BreadcrumbList></Breadcrumb>
  return <Breadcrumb aria-label="Jalur halaman" className="px-5 pt-6 sm:px-8"><BreadcrumbList><BreadcrumbItem><BreadcrumbLink render={<Link to={home} />}>{admin ? "Dashboard Admin" : "Dashboard"}</BreadcrumbLink></BreadcrumbItem><BreadcrumbSeparator />{transactionDetail && (admin || returnTo !== "/dashboard") && <><BreadcrumbItem><BreadcrumbLink render={<a href={returnTo} />}>{!admin && returnTo.startsWith("/kredit") ? "Kredit" : "Transaksi"}</BreadcrumbLink></BreadcrumbItem><BreadcrumbSeparator /></>}<BreadcrumbItem><BreadcrumbPage>{transactionDetail ? pathname === "/transaksi/baru" ? "Buat pembayaran" : "Detail pembayaran" : label ?? "Halaman"}</BreadcrumbPage></BreadcrumbItem></BreadcrumbList></Breadcrumb>
}

function MarketingNavigation() { return <nav aria-label="Navigasi utama" className="flex flex-col gap-3 text-sm lg:flex-row lg:items-center"><a href="/#cara-kerja" className="app-nav-link">Cara kerja</a><a href="/#kredit" className="app-nav-link">Tarif & Kredit</a><AccountCTA /></nav> }

function MarketingShell({ children }: { children: ReactNode }) {
  return <>
    <header className="border-b bg-background"><div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-5 sm:px-8"><Brand /><div className="hidden lg:block"><MarketingNavigation /></div><div className="flex items-center gap-3"><ThemePicker /><MobileMenu><MarketingNavigation /></MobileMenu></div></div></header>
    {children}
    <footer className="border-t bg-muted/40"><div className="mx-auto flex max-w-6xl flex-col gap-5 px-5 py-8 text-sm sm:px-8 md:flex-row md:justify-between"><p className="text-muted-foreground">Atlas Notipay · Dana langsung menuju QRIS Anda.</p><nav aria-label="Informasi layanan" className="flex flex-wrap gap-5"><Link to="/syarat">Syarat & ketentuan</Link><Link to="/privasi">Privasi</Link></nav></div></footer>
  </>
}

export function AuthShell({ children }: { children: ReactNode }) {
  const { session } = useNavigationSession()
  const pathname = useLocation({ select: location => location.pathname })
  const protectedStep = ["/akun", "/onboarding", "/verifikasi-email"].includes(pathname)
  return <div className={cn("auth-shell", pathname === "/onboarding" && "auth-setup")}><header className="mx-auto flex w-full max-w-3xl flex-wrap items-center justify-between gap-4 px-5 py-6"><Brand /><ThemePicker />{session.status === "authenticated" && <Link to="/akun" className="text-sm underline">Akun</Link>}</header>{protectedStep && session.status === "error" ? <AccountUnavailable /> : protectedStep && session.status === "guest" ? <main id="main" className="page-section"><p role="status">Memeriksa sesi…</p></main> : children}</div>
}

export function ApplicationShell({ children }: { children: ReactNode }) {
  const pathname = useLocation({ select: location => location.pathname })
  const { session, setupAccount } = useNavigationSession()
  const admin = isAdminPath(pathname) && pathname !== "/admin/masuk"
  const workspace = isUserPath(pathname) && !(pathname === "/akun" && setupAccount)
  return <><a href="#main" className="skip-link">Lewati ke konten</a>{isMarketingPath(pathname) ? <MarketingShell>{children}</MarketingShell> : admin ? <WorkspaceShell admin>{children}</WorkspaceShell> : workspace ? <NotificationProvider enabled={session.status === "authenticated"}><WorkspaceShell>{session.status === "error" ? <AccountUnavailable showLogout={false} /> : session.status === "guest" ? <main id="main" className="page-section"><p role="status">Memeriksa sesi…</p></main> : children}</WorkspaceShell></NotificationProvider> : <AuthShell>{children}</AuthShell>}</>
}
