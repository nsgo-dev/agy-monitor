import { DICTS, HTML_LANG, LANGS, LANG_PATH, OG_LOCALE, RELEASES_URL, REPO_URL, SITE_URL, type Lang } from './i18n'

export function pageHead(lang: Lang) {
  const t = DICTS[lang].meta
  const url = SITE_URL + LANG_PATH[lang]
  const image = `${SITE_URL}/og.png`
  const structuredData = {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'WebSite',
        '@id': `${SITE_URL}/#website`,
        url: SITE_URL,
        name: 'Antigravity Monitor',
        description: t.description,
        inLanguage: HTML_LANG[lang],
      },
      {
        '@type': 'SoftwareApplication',
        '@id': `${SITE_URL}/#software`,
        name: 'Antigravity Monitor',
        applicationCategory: 'DeveloperApplication',
        operatingSystem: 'macOS, Windows, Linux',
        description: t.description,
        url,
        image,
        downloadUrl: RELEASES_URL,
        softwareHelp: REPO_URL,
        license: 'https://opensource.org/license/mit/',
        isAccessibleForFree: true,
      },
    ],
  }
  return {
    meta: [
      { title: t.title },
      { name: 'description', content: t.description },
      { name: 'keywords', content: 'Antigravity, multi-agent, telemetry, developer tools, Go, NSGo, desktop monitor' },
      { name: 'author', content: 'NSGo' },
      { name: 'application-name', content: 'Antigravity Monitor' },
      { name: 'robots', content: 'index, follow, max-image-preview:large' },
      { name: 'referrer', content: 'strict-origin-when-cross-origin' },
      { name: 'color-scheme', content: 'dark light' },
      { property: 'og:type', content: 'website' },
      { property: 'og:site_name', content: 'Antigravity Monitor' },
      { property: 'og:title', content: t.title },
      { property: 'og:description', content: t.description },
      { property: 'og:url', content: url },
      { property: 'og:locale', content: OG_LOCALE[lang] },
      ...LANGS.filter((option) => option !== lang).map((option) => ({
        property: 'og:locale:alternate',
        content: OG_LOCALE[option],
      })),
      { property: 'og:image', content: image },
      { property: 'og:image:width', content: '1200' },
      { property: 'og:image:height', content: '630' },
      { property: 'og:image:type', content: 'image/png' },
      { property: 'og:image:secure_url', content: image },
      { property: 'og:image:alt', content: t.ogImageAlt },
      { name: 'twitter:card', content: 'summary_large_image' },
      { name: 'twitter:title', content: t.title },
      { name: 'twitter:description', content: t.description },
      { name: 'twitter:image', content: image },
      { name: 'twitter:image:alt', content: t.ogImageAlt },
    ],
    links: [
      { rel: 'canonical', href: url },
      ...LANGS.map((option) => ({ rel: 'alternate', hrefLang: HTML_LANG[option], href: SITE_URL + LANG_PATH[option] })),
      { rel: 'alternate', hrefLang: 'x-default', href: SITE_URL + LANG_PATH.en },
    ],
    scripts: [{ type: 'application/ld+json', children: JSON.stringify(structuredData) }],
  }
}
