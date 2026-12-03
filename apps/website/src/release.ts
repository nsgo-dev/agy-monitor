import { queryOptions, useQuery } from '@tanstack/react-query'

const LATEST_RELEASE_API = 'https://api.github.com/repos/nsgo-dev/agy-monitor/releases/latest'

interface GitHubAsset {
  name: string
  browser_download_url: string
}

interface GitHubRelease {
  tag_name: string
  html_url: string
  assets: GitHubAsset[]
}

export interface ReleaseAsset {
  name: string
  url: string
}

export interface LatestRelease {
  version: string
  pageUrl: string
  macAsset: ReleaseAsset | null
  winAsset: ReleaseAsset | null
  linuxAsset: ReleaseAsset | null
}

function pickMacAsset(assets: GitHubAsset[]): ReleaseAsset | null {
  const mac = assets.filter((a) => !/windows|win64|linux|\.exe$|\.msi$|\.deb$|\.rpm$|\.appimage$|\.sha256$/i.test(a.name))
  const found =
    mac.find((a) => /arm64\.dmg$/i.test(a.name)) ??
    mac.find((a) => /\.dmg$/i.test(a.name)) ??
    mac.find((a) => /\.zip$/i.test(a.name) && /mac|darwin|arm64/i.test(a.name))
  return found ? { name: found.name, url: found.browser_download_url } : null
}

function pickWinAsset(assets: GitHubAsset[]): ReleaseAsset | null {
  const win = assets.filter((a) => !/\.sha256$/i.test(a.name))
  const found =
    win.find((a) => /windows-x64-setup\.exe$/i.test(a.name)) ??
    win.find((a) => /windows|win/i.test(a.name) && /\.(exe|msi|zip)$/i.test(a.name)) ??
    win.find((a) => /\.(exe|msi)$/i.test(a.name))
  return found ? { name: found.name, url: found.browser_download_url } : null
}

function pickLinuxAsset(assets: GitHubAsset[]): ReleaseAsset | null {
  const lin = assets.filter((a) => !/\.(sha256|zsync)$/i.test(a.name))
  const found =
    lin.find((a) => /linux-x64\.appimage$/i.test(a.name)) ??
    lin.find((a) => /\.appimage$/i.test(a.name)) ??
    lin.find((a) => /linux-x64\.deb$/i.test(a.name)) ??
    lin.find((a) => /\.deb$/i.test(a.name)) ??
    lin.find((a) => /linux/i.test(a.name) && /\.(tar\.gz|pkg\.tar\.gz|rpm)$/i.test(a.name))
  return found ? { name: found.name, url: found.browser_download_url } : null
}

// GitHub answers 404 while the repository has no release yet; treat as a normal empty state.
async function fetchLatestRelease(): Promise<LatestRelease | null> {
  const res = await fetch(LATEST_RELEASE_API, { headers: { Accept: 'application/vnd.github+json' } })
  if (res.status === 404) return null
  if (!res.ok) throw new Error(`GitHub releases: ${res.status}`)
  const release = (await res.json()) as GitHubRelease
  return {
    version: release.tag_name,
    pageUrl: release.html_url,
    macAsset: pickMacAsset(release.assets),
    winAsset: pickWinAsset(release.assets),
    linuxAsset: pickLinuxAsset(release.assets),
  }
}

export const latestReleaseQuery = queryOptions({
  queryKey: ['github', 'agy-monitor', 'latest-release'],
  queryFn: fetchLatestRelease,
  staleTime: 10 * 60 * 1000,
  retry: 1,
})

// Runs in the browser; prerendered HTML displays the Releases fallback until resolved.
export function useLatestRelease() {
  return useQuery(latestReleaseQuery)
}
