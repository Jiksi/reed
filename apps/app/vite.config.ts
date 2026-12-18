import { defineConfig } from 'vite'
import { devtools } from '@tanstack/devtools-vite'

import { tanstackStart } from '@tanstack/react-start/plugin/vite'

import viteReact from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const config = defineConfig({
  resolve: { tsconfigPaths: true },
  // Hashed assets go under /app-assets/ (not /assets/) so a reverse proxy can
  // send every /app* path to the dashboard and everything else to apps/site
  // on the same domain without the two bundles colliding.
  build: { assetsDir: 'app-assets' },
  plugins: [devtools(), tailwindcss(), tanstackStart(), viteReact()],
})

export default config
