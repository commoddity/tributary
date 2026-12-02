import { existsSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath, URL } from 'node:url'

import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig, type Connect, type ViteDevServer } from 'vite'

const apiOrigin = process.env.TRIBUTARY_API_ORIGIN || 'http://127.0.0.1:8080'

const proxy = {
  '/v1': { target: apiOrigin, changeOrigin: true },
  '/mcp': { target: apiOrigin, changeOrigin: true },
}

function missingHashedAsset(root: string): Connect.NextHandleFunction {
  return (req, res, next) => {
    const pathname = (req.url ?? '').split('?')[0] ?? ''
    if (!pathname.startsWith('/assets/')) {
      next()
      return
    }
    const last = pathname.slice(pathname.lastIndexOf('/') + 1)
    if (!last.includes('.')) {
      next()
      return
    }
    if (!existsSync(path.join(root, 'dist', pathname))) {
      res.statusCode = 404
      res.setHeader('Content-Type', 'text/plain; charset=utf-8')
      res.end('not found')
      return
    }
    next()
  }
}

function guardAssets(server: ViteDevServer) {
  server.middlewares.use(missingHashedAsset(server.config.root))
}

export default defineConfig({
  plugins: [
    vue(),
    tailwindcss(),
    {
      name: 'missing-hashed-asset',
      configureServer: guardAssets,
      configurePreviewServer: guardAssets,
    },
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: { proxy },
  preview: { proxy },
})
