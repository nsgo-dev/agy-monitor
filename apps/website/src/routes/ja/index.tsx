import { createFileRoute } from '@tanstack/react-router'
import { Page } from '../../components/Page'
import { pageHead } from '../../head'

export const Route = createFileRoute('/ja/')({
  head: () => pageHead('ja'),
  component: () => <Page lang="ja" />,
})
