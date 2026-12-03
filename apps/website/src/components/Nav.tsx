import { Link } from '@tanstack/react-router'
import { LANG_PATH, REPO_URL, type Dict, type Lang } from '../i18n'
import { Mark } from './Mark'
import { DownloadIcon, GitHubIcon } from './icons'

export function Nav({ t, lang }: { t: Dict; lang: Lang }) {
  const other: Lang = lang === 'en' ? 'zh' : 'en'

  return (
    <header className="sticky top-0 z-40 border-b border-line bg-bg/90 backdrop-blur-md">
      <nav
        aria-label={t.nav.aria}
        className="mx-auto flex h-[52px] max-w-6xl items-center justify-between gap-4 px-4 sm:px-6"
      >
        <Link
          to={LANG_PATH[lang]}
          aria-label={t.nav.home}
          className="flex min-w-0 shrink items-center gap-2 text-sm font-semibold tracking-tight text-ink transition hover:text-cyan"
        >
          <Mark className="size-6 shrink-0" />
          <span className="truncate">{t.nav.brand}</span>
        </Link>

        <div className="hidden items-center gap-1 md:flex">
          {[
            { href: '#views', label: t.nav.views },
            { href: '#features', label: t.nav.features },
            { href: '#architecture', label: t.nav.architecture },
            { href: '#download', label: t.nav.download },
            { href: '#faq', label: t.nav.faq },
          ].map((item) => (
            <a
              key={item.href}
              href={item.href}
              className="px-3 py-1.5 text-[13px] text-muted transition hover:text-ink"
            >
              {item.label}
            </a>
          ))}
        </div>

        <div className="flex shrink-0 items-center gap-2">
          <Link
            to={LANG_PATH[other]}
            aria-label={t.nav.langName}
            className="border border-line bg-surface px-2.5 py-1 font-mono text-xs text-muted transition hover:border-line-strong hover:text-ink"
          >
            {t.nav.langLabel}
          </Link>
          <a
            href={REPO_URL}
            target="_blank"
            rel="noreferrer"
            aria-label={t.nav.github}
            className="hidden border border-line bg-surface p-1.5 text-muted transition hover:border-line-strong hover:text-ink sm:inline-flex"
          >
            <GitHubIcon className="size-4" />
          </a>
          <a
            href="#download"
            className="inline-flex items-center gap-1.5 border border-cyan/50 bg-cyan/10 px-3 py-1.5 font-mono text-xs font-medium text-cyan transition hover:bg-cyan hover:text-bg"
          >
            <DownloadIcon className="size-3.5" />
            <span>{t.nav.cta}</span>
          </a>
        </div>
      </nav>
    </header>
  )
}
