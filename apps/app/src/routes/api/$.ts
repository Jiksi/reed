import { createFileRoute } from '@tanstack/react-router'
import { proxyToGoBackend } from '@/lib/go-proxy'

const handleApiProxy = async ({
  request,
  params,
}: {
  request: Request
  params: { _splat?: string }
}) => {
  const splat = params._splat ? `/${params._splat}` : ''
  return proxyToGoBackend(request, `/api${splat}`)
}

export const Route = createFileRoute('/api/$')({
  server: {
    handlers: {
      GET: handleApiProxy,
      POST: handleApiProxy,
      PUT: handleApiProxy,
      PATCH: handleApiProxy,
      DELETE: handleApiProxy,
      HEAD: handleApiProxy,
      OPTIONS: handleApiProxy,
    },
  },
})
