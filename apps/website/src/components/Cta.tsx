import { REPO_URL, type Dict } from '../i18n'
import { DownloadIcon, GitHubIcon } from './icons'

export function Cta({ t }: { t: Dict }) {
  return (
    <section className="relative overflow-hidden border-b border-line bg-surface py-20">
      <div className="flight-grid pointer-events-none absolute inset-0 opacity-50" />
      <div className="relative mx-auto max-w-4xl px-4 text-center sm:px-6">
        <h2 className="text-2xl font-semibold tracking-tight text-ink sm:text-4xl">{t.cta.title}</h2>
        <p className="mx-auto mt-3 max-w-xl text-sm leading-relaxed text-muted sm:text-base">{t.cta.sub}</p>
        <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
          <a
            href="#download"
            className="inline-flex items-center gap-2 bg-cyan px-5 py-2.5 font-mono text-xs font-semibold text-bg transition hover:brightness-110"
          >
            <DownloadIcon className="size-4" />
            <span>{t.cta.primary}</span>
          </a>
          <a
            href={REPO_URL}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-2 border border-line-strong bg-bg px-5 py-2.5 font-mono text-xs font-medium text-ink transition hover:border-cyan/60 hover:text-cyan"
          >
            <GitHubIcon className="size-4" />
            <span>{t.cta.secondary}</span>
          </a>
        </div>
      </div>
    </section>
  )
}
