import { DICTS, type Lang } from '../i18n'
import { Architecture } from './Architecture'
import { Cta } from './Cta'
import { Download } from './Download'
import { Faq } from './Faq'
import { Features } from './Features'
import { Footer } from './Footer'
import { Hero } from './Hero'
import { Nav } from './Nav'
import { ViewsShowcase } from './ViewsShowcase'

export function Page({ lang }: { lang: Lang }) {
  const t = DICTS[lang]
  return (
    <div className="min-h-screen overflow-x-clip bg-bg text-ink">
      <Nav t={t} lang={lang} />
      <main>
        <Hero t={t} />
        <ViewsShowcase t={t} />
        <Features t={t} />
        <Architecture t={t} />
        <Download t={t} />
        <Faq t={t} />
        <Cta t={t} />
      </main>
      <Footer t={t} lang={lang} />
    </div>
  )
}
