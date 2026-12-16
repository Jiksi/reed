import { useCallback, useEffect, useState } from "react"
import { BrowserRouter, Navigate, Route, Routes, useLocation } from "react-router-dom"
import { DocsLayout } from "@/components/DocsLayout"
import { DOC_PAGES } from "@/content/pages"
import { ArchitecturePage, GettingStartedPage, OverviewPage } from "@/content/IntroPages"
import {
  ConnectorsPage,
  DeploymentPage,
  PrivacyPage,
  SyncAndImportPage,
  WebUiPage,
} from "@/content/GuidePages"
import {
  CliPage,
  ConfigurationPage,
  FaqPage,
  McpPage,
  RestApiPage,
} from "@/content/ReferencePages"

const ROUTE_COMPONENTS: Record<string, () => React.JSX.Element> = {
  "/": OverviewPage,
  "/getting-started": GettingStartedPage,
  "/architecture": ArchitecturePage,
  "/web-ui": WebUiPage,
  "/sync-and-import": SyncAndImportPage,
  "/privacy": PrivacyPage,
  "/connectors": ConnectorsPage,
  "/deployment": DeploymentPage,
  "/mcp": McpPage,
  "/rest-api": RestApiPage,
  "/cli": CliPage,
  "/configuration": ConfigurationPage,
  "/faq": FaqPage,
}

function DocsShell({
  theme,
  onToggleTheme,
}: {
  theme: "dark" | "light"
  onToggleTheme: () => void
}) {
  const { pathname } = useLocation()
  const normalized = pathname !== "/" && pathname.endsWith("/") ? pathname.slice(0, -1) : pathname
  const pageMeta = DOC_PAGES.find((p) => p.slug === normalized)

  useEffect(() => {
    if (pageMeta) {
      document.title = `${pageMeta.title} — reed Docs`
    }
  }, [pageMeta])

  if (!pageMeta) {
    return <Navigate to="/" replace />
  }

  const PageComponent = ROUTE_COMPONENTS[pageMeta.slug] ?? OverviewPage

  return (
    <DocsLayout page={pageMeta} theme={theme} onToggleTheme={onToggleTheme}>
      <PageComponent />
    </DocsLayout>
  )
}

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
    <BrowserRouter basename="/docs">
      <Routes>
        {DOC_PAGES.map((page) => (
          <Route
            key={page.slug}
            path={page.slug}
            element={<DocsShell theme={theme} onToggleTheme={handleToggleTheme} />}
          />
        ))}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App
