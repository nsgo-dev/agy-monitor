import { LANG_LABEL, LANG_PATH, LANGS, NSGO_URL, RELEASES_URL, REPO_URL, type Dict, type Lang } from '../i18n'
import { Mark } from './Mark'

export function Footer({ t, lang }: { t: Dict; lang: Lang }) {
  return (
    <footer className="bg-bg py-10">
      <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-6 px-4 sm:flex-row sm:items-center sm:px-6">
        <div className="flex items-center gap-3">
          <Mark className="size-6" />
          <div>
            <div className="text-sm font-semibold text-ink">{t.nav.brand}</div>
            <div className="font-mono text-[11px] text-subtle">
              {t.footer.builtWith} · {t.footer.license}
            </div>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-x-5 gap-y-2 font-mono text-xs text-muted">
          <a href={REPO_URL} target="_blank" rel="noreferrer" className="transition hover:text-cyan">
            {t.footer.github}
          </a>
          <a href={RELEASES_URL} target="_blank" rel="noreferrer" className="transition hover:text-cyan">
            {t.footer.releases}
          </a>
          <a href={NSGO_URL} target="_blank" rel="noreferrer" className="transition hover:text-cyan">
            {t.footer.nsgo}
          </a>
          <span className="text-subtle">{t.footer.switchLang}</span>
          {LANGS.map((option) => (
            <a
              key={option}
              href={LANG_PATH[option]}
              aria-current={option === lang ? 'page' : undefined}
              className={`transition hover:text-cyan ${option === lang ? 'text-cyan' : 'text-ink-2'}`}
            >
              {LANG_LABEL[option]}
            </a>
          ))}
        </div>
      </div>
    </footer>
  )
}
