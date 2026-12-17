import { createFileRoute } from "@tanstack/react-router"
import { DocsLayout } from "@/components/docs/DocsLayout"
import { useTheme } from "@/components/ThemeProvider"
import { OverviewPage } from "@/content/IntroPages"
import { DOC_PAGES } from "@/content/pages"

const overviewMeta = DOC_PAGES[0]

export const Route = createFileRoute("/docs/")({
  head: () => ({
    meta: [
      { title: `${overviewMeta.title} — reed Docs` },
      { name: "description", content: overviewMeta.summary },
    ],
  }),
  component: DocsOverviewRoute,
})

function DocsOverviewRoute() {
  const { theme, toggleTheme } = useTheme()
  return (
    <DocsLayout page={overviewMeta} theme={theme} onToggleTheme={toggleTheme}>
      <OverviewPage />
    </DocsLayout>
  )
}
