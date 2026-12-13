import { useRef, useState } from 'react'
import { counts, month, normalize, service, type Entry, type Props } from '../../model'
import './browse.css'

const pad = (n: number) => String(n).padStart(2, '0')
const day = (r: Entry) => month(r.created_at) + '-' + pad(new Date(r.created_at).getDate())
const weekdays = '日月火水木金土'
const topTags = (rows: Entry[]) => counts(rows.flatMap((r) => r.tags)).slice(0, 3)
const artists = (rows: Entry[]) => counts(rows.map((r) => r.artist).filter(Boolean))

function Rows({ records, open, navigate, visits }: Props & { visits?: Map<number, number> }) {
  return (
    <ul className="browse-rows">
      {records.map((r) => {
        const visit = visits?.get(r.id) ?? 1
        return (
          <li key={r.id}>
            <time dateTime={r.created_at}>
              {visits ? day(r) : day(r).slice(5).replace('-', '/')}
              <small>{weekdays[new Date(r.created_at).getDay()]}</small>
            </time>
            <div className="browse-item">
              <div className="browse-line">
                <button className="link browse-title" onClick={() => open(r)}>
                  {r.title || r.url}
                </button>
                {!visits && r.artist && (
                  <button className="link" onClick={() => navigate('artist', r.artist)}>
                    {r.artist}
                  </button>
                )}
                {visit > 1 && <span className="browse-visit">{visit} 回目</span>}
                {r.importKey && <span className="browse-pill">Facebook から取り込み</span>}
              </div>
              {r.memo && <p>{r.memo}</p>}
              {!visits && (
                <div className="browse-line">
                  {r.tags.map((t) => (
                    <button className="browse-pill" key={t} onClick={() => navigate('home', t)}>
                      {t}
                    </button>
                  ))}
                </div>
              )}
            </div>
            <a href={r.url} target="_blank" rel="noreferrer">
              ▷ {service(r.url)} で開く
            </a>
          </li>
        )
      })}
    </ul>
  )
}

export function Artist({ initial, ...props }: Props & { initial: string }) {
  const [query, setQuery] = useState('')
  const [selected, select] = useState(initial)
  const [byName, sortByName] = useState(false)
  const all = artists(props.records)
  const names = all.filter(([name]) => normalize(name).includes(normalize(query)))
  if (byName) names.sort(([a], [b]) => a.localeCompare(b, 'ja'))
  const active = names.find(([name]) => name === selected)?.[0] ?? names[0]?.[0]
  const rows = props.records.filter((r) => r.artist === active)

  // Estimate repeat encounters within one artist, using the URL for untitled entries.
  const songs = new Map<string, number>()
  const visits = new Map<number, number>()
  for (const row of [...rows].reverse()) {
    const key = normalize(row.title) || row.url
    const n = (songs.get(key) ?? 0) + 1
    songs.set(key, n)
    visits.set(row.id, n)
  }
  return (
    <div className="browse">
      <button className="link" onClick={() => props.navigate('home')}>
        ‹ 記録一覧
      </button>
      <div className="browse-columns">
        <aside className="panel">
          <h2>
            アーティスト <small>{all.length}</small>
          </h2>
          <label>
            名前で絞り込む
            <input
              type="search"
              placeholder="例: 椎名"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </label>
          <div role="group" aria-label="並び順">
            <button aria-pressed={!byName} onClick={() => sortByName(false)}>
              件数順
            </button>
            <button aria-pressed={byName} onClick={() => sortByName(true)}>
              名前順
            </button>
          </div>
          <div className="browse-names">
            {names.map(([name, n]) => (
              <button key={name} aria-pressed={name === active} onClick={() => select(name)}>
                {name} <span>{n}</span>
              </button>
            ))}
          </div>
        </aside>
        <div className="browse-artist">
          {!rows.length ? (
            <p>
              {all.length ? '一致するアーティストはいません。' : 'アーティスト名が入った記録がありません。'}
            </p>
          ) : (
            <>
              <div className="panel">
                <div className="browse-line">
                  <div>
                    <h1>{active}</h1>
                    {rows.length} 件の記録・{songs.size} 曲
                  </div>
                  <a
                    href={'https://www.youtube.com/results?search_query=' + encodeURIComponent(active)}
                    target="_blank"
                    rel="noreferrer"
                  >
                    ↗ YouTube で他の曲を探す
                  </a>
                </div>
                <div className="browse-line browse-facts">
                  <span>最初の出会い {day(rows[rows.length - 1])}</span>
                  <span>最近 {day(rows[0])}</span>
                  <span>
                    よく付けたタグ{' '}
                    {topTags(rows)
                      .map(([tag]) => tag)
                      .join('・') || 'なし'}
                  </span>
                </div>
              </div>
              <Rows {...props} records={rows} visits={visits} />
            </>
          )}
        </div>
      </div>
    </div>
  )
}

const colors = ['#f1efea', '#dce3f9', '#afbef0', '#7189e2', '#2446c8']
const months = Array.from({ length: 12 }, (_, i) => i + 1)

function range(a: string, b = a) {
  const [start, end] = [a, b].sort()
  const [y, m] = end.split('-').map(Number)
  return { from: start + '-01', to: end + '-' + new Date(y, m, 0).getDate() }
}

