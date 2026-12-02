import { defineConfig } from 'astro/config';

export default defineConfig({
  output: 'static',
  build: {
    format: 'directory',
  },
  trailingSlash: 'always',
  vite: {
    server: {
      proxy: {
        '/v1': {
          target: 'http://127.0.0.1:8080',
          changeOrigin: true,
        },
        '/mcp': {
          target: 'http://127.0.0.1:8080',
          changeOrigin: true,
        },
      },
    },
  },
});