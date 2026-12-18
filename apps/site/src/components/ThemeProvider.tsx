import React, { createContext, useCallback, useContext, useEffect, useState } from "react"

export type Theme = "light" | "dark"

interface ThemeContextValue {
  theme: Theme
  toggleTheme: () => void
}

const ThemeContext = createContext<ThemeContextValue>({
  theme: "dark",
  toggleTheme: () => {},
})

function applyThemeClass(theme: Theme) {
  if (typeof document === "undefined") return
  const root = document.documentElement
  root.classList.remove("light", "dark")
  root.classList.add(theme)
}

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [theme, setTheme] = useState<Theme>("dark")
  const [hydrated, setHydrated] = useState(false)

  useEffect(() => {
    try {
      const saved =
        localStorage.getItem("reed-theme") || localStorage.getItem("reed-site-theme")
      const resolved: Theme = saved === "light" || saved === "dark" ? saved : "dark"
      setTheme(resolved)
      applyThemeClass(resolved)
    } catch {
      applyThemeClass("dark")
    } finally {
      setHydrated(true)
    }
  }, [])

  useEffect(() => {
    if (!hydrated) return
    applyThemeClass(theme)
    try {
      localStorage.setItem("reed-theme", theme)
      localStorage.setItem("reed-site-theme", theme)
    } catch {
      // ignore storage errors
    }
  }, [theme, hydrated])

  const toggleTheme = useCallback(() => {
    setTheme((prev) => {
      const next: Theme = prev === "dark" ? "light" : "dark"
      if (typeof document !== "undefined") {
        const root = document.documentElement
        root.classList.add("disable-theme-transitions")
        applyThemeClass(next)
        void window.getComputedStyle(root).opacity
        requestAnimationFrame(() => {
          requestAnimationFrame(() => {
            root.classList.remove("disable-theme-transitions")
          })
        })
      }
      return next
    })
  }, [])

  return (
    <ThemeContext.Provider
      value={{
        theme,
        toggleTheme,
      }}
    >
      {children}
    </ThemeContext.Provider>
  )
}

export function useTheme() {
  return useContext(ThemeContext)
}
