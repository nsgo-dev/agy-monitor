import { QueryClient } from '@tanstack/react-query'
import { createRouter } from '@tanstack/react-router'
import { BASE_PATH } from './i18n'
import { routeTree } from './routeTree.gen'

export interface RouterContext {
  queryClient: QueryClient
}

export function getRouter() {
  const queryClient = new QueryClient()
  return createRouter({
    routeTree,
    basepath: BASE_PATH || '/',
    context: { queryClient },
    scrollRestoration: true,
    defaultPreload: 'intent',
    trailingSlash: 'always',
  })
}

declare module '@tanstack/react-router' {
  interface Register {
    router: ReturnType<typeof getRouter>
  }
}
