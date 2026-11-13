import { useEffect, useState } from "react"
import { Monitor, Moon, Sun } from "lucide-react"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"

type Theme = "light" | "dark" | "system"

// Keep these functions closure-free: the document bootstrap uses the same
// implementation before React hydrates, without a second theme resolver.
function savedTheme(): Theme {
  try {
    const value = localStorage.getItem("atlas-theme")
    if (value === "light" || value === "dark") return value
  } catch { /* The system preference is also usable without browser storage. */ }
  return "system"
}

function applyTheme(theme: Theme) {
  const dark = theme === "dark" || (theme === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches)
  document.documentElement.classList.toggle("dark", dark)
  document.documentElement.classList.toggle("light", !dark)
}

export const themeScript = `(${applyTheme.toString()})((${savedTheme.toString()})());`

export function ThemePicker() {
  const [theme, setTheme] = useState<Theme | null>(null)
  useEffect(() => { setTheme(savedTheme()) }, [])

  useEffect(() => {
    // Preserve the bootstrap selection until storage initialization completes.
    if (theme === null) return
    const media = window.matchMedia("(prefers-color-scheme: dark)")
    const apply = () => applyTheme(theme)
    apply()
    media.addEventListener("change", apply)
    return () => media.removeEventListener("change", apply)
  }, [theme])

  return (
    <ToggleGroup aria-label="Tema tampilan" value={[theme ?? "system"]} variant="outline" onValueChange={(values) => {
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
