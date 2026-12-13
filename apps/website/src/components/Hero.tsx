import { useState } from 'react'
import { REPO_URL, asset, type Dict } from '../i18n'
import { useLatestRelease } from '../release'
import { DownloadIcon, GitHubIcon, MoonIcon, SunIcon } from './icons'

export function Hero({ t }: { t: Dict }) {
  const [previewTheme, setPreviewTheme] = useState<'dark' | 'light'>('dark')
  const [hasSwitchedTheme, setHasSwitchedTheme] = useState(false)
  const { data: release } = useLatestRelease()

  const isDark = previewTheme === 'dark'
  const shotSrc = asset(isDark ? 'shots/cockpit-dark.png' : 'shots/cockpit-light.png')
  const shotAlt = isDark ? t.hero.previewAltDark : t.hero.previewAltLight
  const caption = isDark ? t.hero.previewCaptionDark : t.hero.previewCaptionLight

  const primaryHref = release?.macAsset?.url ?? '#download'

  const selectTheme = (theme: 'dark' | 'light') => {
    if (theme === previewTheme) return
    setHasSwitchedTheme(true)
    setPreviewTheme(theme)
  }

  return (
    <section className="hero-section relative overflow-hidden border-b border-line">
      <div className="flight-grid hero-grid pointer-events-none absolute opacity-70" aria-hidden="true" />
      <div className="hero-radial hero-glow pointer-events-none absolute inset-0" aria-hidden="true" />
      <div className="hero-scanline pointer-events-none absolute inset-x-0 top-0" aria-hidden="true" />
      <div className="hero-beam pointer-events-none absolute" aria-hidden="true" />

      <div className="site-shell relative pb-16 pt-14 sm:pt-20">
        {/* Status strip */}
        <div className="hero-reveal hero-reveal-1 flex flex-wrap items-center gap-x-3 gap-y-2">
          <span className="inline-flex items-center gap-2 border border-emerald/35 bg-emerald-dim px-2.5 py-1 font-mono text-[11px] font-medium tracking-wider text-emerald">
            <span className="live-pulse size-1.5 rounded-full bg-emerald" />
            {t.hero.statusTag}
          </span>
          <span className="font-mono text-[11px] tracking-wider text-subtle">
            {release?.version ? `${release.version} · ` : ''}
            {t.hero.statusMeta}
          </span>
        </div>

        {/* Headline */}
        <h1 className="hero-reveal hero-reveal-2 mt-6 text-3xl font-semibold tracking-tight text-ink sm:text-5xl lg:text-[54px] lg:leading-[1.1]">
          {t.hero.titleLead}
          <span className="hero-title-accent text-cyan">{t.hero.titleAccent}</span>
        </h1>

        <p className="hero-reveal hero-reveal-3 mt-5 text-base leading-relaxed text-muted sm:text-lg">
          {t.hero.sub}
        </p>

        {/* Actions */}
        <div className="hero-reveal hero-reveal-4 mt-8 flex flex-wrap items-center gap-3">
          <a
            href={primaryHref}
            className="inline-flex items-center gap-2 bg-cyan px-5 py-2.5 font-mono text-xs font-semibold tracking-wide text-bg transition hover:brightness-110"
          >
            <DownloadIcon className="size-4" />
            <span>{t.hero.primary}</span>
            {release?.version && (
              <span className="border-l border-bg/30 pl-2 text-[11px] opacity-80">{release.version}</span>
            )}
          </a>
          <a
            href={REPO_URL}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-2 border border-line-strong bg-surface px-5 py-2.5 font-mono text-xs font-medium text-ink transition hover:border-cyan/60 hover:text-cyan"
          >
            <GitHubIcon className="size-4" />
            <span>{t.hero.secondary}</span>
          </a>
        </div>

        {/* Live App Frame with Dark / Light Theme Toggle */}
        <div className="hero-preview hero-reveal hero-reveal-5 mt-12 border border-line-strong bg-surface">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line bg-surface-2 px-4 py-2.5">
            <div className="flex items-center gap-2.5">
              <div className="flex items-center gap-1.5" aria-hidden="true">
                <span className="size-2.5 rounded-full bg-rose/70" />
                <span className="size-2.5 rounded-full bg-amber/70" />
                <span className="size-2.5 rounded-full bg-emerald/70" />
              </div>
              <span className="hidden font-mono text-[11px] text-muted sm:inline">{caption}</span>
            </div>

            <div
              role="group"
              aria-label="Theme preview switcher"
              className="inline-flex border border-line bg-bg p-0.5"
            >
              <button
                type="button"
                onClick={() => selectTheme('dark')}
                aria-pressed={isDark}
                className={`inline-flex items-center gap-1.5 px-2.5 py-1 font-mono text-[11px] transition ${
                  isDark ? 'bg-cyan/15 text-cyan' : 'text-muted hover:text-ink'
                }`}
              >
                <MoonIcon className="size-3.5" />
                <span>{t.hero.themeDark}</span>
              </button>
              <button
                type="button"
                onClick={() => selectTheme('light')}
                aria-pressed={!isDark}
                className={`inline-flex items-center gap-1.5 px-2.5 py-1 font-mono text-[11px] transition ${
                  !isDark ? 'bg-cyan/15 text-cyan' : 'text-muted hover:text-ink'
                }`}
              >
                <SunIcon className="size-3.5" />
                <span>{t.hero.themeLight}</span>
              </button>
            </div>
          </div>

          <div className="relative overflow-hidden bg-bg">
            <img
              key={shotSrc}
              src={shotSrc}
              alt={shotAlt}
              width={1160}
              height={700}
              className={`${hasSwitchedTheme ? 'hero-shot-switch' : 'hero-shot'} block h-auto w-full`}
            />
          </div>

          {/* 5-Cell Seamless 1px Telemetry Ribbon echoing the app's Hero Telemetry Ribbon */}
          <div className="grid grid-cols-2 border-t border-line bg-surface sm:grid-cols-5">
            {t.hero.ribbon.map((cell, idx) => {
              const valueTone =
                cell.tone === 'cyan'
                  ? 'text-cyan'
                  : cell.tone === 'emerald'
                    ? 'text-emerald'
                    : cell.tone === 'amber'
                      ? 'text-amber'
                      : 'text-ink'
              return (
                <div
                  key={cell.label}
                  className={`hero-ribbon-cell min-w-0 border-b border-line p-4 sm:border-b-0 ${
                    idx > 0 ? 'sm:border-l sm:border-line' : ''
                  } ${idx % 2 === 1 ? 'border-l border-line sm:border-l' : ''} ${
                    idx === t.hero.ribbon.length - 1 ? 'col-span-2 sm:col-span-1' : ''
                  }`}
                >
                  <div className="font-mono text-[10px] tracking-widest text-subtle">{cell.label}</div>
                  <div className={`tabular mt-1 font-mono text-lg font-semibold ${valueTone}`}>{cell.value}</div>
                  <div className="mt-0.5 text-xs text-muted">{cell.sub}</div>
                </div>
              )
            })}
          </div>
        </div>
      </div>
    </section>
  )
}
