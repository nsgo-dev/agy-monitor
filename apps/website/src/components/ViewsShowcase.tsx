import { useState } from 'react'
import { asset, type Dict } from '../i18n'
import { CheckIcon } from './icons'

export function ViewsShowcase({ t }: { t: Dict }) {
  const [activeId, setActiveId] = useState(t.views.tabs[0]?.id ?? 'cockpit')
  const active = t.views.tabs.find((tab) => tab.id === activeId) ?? t.views.tabs[0]!

  return (
    <section id="views" className="border-b border-line bg-bg py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <p className="font-mono text-xs tracking-widest text-cyan">{t.views.eyebrow}</p>
        <h2 className="mt-2.5 max-w-2xl text-2xl font-semibold tracking-tight text-ink sm:text-4xl">
          {t.views.title}
        </h2>
        <p className="mt-3 max-w-2xl text-sm leading-relaxed text-muted sm:text-base">{t.views.sub}</p>

        {/* Segmented Command Bar Tabs */}
        <div
          role="tablist"
          aria-label={t.views.eyebrow}
          className="mt-8 grid grid-cols-2 border border-line bg-surface sm:grid-cols-4"
        >
          {t.views.tabs.map((tab, idx) => {
            const selected = tab.id === active.id
            return (
              <button
                key={tab.id}
                type="button"
                role="tab"
                aria-selected={selected}
                onClick={() => setActiveId(tab.id)}
                className={`relative flex items-center justify-between gap-2 px-4 py-3 text-left transition ${
                  idx > 0 ? 'border-l border-line' : ''
                } ${idx >= 2 ? 'border-t border-line sm:border-t-0' : ''} ${
                  selected ? 'bg-surface-2 text-ink' : 'text-muted hover:bg-surface-2/60 hover:text-ink'
                }`}
              >
                {selected && <span className="absolute inset-x-0 bottom-0 h-[2px] bg-cyan" />}
                <span className="text-xs font-medium sm:text-sm">{tab.label}</span>
                <kbd className="border border-line-strong bg-bg px-1.5 py-0.5 font-mono text-[10px] text-subtle">
                  {tab.shortcut}
                </kbd>
              </button>
            )
          })}
        </div>

        {/* Active View Panel */}
        <div className="grid border-x border-b border-line bg-surface lg:grid-cols-12">
          <div className="flex min-w-0 flex-col justify-between border-b border-line p-6 lg:col-span-4 lg:border-b-0 lg:border-r lg:p-7">
            <div>
              <div className="inline-flex items-center gap-2 font-mono text-[11px] text-cyan">
                <span>{active.shortcut}</span>
                <span>·</span>
                <span>{active.label}</span>
              </div>
              <h3 className="mt-3 text-xl font-semibold tracking-tight text-ink">{active.title}</h3>
              <p className="mt-3 text-sm leading-relaxed text-muted">{active.summary}</p>
            </div>

            <ul className="mt-6 space-y-3 border-t border-line pt-5">
              {active.bullets.map((bullet) => (
                <li key={bullet} className="flex items-start gap-2.5 text-xs leading-relaxed text-ink-2 sm:text-[13px]">
                  <CheckIcon className="mt-0.5 size-4 shrink-0 text-emerald" />
                  <span>{bullet}</span>
                </li>
              ))}
            </ul>
          </div>

          <div
            className={`relative flex min-w-0 items-center justify-center bg-bg lg:col-span-8 ${
              active.portrait ? 'flight-grid p-8' : 'p-4 sm:p-6'
            }`}
          >
            <div
              className={`overflow-hidden border border-line-strong bg-surface ${
                active.portrait ? 'w-full max-w-[336px] rounded-xl shadow-2xl' : 'w-full'
              }`}
            >
              <img
                src={asset(active.shot)}
                alt={active.shotAlt}
                loading="lazy"
                className="block h-auto w-full"
              />
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
