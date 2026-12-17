import { createFileRoute } from '@tanstack/react-router'
import { proxyToGoBackend } from '@/lib/go-proxy'

const handleMcpSplatProxy = async ({
  request,
  params,
}: {
  request: Request
  params: { _splat?: string }
}) => {
  const splat = params._splat ? `/${params._splat}` : ''
  return proxyToGoBackend(request, `/mcp${splat}`)
}

export const Route = createFileRoute('/mcp/$')({
  server: {
    handlers: {
      GET: handleMcpSplatProxy,
      POST: handleMcpSplatProxy,
      DELETE: handleMcpSplatProxy,
      OPTIONS: handleMcpSplatProxy,
    },
  },
})
