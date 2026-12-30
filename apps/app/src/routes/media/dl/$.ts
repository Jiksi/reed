import { createFileRoute } from '@tanstack/react-router'
import { proxyToGoBackend } from '@/lib/go-proxy'

const handleSignedMediaProxy = async ({
  request,
  params,
}: {
  request: Request
  params: { _splat?: string }
}) => {
  const splat = params._splat ? `/${params._splat}` : ''
  return proxyToGoBackend(request, `/media/dl${splat}`)
}

export const Route = createFileRoute('/media/dl/$')({
  server: {
    handlers: {
      GET: handleSignedMediaProxy,
    },
  },
})
