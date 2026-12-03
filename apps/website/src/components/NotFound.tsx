import { Link, useRouterState } from '@tanstack/react-router'
import { DICTS, LANG_PATH, langFromPath } from '../i18n'

export function NotFound() {
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const lang = langFromPath(pathname)
  const t = DICTS[lang].notFound

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-bg px-6 text-center text-ink">
      <div className="max-w-md border border-line bg-surface p-8">
        <p className="font-mono text-xs tracking-widest text-rose">{t.code}</p>
        <h1 className="mt-3 text-2xl font-semibold tracking-tight">{t.title}</h1>
        <p className="mt-3 text-sm leading-relaxed text-muted">{t.body}</p>
        <Link
          to={LANG_PATH[lang]}
          className="mt-6 inline-flex items-center border border-cyan/50 bg-cyan/10 px-4 py-2 font-mono text-xs font-medium text-cyan transition hover:bg-cyan hover:text-bg"
        >
          {t.back}
        </Link>
      </div>
    </div>
  )
}
