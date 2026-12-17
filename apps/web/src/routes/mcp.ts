import { createFileRoute } from '@tanstack/react-router'
import { proxyToGoBackend } from '@/lib/go-proxy'

const handleMcpProxy = async ({ request }: { request: Request }) => {
  return proxyToGoBackend(request, '/mcp')
}

export const Route = createFileRoute('/mcp')({
  server: {
    handlers: {
      GET: handleMcpProxy,
      POST: handleMcpProxy,
      DELETE: handleMcpProxy,
      OPTIONS: handleMcpProxy,
    },
  },
})