export function Period(props: Props) {
  const now = new Date()
  const year = now.getFullYear()
  const relative = (delta: number) => month(new Date(year, now.getMonth() + delta, 1).toISOString())
  const [{ from, to }, setDates] = useState(() => range(relative(0)))
  const [expanded, expand] = useState(false)
  const drag = useRef('')
  const totals = new Map(counts(props.records.map((r) => month(r.created_at))))
  const years = [year, year - 1, ...Array.from(totals.keys(), (m) => Number(m.slice(0, 4)))]
  const last = Math.max(...years)
  const calendar = Array.from({ length: last - Math.min(...years) + 1 }, (_, i) => last - i)
  const valid = from && to && from <= to
  const rows = valid ? props.records.filter((r) => from <= day(r) && day(r) <= to) : []
  const groups = new Map<string, Entry[]>()
  for (const row of expanded ? rows : rows.slice(0, 5)) {
    const m = month(row.created_at)
    if (!groups.has(m)) groups.set(m, [])
    groups.get(m)!.push(row)
  }
  function choose(dates: ReturnType<typeof range>) {
    setDates(dates)
    expand(false)
  }
  return (
    <div className="browse">
      <div>
        <button className="link" onClick={() => props.navigate('home')}>
          ‹ 記録一覧
        </button>
        <h1>期間で振り返る</h1>
        <span className="muted">
          マスをクリックすると月を選択。ドラッグすると複数の月をまとめて選べます。
        </span>
      </div>
      <section className="panel browse-calendar" aria-label="年表">
        <div className="browse-line">
          <div className="browse-line">
            <button onClick={() => choose(range(relative(0)))}>今月</button>
            <button onClick={() => choose(range(relative(-1)))}>先月</button>
            <button onClick={() => choose(range(relative(-12)))}>1年前の今頃</button>
            <button onClick={() => choose(range(year - 1 + '-01', year - 1 + '-12'))}>去年</button>
          </div>
          <div className="browse-line">
            <label>
              開始 <input type="date" value={from} onChange={(e) => choose({ from: e.target.value, to })} />
            </label>
            <label>
              終了 <input type="date" value={to} onChange={(e) => choose({ from, to: e.target.value })} />
            </label>
          </div>
        </div>
        <div className="browse-scroll">
          <div className="browse-year">
            <span />
            {months.map((m) => (
              <span key={m}>{m}月</span>
            ))}
          </div>
          {calendar.map((y) => (
            <div key={y} className="browse-year">
              <span>{y}</span>
              {months.map((m) => {
                const key = y + '-' + pad(m)
                const n = totals.get(key) ?? 0
                const shade = n === 0 ? 0 : n <= 3 ? 1 : n <= 7 ? 2 : n <= 11 ? 3 : 4
                return (
                  <button
                    key={key}
                    data-month={key}
                    aria-label={y + '年' + m + '月 ' + n + '件'}
                    style={{ background: colors[shade], color: shade === 4 ? 'white' : '#1a1a1e' }}
                    aria-pressed={!!valid && from.slice(0, 7) <= key && key <= to.slice(0, 7)}
                    onClick={(e) => {
                      if (!e.detail) choose(range(key))
                    }}
                    onPointerDown={(e) => {
                      if (e.button !== 0 || !e.isPrimary) return
                      e.currentTarget.setPointerCapture(e.pointerId)
                      drag.current = key
                      choose(range(key))
                    }}
                    onPointerMove={(e) => {
                      if (!drag.current || !e.currentTarget.hasPointerCapture(e.pointerId)) return
                      const target = document
                        .elementFromPoint(e.clientX, e.clientY)
                        ?.getAttribute('data-month')
                      if (target) choose(range(drag.current, target))
                    }}
                    onLostPointerCapture={() => {
                      drag.current = ''
                    }}
                  >
                    {n}
                  </button>
                )
              })}
            </div>
          ))}
        </div>
        <div className="browse-line muted">
          少ない
          {colors.map((background) => (
            <i key={background} style={{ background }} />
          ))}
          多い　数字は記録の件数です。
        </div>
      </section>
      {!valid ? (
        <p role="alert">開始日と終了日を日付順に指定してください。</p>
      ) : (
        <>
          <div className="browse-summary" aria-live="polite">
            <div className="panel">
              {from} 〜 {to}
              <strong>{rows.length} 件の出会い</strong>
            </div>
            <div className="panel">
              よく出会ったアーティスト
              <div className="browse-line">
                {artists(rows)
                  .slice(0, 2)
                  .map(([name, n]) => (
                    <button key={name} className="link" onClick={() => props.navigate('artist', name)}>
                      {name} {n}
                    </button>
                  ))}
              </div>
            </div>
            <div className="panel">
              多かったタグ
              <div className="browse-line">
                {topTags(rows).map(([tag, n]) => (
                  <button key={tag} className="browse-pill" onClick={() => props.navigate('home', tag)}>
                    {tag} {n}
                  </button>
                ))}
              </div>
            </div>
          </div>
          {[...groups].map(([key, entries]) => (
            <div key={key}>
              <h2>
                {key.slice(0, 4)}年{Number(key.slice(5))}月
              </h2>
              <Rows {...props} records={entries} />
            </div>
          ))}
          {!expanded && rows.length > 5 && (
            <button onClick={() => expand(true)}>残り {rows.length - 5} 件を表示</button>
          )}
        </>
      )}
    </div>
  )
}
