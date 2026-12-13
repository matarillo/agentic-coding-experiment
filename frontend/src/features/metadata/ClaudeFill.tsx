import { useCallback, useEffect, useState, type Ref } from 'react'
import { request, type Entry, type Metadata, type Props } from '../../model'
import './claude-fill.css'

// Files exchanged with Claude Code; see backend/internal/claudefill.
const directory = 'data/claude-fill/'

interface Pair {
  title: string
  artist: string
}
interface Row {
  id: number
  status: Status
  url: string
  sourceTitle: string
  reasons: string[] | null
  before: Pair
  after: Pair
  current: Pair
  note: string
  line: number
}
export interface Preview {
  batch: string
  requested: number
  result: boolean
  unchanged: number
  counts: Partial<Record<Status, number>>
  rows?: Row[]
}
type Status = keyof typeof statuses
type Tone = 'info' | 'warn' | 'danger' | undefined

const statuses = {
  ready: ['反映可能', 'info'],
  manual: ['手動確認', 'warn'],
  invalid: ['形式エラー', 'danger'],
  conflict: ['競合', undefined],
  done: ['反映済み', undefined],
  missing: ['削除済み', undefined],
} satisfies Record<string, [string, Tone]>
const reasons: Record<string, string> = {
  not_song: '曲以外の動画？',
  cover: 'カバー・演奏動画',
  multi: '複数曲・公演',
  split: '区切りが曖昧',
  reversed: '曲名と名義の逆転？',
  label: '名義に説明・作品名',
  noise: '曲名に注記',
  channel: '名義がチャンネル名のみ',
}
const order = Object.keys(statuses) as Status[]
const message = (error: unknown) => (error instanceof Error ? error.message : '処理できませんでした。')

/** Names a batch after the local time it started, as the CLI does. */
export function fillBatch(d: Date) {
  const two = (n: number) => String(n).padStart(2, '0')
  return (
    d.getFullYear() +
    two(d.getMonth() + 1) +
    two(d.getDate()) +
    '-' +
    two(d.getHours()) +
    two(d.getMinutes()) +
    two(d.getSeconds())
  )
}
export const requestPath = (batch: string) => directory + batch + '-request.csv'
const started = (batch: string) =>
  batch.replace(/^(\d{4})(\d{2})(\d{2})-(\d{2})(\d{2})\d{2}$/, (_, y, m, d, h, min) =>
    [y, +m, +d].join('/') + ' ' + h + ':' + min,
  )

/**
 * Lists a record whose guess looked doubtful in the batch's request file.
 * Fields the user entered before the lookup are locked so Claude Code keeps them.
 */
export function queue(batch: string, before: Entry, info: Metadata, saved: Entry) {
  const item = {
    id: saved.id,
    url: saved.url,
    sourceTitle: info.sourceTitle,
    channel: info.channel,
    title: saved.title,
    artist: saved.artist,
    locked: (['title', 'artist'] as const).filter((key) => before[key].trim()),
    reasons: info.review ?? [],
  }
  return request<{ path: string }>('claude-fill/' + batch + '/requests', 'POST', [item])
}

/** Records still waiting on the operator: unjudged requests, proposals and lines to fix. */
export const workload = (p: Preview) =>
  p.result ? (p.counts.ready ?? 0) + (p.counts.manual ?? 0) + (p.counts.invalid ?? 0) : p.requested

/** Loads the batch summaries again whenever version changes. */
export function useBatches(version: number) {
  const [list, setList] = useState<Preview[]>([])
  const [error, setError] = useState('')
  const load = useCallback(async () => {
    try {
      setList(await request<Preview[]>('claude-fill'))
      setError('')
    } catch (e) {
      setError(message(e))
    }
  }, [])
  useEffect(() => {
    void load()
  }, [load, version])
  return { list, error, load }
}

function Pill({ status }: { status: Status }) {
  const [label, tone] = statuses[status]
  return (
    <span className="pill" data-tone={tone}>
      {label}
    </span>
  )
}

function Change({ row }: { row: Row }) {
  const keys = ['title', 'artist'] as const
  return keys.map((key, i) => (
    <span key={key}>
      {i > 0 && ' ／ '}
      {row.after[key] !== row.before[key] ? <ins>{row.after[key]}</ins> : row.after[key]}
    </span>
  ))
}

type ClaudeFillProps = Pick<Props, 'records' | 'open' | 'reload'> & {
  batches: ReturnType<typeof useBatches>
  disabled: boolean
  sectionRef: Ref<HTMLElement>
}

