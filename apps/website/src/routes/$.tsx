import { createFileRoute } from '@tanstack/react-router'
import { NotFound } from '../components/NotFound'

export const Route = createFileRoute('/$')({
  head: () => ({
    meta: [
      { title: '404 · Antigravity Monitor' },
      { name: 'robots', content: 'noindex' },
    ],
  }),
  component: NotFound,
})
