import type { ReactNode } from "react"
import { HeadContent, Link, Outlet, Scripts, createRootRoute } from "@tanstack/react-router"
import { TanStackDevtools } from "@tanstack/react-devtools"
import { TanStackRouterDevtoolsPanel } from "@tanstack/react-router-devtools"
import { Toaster } from "sonner"

import { LanguageProvider } from "@/components/LanguageProvider"
import { ThemeProvider } from "@/components/ThemeProvider"
import appCss from "@/styles.css?url"

const THEME_INIT_SCRIPT = `(function(){try{var t=localStorage.getItem('reed-theme')||localStorage.getItem('reed-site-theme');var r=document.documentElement;if(t==='light'||t==='dark'){r.classList.remove('light','dark');r.classList.add(t);}}catch(e){}})();`

export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { name: "theme-color", content: "#103D33" },
      { title: "reed — Local Read-Only WhatsApp MCP Server & REST API" },
      {
        name: "description",
        content:
          "A local, strictly read-only WhatsApp MCP server and REST API written in Go, paired with a unified TanStack Start Web App & Docs.",
      },
      {
        property: "og:title",
        content: "reed — Local Read-Only WhatsApp MCP Server & REST API",
      },
      {
        property: "og:description",
        content:
          "Let AI assistants search, summarize, and analyze selected WhatsApp chats safely on your own machine — strictly read-only by construction.",
      },
      { property: "og:type", content: "website" },
    ],
    links: [
      { rel: "icon", type: "image/svg+xml", href: "/reed-logo.svg" },
      { rel: "preconnect", href: "https://fonts.googleapis.com" },
      { rel: "preconnect", href: "https://fonts.gstatic.com", crossOrigin: "anonymous" },
      {
        rel: "stylesheet",
        href: "https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500&family=Space+Grotesk:wght@500;600;700&display=swap",
      },
      { rel: "stylesheet", href: appCss },
    ],
  }),
  component: RootComponent,
  notFoundComponent: RootNotFound,
  shellComponent: RootDocument,
})

function RootComponent() {
  return (
    <ThemeProvider>
      <LanguageProvider>
        <Outlet />
        <Toaster richColors position="bottom-right" />
      </LanguageProvider>
    </ThemeProvider>
  )
}

function RootNotFound() {
  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col items-center justify-center px-4 text-center">
      <h1 className="font-brand text-3xl font-bold tracking-tight">404 — Page Not Found</h1>
      <p className="mt-2 text-sm text-muted-foreground">
        The requested route does not exist in reed.
      </p>
      <div className="mt-6 flex items-center gap-3">
        <Link
          to="/"
          className="inline-flex h-10 items-center rounded-lg bg-primary px-4 text-sm font-semibold text-primary-foreground"
        >
          Back to Home
        </Link>
        <Link
          to="/docs"
          className="inline-flex h-10 items-center rounded-lg border border-border bg-card px-4 text-sm font-medium text-foreground"
        >
          Documentation
        </Link>
      </div>
    </div>
  )
}

function RootDocument({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className="dark" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
        <HeadContent />
      </head>
      <body className="min-h-screen bg-background text-foreground antialiased selection:bg-[#8CF5BE]/30 selection:text-foreground">
        {children}
        <TanStackDevtools
          config={{
            position: "bottom-right",
          }}
          plugins={[
            {
              name: "TanStack Router",
              render: <TanStackRouterDevtoolsPanel />,
            },
          ]}
        />
        <Scripts />
      </body>
    </html>
  )
}
