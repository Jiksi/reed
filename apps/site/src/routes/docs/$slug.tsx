import type { JSX } from "react"
import { createFileRoute, redirect } from "@tanstack/react-router"
import { DocsLayout } from "@/components/docs/DocsLayout"
import { useTheme } from "@/components/ThemeProvider"
import {
  ConnectorsPage,
  DeploymentPage,
  PrivacyPage,
  SyncAndImportPage,
  WebUiPage,
} from "@/content/GuidePages"
import { ArchitecturePage, GettingStartedPage, OverviewPage } from "@/content/IntroPages"
import { DOC_PAGES } from "@/content/pages"
import { ChangelogPage } from "@/content/ChangelogPage"
import {
  CliPage,
  ConfigurationPage,
  FaqPage,
  McpPage,
  RestApiPage,
} from "@/content/ReferencePages"

const DOC_ROUTE_COMPONENTS: Record<string, () => JSX.Element> = {
  "/docs": OverviewPage,
  "/docs/getting-started": GettingStartedPage,
  "/docs/architecture": ArchitecturePage,
  "/docs/web-ui": WebUiPage,
  "/docs/sync-and-import": SyncAndImportPage,
  "/docs/privacy": PrivacyPage,
  "/docs/connectors": ConnectorsPage,
  "/docs/deployment": DeploymentPage,
  "/docs/mcp": McpPage,
  "/docs/rest-api": RestApiPage,
  "/docs/cli": CliPage,
  "/docs/configuration": ConfigurationPage,
  "/docs/faq": FaqPage,
  "/docs/changelog": ChangelogPage,
}

export const Route = createFileRoute("/docs/$slug")({
  beforeLoad: ({ params }) => {
    const slugPath = `/docs/${params.slug}`
    const pageMeta = DOC_PAGES.find((p) => p.slug === slugPath)
    if (!pageMeta) {
      throw redirect({ to: "/docs" })
    }
    return { pageMeta }
  },
  loader: ({ context }) => ({ pageMeta: context.pageMeta }),
  head: ({ loaderData }) => {
    const pageMeta = loaderData?.pageMeta ?? DOC_PAGES[0]
    return {
      meta: [
        { title: `${pageMeta.title} — reed Docs` },
        { name: "description", content: pageMeta.summary },
      ],
    }
  },
  component: DocsSlugRoute,
})

function DocsSlugRoute() {
  const { pageMeta } = Route.useLoaderData()
  const { theme, toggleTheme } = useTheme()
  const PageComponent = DOC_ROUTE_COMPONENTS[pageMeta.slug] ?? OverviewPage

  return (
    <DocsLayout page={pageMeta} theme={theme} onToggleTheme={toggleTheme}>
      <PageComponent />
    </DocsLayout>
  )
}
