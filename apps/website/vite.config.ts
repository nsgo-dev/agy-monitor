import { tanstackStart } from '@tanstack/react-start/plugin/vite'
import tailwindcss from '@tailwindcss/vite'
import viteReact from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

// Every route is prerendered to static HTML in dist/client, which the website workflow publishes to GitHub Pages.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', 'VITE_')
  const rawBase = (env.VITE_BASE_PATH ?? '').trim()
  const base = rawBase && rawBase !== '/' ? `/${rawBase.replace(/^\/+|\/+$/g, '')}/` : '/'

  return {
    base,
    server: { port: 3000 },
    plugins: [
      tailwindcss(),
      tanstackStart({
        prerender: {
          enabled: true,
          crawlLinks: true,
          failOnError: true,
        },
        pages: [
          { path: '/' },
          { path: '/zh/' },
          { path: '/ja/' },
          { path: '/es/' },
          { path: '/fr/' },
          { path: '/de/' },
          // GitHub Pages serves 404.html for unknown paths.
          { path: '/404', prerender: { enabled: true, outputPath: '/404.html', crawlLinks: false } },
        ],
      }),
      viteReact(),
    ],
  }
})
