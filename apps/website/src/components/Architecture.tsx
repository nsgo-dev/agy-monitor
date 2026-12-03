import type { Dict } from '../i18n'

export function Architecture({ t }: { t: Dict }) {
  return (
    <section id="architecture" className="border-b border-line bg-bg py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <p className="font-mono text-xs tracking-widest text-emerald">{t.architecture.eyebrow}</p>
        <h2 className="mt-2.5 max-w-2xl text-2xl font-semibold tracking-tight text-ink sm:text-4xl">
          {t.architecture.title}
        </h2>
        <p className="mt-3 max-w-2xl text-sm leading-relaxed text-muted sm:text-base">{t.architecture.sub}</p>

        <div className="mt-10 grid grid-cols-1 border border-line bg-surface lg:grid-cols-3">
          {t.architecture.stages.map((stage, idx) => (
            <div
              key={stage.step}
              className={`flex min-w-0 flex-col justify-between p-6 ${
                idx > 0 ? 'border-t border-line lg:border-l lg:border-t-0' : ''
              }`}
            >
              <div>
                <div className="flex items-center justify-between">
                  <span className="font-mono text-[11px] tracking-widest text-cyan">{stage.step}</span>
                  <span className="font-mono text-[11px] text-subtle">{stage.subtitle}</span>
                </div>
                <h3 className="mt-3 text-lg font-semibold tracking-tight text-ink">{stage.title}</h3>
                <p className="mt-2.5 text-sm leading-relaxed text-muted">{stage.detail}</p>
              </div>
              <div className="mt-5 overflow-x-auto border border-line bg-bg px-3 py-2 font-mono text-[11px] text-emerald">
                {stage.code}
              </div>
            </div>
          ))}
        </div>

        <p className="mt-5 border-l-2 border-cyan/60 pl-4 font-mono text-xs leading-relaxed text-muted">
          {t.architecture.footnote}
        </p>
      </div>
    </section>
  )
}
