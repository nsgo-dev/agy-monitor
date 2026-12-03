import { createFileRoute } from '@tanstack/react-router'
import { Page } from '../../components/Page'
import { pageHead } from '../../head'

export const Route = createFileRoute('/de/')({
  head: () => pageHead('de'),
  component: () => <Page lang="de" />,
})
