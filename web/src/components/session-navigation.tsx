import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from "react"
import { Link, useRouter } from "@tanstack/react-router"
import { Button, buttonVariants } from "@/components/ui/button"
import { readNavigationSession, type NavigationSession } from "@/lib/navigation-session"

const SessionContext = createContext<{ session: NavigationSession; setupAccount: boolean; refresh: () => void }>({ session: { status: "loading" }, setupAccount: false, refresh: () => {} })

export function SessionNavigation({ initial, children }: { initial: NavigationSession; children: ReactNode }) {
  const router = useRouter()
  const [snapshot, setSnapshot] = useState({ initial, current: initial })
  const generation = useRef(0)
  const session = snapshot.initial === initial ? snapshot.current : initial
  const refresh = useCallback(async () => {
    const current = ++generation.current
    setSnapshot({ initial, current: { status: "loading" } })
    const result = await readNavigationSession()
    if (generation.current !== current) return
    setSnapshot({ initial, current: result })
    if (result.status === "guest" || (result.status === "authenticated" && (initial.status !== "authenticated" || result.user.id !== initial.user.id || result.user.next_path !== initial.user.next_path))) await router.invalidate()
  }, [initial, router])
  useEffect(() => {
    const visible = () => { if (document.visibilityState === "visible") void refresh() }
    window.addEventListener("focus", visible)
    window.addEventListener("pageshow", visible)
    document.addEventListener("visibilitychange", visible)
    return () => {
      generation.current++
      window.removeEventListener("focus", visible)
      window.removeEventListener("pageshow", visible)
      document.removeEventListener("visibilitychange", visible)
    }
  }, [refresh])
  return <SessionContext.Provider value={{ session, setupAccount: initial.status === "authenticated" && !initial.user.onboarding_complete, refresh }}>{children}</SessionContext.Provider>
}

export function useNavigationSession() { return useContext(SessionContext) }

export function AccountCTA({ primary = false }: { primary?: boolean }) {
  const { session, refresh } = useNavigationSession()
  if (session.status === "loading") return <span role="status" className="text-sm text-muted-foreground">Memeriksa sesi…</span>
  if (session.status === "error") return <div className="flex flex-wrap items-center gap-2 text-sm"><span role="status">Sesi belum dapat diperiksa.</span><Button variant="outline" onClick={refresh}>Coba periksa sesi</Button></div>
  if (session.status === "authenticated") {
    const label = session.user.next_path === "/dashboard" ? "Dashboard" : session.user.next_path === "/verifikasi-email" ? "Lanjutkan verifikasi" : "Lanjutkan penyiapan"
    return <Link to={session.user.next_path} className={buttonVariants({ size: primary ? "lg" : "default" })}>{label}</Link>
  }
  return <>
    {!primary && <Link to="/masuk" className={buttonVariants({ variant: "ghost" })}>Masuk</Link>}
    <Link to="/mulai" className={buttonVariants({ size: primary ? "lg" : "default" })}>Daftar</Link>
  </>
}
