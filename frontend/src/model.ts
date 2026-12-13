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
  videoForbidden: boolean
  videoUnplayable: boolean
  tags: string[]
}
export type Page = 'home' | 'period' | 'artist' | 'fill' | 'import'
export interface Props {
  records: Entry[]
  open: (e: Entry) => void
  navigate: (page: Page, value?: string) => void
  save: (e: Entry) => Promise<Entry>
  reload: () => Promise<void>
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

// A list parameter on a video URL supplies context, not a separate playlist link.
export function youtubeCollection(raw: string): 'channel' | 'playlist' | undefined {
  try {
    const url = new URL(raw)
    if (!['youtube.com', 'www.youtube.com', 'm.youtube.com', 'music.youtube.com'].includes(url.hostname))
      return
    const path = decodeURIComponent(url.pathname)
    if (
      url.searchParams.get('list')?.trim() &&
      (/^\/playlist\/?$/.test(path) || (path === '/watch' && !url.searchParams.get('v')?.trim()))
    ) {
      return 'playlist'
    }
    if (
      /^\/(?:@[^/]+|(?:channel|user|c)\/[^/]+)(?:\/(?:featured|videos|shorts|streams|playlists|community|posts|channels|about|search|podcasts|releases|store|live))?\/?$/.test(
        path,
      )
    )
      return 'channel'
  } catch {
    return
  }
}

export const exclusionLabels = {
  videoForbidden: 'アクセス拒否（403）',
  videoMissing: '動画が見つかりません',
  videoUnplayable: '再生不可',
  channel: 'チャンネル',
  playlist: '再生リスト',
}
export type Exclusion = keyof typeof exclusionLabels
export const clearedExclusion = { videoMissing: false, videoForbidden: false, videoUnplayable: false }
export function exclusionReason(e: Entry): Exclusion | undefined {
  if (e.videoUnplayable) return 'videoUnplayable'
  if (e.videoForbidden) return 'videoForbidden'
  if (e.videoMissing) return 'videoMissing'
  if (incomplete(e)) return youtubeCollection(e.url)
}
export function exclusionLabel(e: Entry) {
  const reason = exclusionReason(e)
  return reason ? exclusionLabels[reason] : ''
}
export const needsFill = (e: Entry) => !exclusionLabel(e) && incomplete(e)
export class UnavailableVideo extends Error {
  readonly reason: keyof typeof clearedExclusion
  constructor(message: string, reason: keyof typeof clearedExclusion) {
    super(message)
    this.reason = reason
  }
}

export async function request<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const response = await fetch('/api/' + path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  if (path === 'metadata' && !response.ok) {
    const status = response.headers.get('X-YouTube-Status')
    const message = (await response.text()).trim() || '通信に失敗しました'
    if (response.status === 410) throw new UnavailableVideo(message, 'videoMissing')
    if (response.status === 403 && status === '403') throw new UnavailableVideo(message, 'videoForbidden')
    if (response.status === 422 && status === 'UNPLAYABLE')
      throw new UnavailableVideo(message, 'videoUnplayable')
    throw new Error(message)
  }
  if (!response.ok) throw new Error((await response.text()).trim() || '通信に失敗しました')
  return response.json()
}
export interface Metadata extends Pick<Entry, 'title' | 'artist' | 'sourceTitle'> {
  channel: string
  /** Reasons to doubt the guessed song and artist; see backend/internal/metadata/review.go. */
  review?: string[]
}
export function canLookup(url: string) {
  if (service(url) === 'YouTube') return !youtubeCollection(url)
  try {
    const u = new URL(url)
    return (
      ['https:', 'http:'].includes(u.protocol) &&
      u.hostname === 'open.spotify.com' &&
      /^\/(?:intl-[a-z]{2}\/)?track\/[a-zA-Z0-9]{22}\/?$/.test(u.pathname)
    )
  } catch {
    return false
  }
}
export async function lookup(url: string) {
  const collection = youtubeCollection(url)
  if (collection) throw new Error(exclusionLabels[collection] + 'の URL からは動画情報を取得できません。')
  if (!canLookup(url)) throw new Error(service(url) + ' のこの URL は自動取得に未対応です')
  return request<Metadata>('metadata', 'POST', { url })
}
/** The fields of a lookup result that are stored in a record. */
export const guessed = ({ title, artist, sourceTitle }: Metadata) => ({ title, artist, sourceTitle })
