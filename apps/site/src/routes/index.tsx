import { createFileRoute } from "@tanstack/react-router"
import { useTheme } from "@/components/ThemeProvider"
import { FeaturesSection } from "@/components/landing/FeaturesSection"
import { Footer } from "@/components/landing/Footer"
import { HeroSection } from "@/components/landing/HeroSection"
import { IntegrationSection } from "@/components/landing/IntegrationSection"
import { Navbar } from "@/components/landing/Navbar"
import { OpenSourceCta } from "@/components/landing/OpenSourceCta"
import { SecurityLayersSection } from "@/components/landing/SecurityLayersSection"

export const Route = createFileRoute("/")({
  head: () => ({
    meta: [
      { title: "reed — Local Read-Only WhatsApp MCP Server & REST API" },
      {
        name: "description",
        content:
          "A local, strictly read-only WhatsApp MCP server and GET-only REST API written in Go, paired with a unified React + shadcn/ui dashboard.",
      },
    ],
  }),
  component: LandingPage,
})

function LandingPage() {
  const { theme, toggleTheme } = useTheme()

  return (
    <div className="min-h-screen bg-background text-foreground">
      <Navbar theme={theme} onToggleTheme={toggleTheme} />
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
