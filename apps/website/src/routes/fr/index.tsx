import { createFileRoute } from '@tanstack/react-router'
import { Page } from '../../components/Page'
import { pageHead } from '../../head'

export const Route = createFileRoute('/fr/')({
  head: () => pageHead('fr'),
  component: () => <Page lang="fr" />,
})