export function ClaudeFill({ records, open, reload, batches, disabled, sectionRef }: ClaudeFillProps) {
  const [detail, setDetail] = useState<Preview>()
  const [selected, setSelected] = useState(new Set<number>())
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState<{ batch: string; text: string; alert?: boolean }>()

  async function show(batch: string) {
    setNotice(undefined)
    if (detail?.batch === batch) {
      setDetail(undefined)
      return
    }
    try {
      const preview = await request<Preview>('claude-fill/' + batch)
      setDetail(preview)
      setSelected(new Set(preview.rows?.filter((r) => r.status === 'ready').map((r) => r.id)))
    } catch (e) {
      setNotice({ batch, text: message(e), alert: true })
    }
  }

  async function apply(batch: string) {
    setBusy(true)
    try {
      const result = await request<{ applied: number; preview: Preview }>(
        'claude-fill/' + batch + '/apply',
        'POST',
        { ids: [...selected] },
      )
      setDetail(result.preview)
      setSelected(new Set())
      setNotice({
        batch,
        text:
          result.applied +
          ' 件を反映しました。' +
          (result.applied < selected.size ? '反映前に記録が変更された行は残しています。' : ''),
      })
      await reload()
      await batches.load()
    } catch (e) {
      setNotice({ batch, text: message(e), alert: true })
    } finally {
      setBusy(false)
    }
  }

  async function copy(batch: string) {
    try {
      await navigator.clipboard.writeText('/claude-fill ' + requestPath(batch))
      setNotice({ batch, text: 'コピーしました。Claude Code に貼り付けて実行してください。' })
    } catch {
      setNotice({ batch, text: 'コピーできませんでした。コマンドを選択してコピーしてください。', alert: true })
    }
  }

  // Batches with nothing left to do stay in the folder but leave the screen.
  const shown = batches.list.filter((p) => workload(p) || p.batch === detail?.batch)
  if (!shown.length && !batches.error) return null
  const total = shown.reduce((n, p) => n + workload(p), 0)
  const rows = [...(detail?.rows ?? [])].sort((a, b) => order.indexOf(a.status) - order.indexOf(b.status))
  return (
    <section className="ed-sub cf" ref={sectionRef} tabIndex={-1} aria-labelledby="cf-heading">
      <h2 id="cf-heading">
        Claude Code で確認　<small>{total} 件</small>
      </h2>
      <p className="muted">
        推定に自信がない記録を Claude Code に判定させ、結果を確認してから反映します。依頼と結果のファイルは{' '}
        {directory} にあります。
      </p>
      {batches.error && <p role="alert">{batches.error}</p>}
      {shown.map((p) => {
        const opened = detail?.batch === p.batch
        const note = notice?.batch === p.batch && notice
        return (
          <article key={p.batch} className="panel cf-batch" aria-label={started(p.batch) + ' の依頼'}>
            <header className="cf-head">
              <div>
                <strong>{started(p.batch)} の依頼</strong>
                <small className="cf-id">{p.batch}</small>
              </div>
              <div className="cf-counts">
                <span className="pill">依頼 {p.requested} 件</span>
                {p.result ? (
                  <>
                    {order
                      .filter((s) => p.counts[s])
                      .map((s) => (
                        <span key={s} className="pill" data-tone={statuses[s][1]}>
                          {statuses[s][0]} {p.counts[s]} 件
                        </span>
                      ))}
                    <span className="pill">変更不要 {p.unchanged} 件</span>
                  </>
                ) : (
                  <span className="pill" data-tone="warn">
                    判定待ち
                  </span>
                )}
              </div>
              {p.result && (
                <button onClick={() => show(p.batch)} aria-expanded={opened}>
                  {opened ? '閉じる' : '内容を確認'}
                </button>
              )}
            </header>
            {!p.result && (
              <div className="cf-command">
                <p className="muted">リポジトリで Claude Code を起動し、次のコマンドを実行してください。</p>
                <div className="ed-tools">
                  <code>/claude-fill {requestPath(p.batch)}</code>
                  <button onClick={() => copy(p.batch)}>コマンドをコピー</button>
                </div>
              </div>
            )}
            {opened && !rows.length && <p className="cf-command">Claude Code はすべて変更不要と判定しました。</p>}
            {opened && !!rows.length && (
              <div className="ed-table">
                <table>
                  <thead>
                    <tr>
                      <th scope="col">反映</th>
                      <th scope="col">取得元の動画タイトル</th>
                      <th scope="col">曲名 ／ アーティスト</th>
                      <th scope="col">状態</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((row) => {
                      const entry = records.find((r) => r.id === row.id)
                      return (
                        <tr key={row.line} data-status={row.status}>
                          <td>
                            {row.status === 'ready' && (
                              <input
                                type="checkbox"
                                aria-label={row.sourceTitle + ' の提案を反映する'}
                                checked={selected.has(row.id)}
                                onChange={(e) => {
                                  const next = new Set(selected)
                                  if (e.target.checked) next.add(row.id)
                                  else next.delete(row.id)
                                  setSelected(next)
                                }}
                              />
                            )}
                          </td>
                          <td>
                            <a href={row.url} target="_blank" rel="noreferrer" title={row.url}>
                              {row.sourceTitle || row.url || 'id ' + row.id}
                            </a>
                            <small>{(row.reasons ?? []).map((r) => reasons[r] ?? r).join('・')}</small>
                          </td>
                          <td>
                            <dl className="cf-pair">
                              <dt>現在</dt>
                              <dd>
                                {row.current.title} ／ {row.current.artist}
                              </dd>
                              {row.status !== 'manual' && row.status !== 'missing' && (
                                <>
                                  <dt>提案</dt>
                                  <dd>
                                    <Change row={row} />
                                  </dd>
                                </>
                              )}
                            </dl>
                          </td>
                          <td>
                            <div className="ed-state">
                              <Pill status={row.status} />
                              {row.status === 'invalid' && <small>{row.line} 行目</small>}
                              {row.note && <small>{row.note}</small>}
                              {row.status === 'manual' && entry && (
                                <button className="link" onClick={() => open(entry)}>
                                  詳細を編集
                                </button>
                              )}
                            </div>
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            )}
            {(note || (opened && !!detail.counts.ready)) && (
              <footer className="cf-foot">
                {note && <p role={note.alert ? 'alert' : 'status'}>{note.text}</p>}
                {opened && !!detail.counts.ready && (
                  <>
                    <small>依頼時から曲名・アーティスト・URL が変わっていない記録だけを反映します。</small>
                    <button className="primary" disabled={busy || disabled || !selected.size} onClick={() => apply(p.batch)}>
                      {busy ? '反映中…' : '選択した ' + selected.size + ' 件を反映'}
                    </button>
                  </>
                )}
              </footer>
            )}
          </article>
        )
      })}
    </section>
  )
}
