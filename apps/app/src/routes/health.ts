import { createFileRoute } from '@tanstack/react-router'
import { proxyToGoBackend } from '@/lib/go-proxy'

export const Route = createFileRoute('/health')({
  server: {
    handlers: {
      GET: async ({ request }) => proxyToGoBackend(request, '/health'),
    },
  },
})
