import type { Dict } from '../i18n'

export function Faq({ t }: { t: Dict }) {
  return (
    <section id="faq" className="border-b border-line bg-bg py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <p className="font-mono text-xs tracking-widest text-cyan">{t.faq.eyebrow}</p>
        <h2 className="mt-2.5 text-2xl font-semibold tracking-tight text-ink sm:text-4xl">{t.faq.title}</h2>

        <div className="mt-10 grid grid-cols-1 border-l border-t border-line md:grid-cols-2">
          {t.faq.items.map((item) => (
            <div key={item.q} className="border-b border-r border-line bg-surface p-6">
              <h3 className="text-sm font-semibold leading-snug text-ink sm:text-base">{item.q}</h3>
              <p className="mt-2.5 text-sm leading-relaxed text-muted">{item.a}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
