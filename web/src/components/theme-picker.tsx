import { useEffect, useState } from "react"
import { Monitor, Moon, Sun } from "lucide-react"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"

type Theme = "light" | "dark" | "system"

export const themeScript = `(() => { try { const t = localStorage.getItem('atlas-theme'); const p = t === 'light' || t === 'dark' ? t : 'system'; document.documentElement.classList.add(p === 'system' ? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : p); } catch {} })()`

export function ThemePicker() {
  const [theme, setTheme] = useState<Theme>("system")
  useEffect(() => {
    try {
      const saved = localStorage.getItem("atlas-theme")
      if (saved === "dark" || saved === "light" || saved === "system") setTheme(saved)
    } catch { /* Theme remains usable when browser storage is blocked. */ }
  }, [])

  useEffect(() => {
    const media = window.matchMedia("(prefers-color-scheme: dark)")
    const apply = () => {
      const dark = theme === "dark" || (theme === "system" && media.matches)
      document.documentElement.classList.toggle("dark", dark)
      document.documentElement.classList.toggle("light", !dark)
    }
    apply()
    media.addEventListener("change", apply)
    return () => media.removeEventListener("change", apply)
  }, [theme])

  return (
    <ToggleGroup aria-label="Tema tampilan" value={[theme]} variant="outline" onValueChange={(values) => {
      const value = values[0]
      if (value !== "light" && value !== "dark" && value !== "system") return
      setTheme(value)
      try { localStorage.setItem("atlas-theme", value) } catch { /* Session-only selection. */ }
    }}>
      <ToggleGroupItem value="light" aria-label="Tema terang"><Sun aria-hidden="true" /></ToggleGroupItem>
      <ToggleGroupItem value="dark" aria-label="Tema gelap"><Moon aria-hidden="true" /></ToggleGroupItem>
      <ToggleGroupItem value="system" aria-label="Tema sistem"><Monitor aria-hidden="true" /></ToggleGroupItem>
    </ToggleGroup>
  )
}
