export interface Entry {
  id: number
  url: string
  title: string
  artist: string
  memo: string
  created_at: string
  updated_at: string
  sourceTitle: string
  importKey: string
  videoMissing: boolean
  tags: string[]
}
export type Page = 'home' | 'period' | 'artist' | 'fill' | 'import'
export interface Props {
  records: Entry[]
  open: (e: Entry) => void
  navigate: (page: Page, value?: string) => void
  save: (e: Entry) => Promise<Entry>
}
export const normalize = (s: string) => s.trim().normalize('NFKC').toLowerCase()
export function month(date: string) {
  const d = new Date(date)
  return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0')
}
export function counts(values: string[]) {
  const map = new Map<string, number>()
  for (const v of values) if (v) map.set(v, (map.get(v) ?? 0) + 1)
  return [...map].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0], 'ja'))
}
export function service(url: string) {
  try {
    const host = new URL(url).hostname.replace(/^www\./, '')
    for (const [domain, name] of Object.entries({
      'youtube.com': 'YouTube',
      'youtube-nocookie.com': 'YouTube',
      'youtu.be': 'YouTube',
      'spotify.com': 'Spotify',
      'music.apple.com': 'Apple Music',
      'soundcloud.com': 'SoundCloud',
      'bandcamp.com': 'Bandcamp',
    }))
      if (host === domain || host.endsWith('.' + domain)) return name
    return host
  } catch {
    return 'リンク'
  }
}
export const incomplete = (e: Entry) => !e.title.trim() || !e.artist.trim()
export const needsFill = (e: Entry) => !e.videoMissing && incomplete(e)
export class MissingVideo extends Error {}

export async function request<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const response = await fetch('/api/' + path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  if (path === 'metadata' && response.status === 410) throw new MissingVideo((await response.text()).trim())
  if (!response.ok) throw new Error((await response.text()).trim() || '通信に失敗しました')
  return response.json()
}
export async function lookup(url: string) {
  if (service(url) !== 'YouTube') throw new Error(service(url) + ' は自動取得に未対応です')
  return request<Pick<Entry, 'title' | 'artist' | 'sourceTitle'>>('metadata', 'POST', { url })
}
