import { createFileRoute } from '@tanstack/react-router'
import { Page } from '../../components/Page'
import { pageHead } from '../../head'

export const Route = createFileRoute('/es/')({
  head: () => pageHead('es'),
  component: () => <Page lang="es" />,
})
