import path from "path"
import { fileURLToPath } from "url"
import ts from "typescript"
import { defineConfig } from "vite"

const __dirname = path.dirname(fileURLToPath(import.meta.url))

function noEsbuildPlugin() {
  return {
    name: "ts-transpile-and-define-no-esbuild",
    enforce: "pre",
    configResolved(config) {
      const definePlugin = config.plugins.find((p) => p && p.name === "vite:define")
      if (definePlugin && definePlugin.transform) {
        const isBuild = config.command === "build"
        definePlugin.transform = {
          handler(code, id) {
            if (!isBuild) return null
            if (id.endsWith(".css") || id.endsWith(".html")) return null
            if (
              !code.includes("process.env") &&
              !code.includes("import.meta.env") &&
              !code.includes("import.meta.hot")
            ) {
              return null
            }
            const replaced = code
              .replaceAll("process.env.NODE_ENV", JSON.stringify("production"))
              .replaceAll("import.meta.env.MODE", JSON.stringify("production"))
              .replaceAll("import.meta.env.BASE_URL", JSON.stringify("/"))
              .replaceAll("import.meta.env.PROD", "true")
              .replaceAll("import.meta.env.DEV", "false")
              .replaceAll("import.meta.env.SSR", "false")
              .replaceAll("import.meta.hot", "undefined")
            if (replaced === code) return null
            return { code: replaced, map: null }
          },
        }
      }
    },
    transform(code, id) {
      const cleanId = id.split("?")[0]
      if (!cleanId.endsWith(".ts") && !cleanId.endsWith(".tsx")) {
        return null
      }
      const res = ts.transpileModule(code, {
        fileName: cleanId,
        compilerOptions: {
          target: ts.ScriptTarget.ES2022,
          module: ts.ModuleKind.ESNext,
          moduleResolution: ts.ModuleResolutionKind.Bundler,
          jsx: ts.JsxEmit.ReactJSX,
          esModuleInterop: true,
          allowSyntheticDefaultImports: true,
          isolatedModules: true,
          sourceMap: false,
        },
      })
      return { code: res.outputText, map: null }
    },
  }
}

export default defineConfig({
  plugins: [noEsbuildPlugin()],
  esbuild: false,
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
  build: {
    minify: false,
    cssMinify: false,
  },
  server: {
    proxy: {
      "/api": "http://127.0.0.1:8787",
      "/mcp": "http://127.0.0.1:8787",
    },
  },
})
