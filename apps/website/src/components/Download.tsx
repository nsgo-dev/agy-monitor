import { useState } from 'react'
import { RELEASES_URL, type Dict } from '../i18n'
import { useLatestRelease } from '../release'
import { AppleIcon, ArrowUpRightIcon, CheckIcon, CopyIcon, DownloadIcon, TerminalIcon, WindowsIcon } from './icons'

const SOURCE_CMD = `git clone https://github.com/nsgo-dev/agy-monitor.git
cd agy-monitor/apps/monitor
go tool nsgo dev`

export function Download({ t }: { t: Dict }) {
  const { data: release } = useLatestRelease()
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(SOURCE_CMD)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1800)
    } catch {
      setCopied(false)
    }
  }

  const cards = [
    {
      key: 'mac',
      icon: AppleIcon,
      meta: t.download.platforms.mac,
      asset: release?.macAsset ?? null,
      primary: true,
    },
    {
      key: 'win',
      icon: WindowsIcon,
      meta: t.download.platforms.win,
      asset: release?.winAsset ?? null,
      primary: false,
    },
    {
      key: 'linux',
      icon: TerminalIcon,
      meta: t.download.platforms.linux,
      asset: release?.linuxAsset ?? null,
      primary: false,
    },
  ]

  return (
    <section id="download" className="border-b border-line bg-surface py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <p className="font-mono text-xs tracking-widest text-cyan">{t.download.eyebrow}</p>
            <h2 className="mt-2.5 text-2xl font-semibold tracking-tight text-ink sm:text-4xl">
              {t.download.title}
            </h2>
            <p className="mt-3 max-w-2xl text-sm leading-relaxed text-muted sm:text-base">{t.download.sub}</p>
          </div>
          <a
            href={release?.pageUrl ?? RELEASES_URL}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1.5 border border-line-strong bg-bg px-3 py-1.5 font-mono text-xs text-muted transition hover:border-cyan/60 hover:text-cyan"
          >
            <span>{release ? `${t.download.latestLabel} ${release.version}` : t.download.openReleases}</span>
            <ArrowUpRightIcon className="size-3.5" />
          </a>
        </div>

        {/* 3-Platform Download Grid */}
        <div className="mt-10 grid grid-cols-1 border border-line bg-bg md:grid-cols-3">
          {cards.map((card, idx) => {
            const Icon = card.icon
            const href = card.asset?.url ?? release?.pageUrl ?? RELEASES_URL
            return (
              <div
                key={card.key}
                className={`flex min-w-0 flex-col justify-between p-6 ${
                  idx > 0 ? 'border-t border-line md:border-l md:border-t-0' : ''
                }`}
              >
                <div>
                  <div className="flex items-center justify-between">
                    <span className="inline-flex size-9 items-center justify-center border border-line bg-surface text-cyan">
                      <Icon className="size-4" />
                    </span>
                    <span className="font-mono text-[11px] text-subtle">
                      {release?.version ?? t.download.fallbackBadge}
                    </span>
                  </div>
                  <h3 className="mt-4 text-lg font-semibold text-ink">{card.meta.name}</h3>
                  <p className="mt-1 font-mono text-xs text-muted">{card.meta.arch}</p>
                  <p className="mt-0.5 font-mono text-[11px] text-subtle">
                    {card.asset?.name ?? card.meta.format}
                  </p>
                </div>

                <a
                  href={href}
                  target="_blank"
                  rel="noreferrer"
                  className={`mt-6 inline-flex w-full items-center justify-center gap-2 px-4 py-2.5 font-mono text-xs font-medium transition ${
                    card.primary
                      ? 'bg-cyan text-bg hover:brightness-110'
                      : 'border border-line-strong bg-surface text-ink hover:border-cyan/60 hover:text-cyan'
                  }`}
                >
                  <DownloadIcon className="size-3.5" />
                  <span>{card.meta.cta}</span>
                </a>
              </div>
            )
          })}
        </div>

        {/* Build from Source Block */}
        <div className="mt-6 border border-line bg-bg">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line bg-surface-2 px-5 py-3">
            <div>
              <h3 className="text-sm font-medium text-ink">{t.download.sourceTitle}</h3>
              <p className="text-xs text-muted">{t.download.sourceSub}</p>
            </div>
            <button
              type="button"
              onClick={handleCopy}
              className="inline-flex items-center gap-1.5 border border-line-strong bg-bg px-3 py-1.5 font-mono text-xs text-muted transition hover:border-cyan/60 hover:text-cyan"
            >
              {copied ? <CheckIcon className="size-3.5 text-emerald" /> : <CopyIcon className="size-3.5" />}
              <span>{copied ? t.download.copiedLabel : t.download.copyLabel}</span>
            </button>
          </div>
          <pre className="overflow-x-auto px-5 py-4 font-mono text-xs leading-relaxed text-ink-2">
            <code>{SOURCE_CMD}</code>
          </pre>
        </div>
      </div>
    </section>
  )
}
