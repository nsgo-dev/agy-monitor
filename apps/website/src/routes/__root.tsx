import { QueryClientProvider } from '@tanstack/react-query'
import { HeadContent, Scripts, createRootRouteWithContext, useRouteContext, useRouterState } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { NotFound } from '../components/NotFound'
import { HTML_LANG, asset, langFromPath } from '../i18n'
import type { RouterContext } from '../router'
import css from '../styles.css?url'

export const Route = createRootRouteWithContext<RouterContext>()({
  head: () => ({
    meta: [
      { charSet: 'utf-8' },
      { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      { name: 'theme-color', content: '#07080B' },
      { name: 'mobile-web-app-capable', content: 'yes' },
      { name: 'apple-mobile-web-app-capable', content: 'yes' },
      { name: 'apple-mobile-web-app-status-bar-style', content: 'black-translucent' },
      { name: 'apple-mobile-web-app-title', content: 'Antigravity Monitor' },
      { title: 'Antigravity Monitor' },
    ],
    links: [
      { rel: 'stylesheet', href: css },
      { rel: 'icon', type: 'image/svg+xml', href: asset('favicon.svg') },
      { rel: 'apple-touch-icon', href: asset('apple-touch-icon.png') },
      { rel: 'manifest', href: asset('manifest.webmanifest') },
      { rel: 'sitemap', type: 'application/xml', href: asset('sitemap.xml') },
    ],
  }),
  shellComponent: RootDocument,
  notFoundComponent: NotFound,
})

function RootDocument({ children }: { children: ReactNode }) {
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const { queryClient } = useRouteContext({ from: '__root__' })
  return (
    <html lang={HTML_LANG[langFromPath(pathname)]}>
      <head>
        <HeadContent />
      </head>
      <body>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
        <Scripts />
      </body>
    </html>
  )
}
