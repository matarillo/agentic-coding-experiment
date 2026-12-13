import { useEffect, useMemo, useRef, useState } from 'react'
import {
  counts,
  exclusionLabel,
  incomplete,
  needsFill,
  month,
  normalize,
  service,
  type Entry,
  type Props,
} from '../../model'
import './home.css'

type Capture = (url: string) => Promise<void>
type Period = [string, string] | null

function CaptureForm({ capture }: { capture: Capture }) {
  const [url, setUrl] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  return (
    <form
      className="panel h-capture"
      onSubmit={async (event) => {
        event.preventDefault()
        if (busy) return
        setBusy(true)
        setError('')
        try {
          await capture(url.trim())
          setUrl('')
        } catch (e) {
          setError(e instanceof Error ? e.message : '保存できませんでした')
        } finally {
          setBusy(false)
        }
      }}
    >
      <label htmlFor="capture-url">出会った曲の URL</label>
      <div>
        <input
          id="capture-url"
          type="url"
          required
          value={url}
          disabled={busy}
          placeholder="https://www.youtube.com/watch?v=…"
          onChange={(e) => setUrl(e.target.value)}
        />
        <button className="primary" disabled={busy}>
          {busy ? (
            '保存中…'
          ) : (
            <>
              記録する <kbd>Enter</kbd>
            </>
          )}
        </button>
      </div>
      {error && <p role="alert">{error}</p>}
    </form>
  )
}

function label(ym: string) {
  return ym.slice(0, 4) + '年' + Number(ym.slice(5)) + '月'
}

function Timeline({
  records,
  period,
  select,
  explore,
}: {
  records: Entry[]
  period: Period
  select: (range: Period) => void
  explore: () => void
}) {
  const now = new Date()
  const [year, setYear] = useState(now.getFullYear())
  const anchor = useRef('')
  const totals = useMemo(() => new Map(counts(records.map((r) => month(r.created_at)))), [records])
  const months = Array.from({ length: 12 }, (_, i) => year + '-' + String(i + 1).padStart(2, '0'))
  const maximum = Math.max(1, ...months.map((m) => totals.get(m) || 0))
  function jump(offset: number) {
    const date = new Date(now.getFullYear(), now.getMonth() - offset, 1)
    const m = month(date.toISOString())
    setYear(date.getFullYear())
    select([m, m])
  }
  return (
    <section>
      <div className="h-between">
        <h2>期間</h2>
        <div>
          <button aria-label="前の年" onClick={() => setYear(year - 1)}>
            ‹
          </button>{' '}
          {year}{' '}
          <button aria-label="次の年" disabled={year >= now.getFullYear()} onClick={() => setYear(year + 1)}>
            ›
          </button>
        </div>
      </div>
      <div
        className="h-bars"
        onPointerMove={(e) => {
          if (!anchor.current || !e.buttons) return
          const box = e.currentTarget.getBoundingClientRect()
          const m = months[Math.max(0, Math.min(11, Math.floor(((e.clientX - box.left) * 12) / box.width)))]
          select(m < anchor.current ? [m, anchor.current] : [anchor.current, m])
        }}
        onLostPointerCapture={() => {
          anchor.current = ''
        }}
      >
        {months.map((m, i) => {
          const n = totals.get(m) || 0
          const active = !!period && m >= period[0] && m <= period[1]
          const description = label(m) + ' ' + n + '件'
          return (
            <button
              key={m}
              title={description}
              aria-label={description}
              aria-pressed={active}
              onPointerDown={(e) => {
                if (e.button !== 0) return
                e.currentTarget.setPointerCapture(e.pointerId)
                anchor.current = m
                select([m, m])
              }}
              onClick={(e) => {
                if (!e.detail) select([m, m])
              }}
            >
              <span
                data-current={!period && m === month(now.toISOString())}
                style={{ height: 4 + (64 * n) / maximum }}
              />
              {i + 1}
            </button>
          )
        })}
      </div>
      {period && <p className="muted">ドラッグで範囲を変更</p>}
      <div className="h-pills">
        <button onClick={() => jump(0)}>今月</button>
        <button onClick={() => jump(1)}>先月</button>
        <button onClick={() => jump(12)}>1年前の今頃</button>
        <button onClick={explore}>年表で見る…</button>
      </div>
    </section>
  )
}

