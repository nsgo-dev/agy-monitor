import type { Dict } from '../i18n'

const ACCENT_DOT: Record<'cyan' | 'emerald' | 'amber' | 'rose', string> = {
  cyan: 'bg-cyan',
  emerald: 'bg-emerald',
  amber: 'bg-amber',
  rose: 'bg-rose',
}

const ACCENT_TEXT: Record<'cyan' | 'emerald' | 'amber' | 'rose', string> = {
  cyan: 'text-cyan',
  emerald: 'text-emerald',
  amber: 'text-amber',
  rose: 'text-rose',
}

export function Features({ t }: { t: Dict }) {
  return (
    <section id="features" className="border-b border-line bg-surface py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <p className="font-mono text-xs tracking-widest text-cyan">{t.features.eyebrow}</p>
        <h2 className="mt-2.5 max-w-2xl text-2xl font-semibold tracking-tight text-ink sm:text-4xl">
          {t.features.title}
        </h2>
        <p className="mt-3 max-w-2xl text-sm leading-relaxed text-muted sm:text-base">{t.features.sub}</p>

        {/* Seamless 1px 6-Cell Architectural Grid */}
        <div className="mt-10 grid grid-cols-1 border-l border-t border-line sm:grid-cols-2 lg:grid-cols-3">
          {t.features.items.map((item) => (
            <article
              key={item.code}
              className="border-b border-r border-line bg-bg p-6 transition hover:bg-surface-2/70"
            >
              <div className="flex items-center gap-2">
                <span className={`size-2 rounded-full ${ACCENT_DOT[item.accent]}`} />
                <span className={`font-mono text-[11px] tracking-widest ${ACCENT_TEXT[item.accent]}`}>
                  {item.code}
                </span>
              </div>
              <h3 className="mt-4 text-base font-semibold tracking-tight text-ink">{item.title}</h3>
              <p className="mt-2 text-sm leading-relaxed text-muted">{item.body}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  )
}
