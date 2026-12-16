import { useCallback, useEffect, useState } from "react"
import { Navbar } from "@/components/Navbar"
import { HeroSection } from "@/components/HeroSection"
import { SecurityLayersSection } from "@/components/SecurityLayersSection"
import { FeaturesSection } from "@/components/FeaturesSection"
import { IntegrationSection } from "@/components/IntegrationSection"
import { OpenSourceCta } from "@/components/OpenSourceCta"
import { Footer } from "@/components/Footer"

export function App() {
  const [theme, setTheme] = useState<"dark" | "light">(() => {
    try {
      const saved = localStorage.getItem("reed-site-theme")
      return saved === "light" ? "light" : "dark"
    } catch {
      return "dark"
    }
  })

  useEffect(() => {
    const root = document.documentElement
    root.classList.remove("light", "dark")
    root.classList.add(theme)
    try {
      localStorage.setItem("reed-site-theme", theme)
    } catch {
      // ignore storage errors
    }
  }, [theme])

  const handleToggleTheme = useCallback(() => {
    const next = theme === "dark" ? "light" : "dark"
    const root = document.documentElement
    root.classList.add("disable-theme-transitions")
    root.classList.remove("light", "dark")
    root.classList.add(next)
    void window.getComputedStyle(root).opacity
    setTheme(next)
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        root.classList.remove("disable-theme-transitions")
      })
    })
  }, [theme])

  return (
    <div className="min-h-screen bg-background text-foreground">
      <Navbar theme={theme} onToggleTheme={handleToggleTheme} />
      <main>
        <HeroSection />
        <SecurityLayersSection />
        <FeaturesSection />
        <IntegrationSection />
        <OpenSourceCta />
      </main>
      <Footer />
    </div>
  )
}

export default App