function matches(r: Entry, term: string) {
  return !term || [r.title, r.artist, r.memo].some((s) => normalize(s).includes(term))
}

function highlight(text: string, term: string) {
  if (!term) return text
  const at = normalize(text).indexOf(term)
  if (at < 0 || normalize(text.slice(at, at + term.length)) !== term) return text
  return (
    <>
      {text.slice(0, at)}
      <mark>{text.slice(at, at + term.length)}</mark>
      {text.slice(at + term.length)}
    </>
  )
}

function Search({
  records,
  add,
  search,
}: {
  records: Entry[]
  add: (tag: string) => void
  search: (term: string) => void
}) {
  const input = useRef<HTMLInputElement>(null)
  const [draft, setDraft] = useState('')
  const [show, setShow] = useState(false)
  const [index, setIndex] = useState(-1)
  const term = normalize(draft)
  const visible = show && !!term
  const options = term
    ? counts(records.flatMap((r) => r.tags))
        .filter(([t]) => t.includes(term))
        .slice(0, 6)
    : []
  const last = options.length
  useEffect(() => {
    function shortcut(e: KeyboardEvent) {
      if (
        e.key !== '/' ||
        e.ctrlKey ||
        e.metaKey ||
        e.altKey ||
        e.isComposing ||
        (e.target instanceof HTMLElement && e.target.closest('input,textarea,select,[contenteditable]')) ||
        !input.current?.getClientRects().length
      )
        return
      e.preventDefault()
      input.current.focus()
    }
    window.addEventListener('keydown', shortcut)
    return () => window.removeEventListener('keydown', shortcut)
  }, [])
  function choose(i: number) {
    if (options[i]) add(options[i][0])
    else search(term)
    setDraft('')
    setShow(false)
    setIndex(-1)
  }
  return (
    <div
      role="search"
      className="h-search"
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) setShow(false)
      }}
    >
      <label htmlFor="q">記録を探す</label>
      <svg viewBox="0 0 20 20" stroke="currentColor" fill="none" strokeWidth="1.8" aria-hidden="true">
        <circle cx="8.5" cy="8.5" r="6" />
        <path d="m13 13 4.5 4.5" />
      </svg>
      <input
        ref={input}
        id="q"
        type="search"
        autoComplete="off"
        value={draft}
        role="combobox"
        aria-expanded={visible}
        aria-autocomplete="list"
        aria-controls={visible ? 'h-choices' : undefined}
        aria-activedescendant={visible && index >= 0 ? 'h-choice-' + index : undefined}
        placeholder="曲名・アーティスト・メモ・タグ"
        onFocus={() => setShow(true)}
        onChange={(e) => {
          setDraft(e.target.value)
          setIndex(-1)
          setShow(true)
        }}
        onKeyDown={(e) => {
          if (e.nativeEvent.isComposing || !term) return
          if (e.key === 'Escape') {
            e.preventDefault()
            setShow(false)
            setIndex(-1)
          }
          if (e.key === 'Enter') {
            e.preventDefault()
            choose(index)
          }
          if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault()
            setShow(true)
            setIndex(e.key === 'ArrowDown' ? (index + 1) % (last + 1) : index <= 0 ? last : index - 1)
          }
        }}
      />
      <kbd>/</kbd>
      {visible && (
        <div
          className="panel h-options"
          role="listbox"
          id="h-choices"
          aria-label="検索候補"
          onMouseDown={(e) => e.preventDefault()}
        >
          {!!last && <h2>タグで絞り込む</h2>}
          {options.map(([t, n], i) => (
            <button
              key={t}
              className="h-between"
              data-active={index === i}
              role="option"
              aria-selected={index === i}
              id={'h-choice-' + i}
              tabIndex={-1}
              onClick={() => choose(i)}
            >
              <span>{highlight(t, term)}</span>
              <small>{n} 件</small>
            </button>
          ))}
          <h2>キーワードで探す</h2>
          <button
            className="h-between"
            data-active={index === last}
            onClick={() => choose(last)}
            role="option"
            aria-selected={index === last}
            id={'h-choice-' + last}
            tabIndex={-1}
          >
            <span>「{draft}」を曲名・アーティスト・メモから探す</span>
            <small>{records.filter((r) => matches(r, term)).length} 件</small>
          </button>
          <small className="muted">↑↓ 選ぶ　Enter 決定　Esc 閉じる</small>
        </div>
      )}
    </div>
  )
}

function Alternatives({
  records,
  term,
  add,
  search,
}: {
  records: Entry[]
  term: string
  add: (tag: string) => void
  search: (term: string) => void
}) {
  const kana = term.replace(/[ぁ-ゖァ-ヶ]/g, (c) =>
    String.fromCharCode(c.charCodeAt(0) + (c < 'ァ' ? 96 : -96)),
  )
  const hits = kana !== term ? records.filter((r) => matches(r, kana)).length : 0
  const english: Record<string, string> = {
    ジャズ: 'jazz',
    ロック: 'rock',
    ポップ: 'pop',
    ヒップホップ: 'hip-hop',
  }
  const tags = counts(records.flatMap((r) => r.tags)).filter(
    ([t]) => t.includes(term) || t.includes(kana) || t === english[term] || t === english[kana],
  )
  return (
    <div className="panel">
      <strong>{term && '「' + term + '」に一致する'}記録はありません</strong>
      {term && <p>ひらがなとカタカナ・英字は別の文字として扱われます。</p>}
      {(hits > 0 || tags.length > 0) && <p>こちらで探してみますか？</p>}
      <div className="h-pills">
        {tags.map(([t, n]) => (
          <button
            key={t}
            onClick={() => {
              search('')
              add(t)
            }}
          >
            タグ「{t}」 {n} 件
          </button>
        ))}
        {!!hits && (
          <button onClick={() => search(kana)}>
            「{kana}」で探す {hits} 件
          </button>
        )}
      </div>
    </div>
  )
}

export default function Home({
  records,
  open,
  navigate,
  capture,
  initialTag,
}: Props & {
  capture: Capture
  initialTag?: string
}) {
  const [period, select] = useState<Period>(null)
  const [tags, setTags] = useState<string[]>(initialTag ? [initialTag] : [])
  const [term, search] = useState('')
  const [oldest, setOldest] = useState(false)
  const [allTags, expand] = useState(false)
  const filtered = !!(period || tags.length || term)
  const pending = records.filter(needsFill).length
  function add(tag: string) {
    if (!tags.includes(tag)) setTags([...tags, tag])
  }
  function remove(tag: string) {
    setTags(tags.filter((t) => t !== tag))
  }
  const scoped = records.filter((r) => {
    const date = month(r.created_at)
    return (!period || (date >= period[0] && date <= period[1])) && tags.every((t) => r.tags.includes(t))
  })
  const results = scoped
    .filter((r) => matches(r, term))
    .sort((a, b) => (oldest ? 1 : -1) * (Date.parse(a.created_at) - Date.parse(b.created_at) || a.id - b.id))
  const tagCounts = counts(results.flatMap((r) => r.tags))
  const artists = counts(results.map((r) => r.artist).filter(Boolean))
  const groups = new Map<string, Entry[]>()
  for (const record of results) {
    const key = month(record.created_at)
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key)!.push(record)
  }
  return (
    <div className="h-home">
      <CaptureForm capture={capture} />
      <div className="h-layout">
        <aside aria-label="絞り込み">
          <Timeline records={records} period={period} select={select} explore={() => navigate('period')} />
          <section>
            <h2>{filtered ? 'この結果のタグ' : 'よく使うタグ'}</h2>
            <div className="h-pills h-tags">
              {tagCounts.slice(0, allTags ? undefined : 6).map(([t, n]) => (
                <button
                  key={t}
                  aria-pressed={tags.includes(t)}
                  onClick={() => (tags.includes(t) ? remove(t) : add(t))}
                >
                  {t} <small>{n}</small>
                </button>
              ))}
            </div>
            {tagCounts.length > 6 && (
              <button className="link" onClick={() => expand(!allTags)}>
                {allTags ? '折りたたむ' : 'すべてのタグ（' + tagCounts.length + '）'}
              </button>
            )}
            {filtered && <p className="muted">複数選ぶと「すべてを含む」記録に絞り込みます</p>}
            {!tagCounts.length && <small className="muted">タグなし</small>}
          </section>
          <section>
            <h2>{filtered ? 'この結果のアーティスト' : 'よく出会うアーティスト'}</h2>
            {artists.slice(0, 5).map(([a, n]) => (
              <button key={a} className="h-between" onClick={() => navigate('artist', a)}>
                <span>{a}</span>
                <small>{n}</small>
              </button>
            ))}
            <button className="link" onClick={() => navigate('artist')}>
              すべてのアーティスト（{new Set(records.map((r) => r.artist).filter(Boolean)).size}）
            </button>
          </section>
          {!!pending && (
            <section className="h-pending">
              <strong>未補完の記録 {pending} 件</strong>
              <p>曲名とアーティストを URL からまとめて取得できます。</p>
              <button className="link" onClick={() => navigate('fill')}>
                まとめて補完する
              </button>
            </section>
          )}
        </aside>
        <section aria-label="記録一覧">
          <Search records={scoped} add={add} search={search} />
          {filtered && (
            <div className="h-pills h-filters">
              条件
              {tags.map((t) => (
                <button key={t} onClick={() => remove(t)}>
                  タグ　{t} ×
                </button>
              ))}
              {period && (
                <button onClick={() => select(null)}>
                  期間　{label(period[0])}
                  {period[0] !== period[1] && '〜' + label(period[1])} ×
                </button>
              )}
              {term && <button onClick={() => search('')}>キーワード　{term} ×</button>}
              <button
                className="link"
                onClick={() => {
                  select(null)
                  setTags([])
                  search('')
                }}
              >
                すべて解除
              </button>
            </div>
          )}
          <div className="h-between h-order">
            <strong aria-live="polite">
              {results.length} 件{filtered ? '見つかりました' : 'の記録'}
            </strong>
            <div>
              並び順　
              <button aria-pressed={!oldest} onClick={() => setOldest(false)}>
                新しい順
              </button>
              <button aria-pressed={oldest} onClick={() => setOldest(true)}>
                古い順
              </button>
            </div>
          </div>
          {!records.length ? (
            <p className="panel">出会った曲の URL を貼り付けて、最初の記録を残しましょう。</p>
          ) : (
            !results.length && <Alternatives records={scoped} term={term} add={add} search={search} />
          )}
          {[...groups].map(([key, rows]) => (
            <section key={key}>
              <h2>{label(key)}</h2>
              <ul className="h-list">
                {rows.map((r) => {
                  const d = new Date(r.created_at)
                  return (
                    <li key={r.id}>
                      <time dateTime={r.created_at}>
                        {d.getMonth() + 1}/{d.getDate()}
                        <br />
                        <small className="muted">
                          {'日月火水木金土'[d.getDay()]}
                          {d.toDateString() === new Date().toDateString() && '・今日'}
                        </small>
                      </time>
                      <div>
                        <button className="h-title" onClick={() => open(r)}>
                          {r.title ? highlight(r.title, term) : r.url}
                        </button>
                        {incomplete(r) && (
                          <button
                            className="h-incomplete"
                            title={exclusionLabel(r)}
                            onClick={() => (exclusionLabel(r) ? open(r) : navigate('fill'))}
                          >
                            {exclusionLabel(r) ? '補完対象外' : '未補完'}
                          </button>
                        )}
                        {r.artist && (
                          <button className="h-artist" onClick={() => navigate('artist', r.artist)}>
                            {highlight(r.artist, term)}
                          </button>
                        )}
                        {r.memo && <p>{highlight(r.memo, term)}</p>}
                        <div className="h-pills h-tags">
                          {r.tags.map((t) => (
                            <button
                              key={t}
                              aria-pressed={tags.includes(t)}
                              onClick={() => (tags.includes(t) ? remove(t) : add(t))}
                            >
                              {t}
                            </button>
                          ))}
                        </div>
                      </div>
                      <a href={r.url} target="_blank" rel="noreferrer">
                        ▷　{service(r.url)} で開く
                      </a>
                    </li>
                  )
                })}
              </ul>
            </section>
          ))}
        </section>
      </div>
    </div>
  )
}
