import { useEffect, useRef, useState } from 'react'
import {
  counts,
  canLookup,
  incomplete,
  lookup,
  exclusionLabel,
  exclusionReason,
  youtubeCollection,
  exclusionLabels,
  clearedExclusion,
  guessed,
  type Exclusion,
  UnavailableVideo,
  needsFill,
  normalize,
  service,
  type Entry,
  type Props,
} from '../../model'
import { ClaudeFill, fillBatch, queue, requestPath, useBatches, workload } from '../metadata/ClaudeFill'
import './edit.css'

type DetailProps = Props & {
  entry: Entry
  fresh: boolean
  back: () => void
  remove: (entry: Entry) => Promise<void>
}

const fields = { title: '曲名', artist: 'アーティスト' } as const
const keys = Object.keys(fields) as (keyof typeof fields)[]
const date = (iso: string) => new Date(iso).toLocaleDateString('ja-JP')
const message = (error: unknown) => (error instanceof Error ? error.message : '処理できませんでした。')

function Share({ entry, close }: { entry: Entry; close: () => void }) {
  const [extra, setExtra] = useState(false)
  const [error, setError] = useState('')
  const post = [
    '今日出会った曲。' + entry.artist + (entry.title && '「' + entry.title + '」'),
    entry.url,
    extra && entry.memo,
    extra && entry.tags.map((tag) => '#' + tag).join(' '),
  ]
    .filter(Boolean)
    .join('\n')
  const href = 'https://www.facebook.com/sharer/sharer.php?u=' + encodeURIComponent(entry.url)
  async function copy() {
    try {
      await navigator.clipboard.writeText(post)
      window.open(href, '_blank', 'noopener,noreferrer')
      setError('コピーしました。投稿画面が開かない場合は下のリンクを使ってください。')
    } catch {
      setError('コピーできませんでした。投稿文を選択して手動でコピーしてください。')
    }
  }
  return (
    <>
      <h2>Facebook に投稿</h2>
      <p>投稿文をコピーして、Facebook の投稿画面を開きます。貼り付けて投稿してください。</p>
      <label>
        投稿文
        <textarea rows={5} readOnly value={post} onFocus={(e) => e.target.select()} />
      </label>
      <label>
        <input type="checkbox" checked={extra} onChange={(e) => setExtra(e.target.checked)} />{' '}
        メモとタグを投稿文に入れる
      </label>
      {error && (
        <p role="status">
          {error}
          <br />
          <a href={href} target="_blank" rel="noreferrer">
            Facebook を開く
          </a>
        </p>
      )}
      <div className="ed-actions">
        <button onClick={close}>閉じる</button>
        <button className="primary" onClick={copy}>
          コピーして開く ↗
        </button>
      </div>
      <small>投稿してもしなくても、記録はすでに保存されています。</small>
    </>
  )
}

export function Detail({ entry, fresh, records, open, save, back, remove }: DetailProps) {
  const [saved, setSaved] = useState(entry)
  const [draft, setDraft] = useState(entry)
  const [tag, setTag] = useState('')
  const [index, setIndex] = useState(-1)
  const [focus, setFocus] = useState(false)
  const [busy, setBusy] = useState(fresh)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [dialog, setDialog] = useState<'back' | 'delete' | 'share' | null>(null)
  const modal = useRef<HTMLDialogElement>(null)
  const [auto, setAuto] = useState<Awaited<ReturnType<typeof lookup>>>()
  const [initial] = useState({ entry, save })
  const collection = youtubeCollection(draft.url)

  useEffect(() => {
    if (!fresh) return
    if (youtubeCollection(initial.entry.url)) {
      setBusy(false)
      return
    }
    let cancelled = false
    async function acquire() {
      try {
        const info = await lookup(initial.entry.url)
        if (cancelled) return
        const result = await initial.save({ ...initial.entry, ...guessed(info) })
        if (cancelled) return
        setSaved(result)
        setDraft(result)
        setAuto(info)
        setNotice(service(initial.entry.url) + ' から取得した内容も保存しました。違っていたら、そのまま書き直してください。')
      } catch (e) {
        if (!cancelled) setNotice(message(e) + ' 手入力で補完できます。')
      } finally {
        if (!cancelled) setBusy(false)
      }
    }
    void acquire()
    return () => {
      cancelled = true
    }
  }, [fresh, initial])

  const query = normalize(tag.trim())
  const tags = (value: string) =>
    Array.from(
      new Set([
        ...draft.tags,
        ...value
          .split(/[,、，]/)
          .map((t) => normalize(t.trim()))
          .filter(Boolean),
      ]),
    )
  const edited = { ...draft, tags: tags(tag) }
  const dirty = JSON.stringify(edited) !== JSON.stringify(saved)
  const duplicate = records.find((r) => r.id !== saved.id && r.url === draft.url)
  const valid = /^https?:\/\//i.test(draft.url.trim()) && URL.canParse(draft.url)
  const suggestions =
    focus && query
      ? counts(records.flatMap((r) => r.tags))
          .filter(([name]) => name.includes(query) && !draft.tags.includes(name))
          .slice(0, 6)
      : []
  if (focus && query && !draft.tags.includes(query) && !suggestions.some(([name]) => name === query))
    suggestions.push([query, 0])

  useEffect(() => {
    if (!dirty) return
    function warn(event: BeforeUnloadEvent) {
      event.preventDefault()
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [dirty])

  useEffect(() => {
    if (dialog) {
      modal.current?.showModal()
      if (dialog === 'back') modal.current?.querySelector<HTMLButtonElement>('.primary')?.focus()
    }
  }, [dialog])

  function add(value: string) {
    setDraft({ ...draft, tags: tags(value) })
    setTag('')
    setIndex(-1)
  }

  async function run(action: () => Promise<void>) {
    setError('')
    setBusy(true)
    try {
      await action()
    } catch (e) {
      setDialog(null)
      setError(message(e))
    } finally {
      setBusy(false)
    }
  }

  async function persist() {
    const result = await save(edited)
    setTag('')
    setDraft(result)
    setSaved(result)
    setNotice('変更を保存しました。')
  }

  return (
    <div className="ed">
      <div className="ed-row">
        <button disabled={busy} onClick={() => (dirty ? setDialog('back') : back())}>
          ‹ 戻る
        </button>
        <strong>記録の詳細</strong>
        {dirty && (
          <>
            <small>未保存の変更あり</small>
            <button
              className="link"
              disabled={busy}
              onClick={() => {
                setDraft(saved)
                setTag('')
                setError('')
                setNotice('')
                setAuto(undefined)
              }}
            >
              変更を取り消す
            </button>
          </>
        )}
      </div>
      {(fresh || notice || busy) && (
        <div role="status" className="ed-status">
          {fresh && <strong>URL を保存しました。 </strong>}
          {busy ? '処理中…' : notice}
        </div>
      )}
      {collection ? (
        <p className="ed-status">
          <strong>{exclusionLabels[collection]}のリンクです</strong>
          <br />
          自動補完には個別の動画 URL
          が必要です。このまま曲名とアーティストを手入力することもできます。
        </p>
      ) : (
        exclusionLabel(draft) && (
          <p className="ed-status">
            <strong>補完対象外　{exclusionLabel(draft)}</strong>
            <br />
            URL を修正するか、再取得に成功して保存すると対象外の設定が解除されます。
          </p>
        )
      )}
      {duplicate && (
        <div className="ed-row">
          この URL は {date(duplicate.created_at)} にも記録しています
          <button className="link" disabled={busy || dirty} onClick={() => open(duplicate)}>
            その記録を見る
          </button>
        </div>
      )}
      {error && <div role="alert">{error}</div>}
      <fieldset className="panel" disabled={busy}>
        <div>
          <label htmlFor="ed-url">URL</label>
          <div className="ed-row">
            <input
              id="ed-url"
              type="url"
              value={draft.url}
              onChange={(e) => setDraft({ ...draft, url: e.target.value, sourceTitle: '' })}
            />
            {valid && (
              <a target="_blank" rel="noreferrer" href={draft.url}>
                ↗ 開く
              </a>
            )}
          </div>
          {!valid && <small role="alert">http または https の URL を入力してください。</small>}
        </div>
        <div className="ed-row">
          {keys.map((key) => (
            <div key={key}>
              <label htmlFor={'ed-' + key}>{fields[key]}</label>
              {draft.sourceTitle && auto?.[key] === draft[key] && (
                <small className="ed-badge">自動取得</small>
              )}
              <input
                id={'ed-' + key}
                value={draft[key]}
                onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
              />
            </div>
          ))}
        </div>
        {!collection && (
          <small>
            {draft.sourceTitle && '取得元のタイトル：' + draft.sourceTitle}
            <button
              className="link"
              disabled={!valid}
              onClick={() =>
                run(async () => {
                  const info = await lookup(draft.url)
                  setDraft({ ...draft, ...guessed(info), ...clearedExclusion })
                  setAuto(info)
                  setNotice('取得結果を反映しました。内容を確認して保存してください。')
                })
              }
            >
              {draft.sourceTitle ? 'もう一度取得' : 'URL から取得'}
            </button>
          </small>
        )}
        <label>
          ひとことメモ
          <textarea
            rows={3}
            placeholder="どこで出会った？ どこが良かった？"
            value={draft.memo}
            onChange={(e) => setDraft({ ...draft, memo: e.target.value })}
          />
        </label>
        <div>
          <label htmlFor="ed-tag">タグ</label>
          <div className="ed-tags">
            {draft.tags.map((t) => (
              <button
                key={t}
                aria-label={'タグ「' + t + '」を外す'}
                onClick={() => setDraft({ ...draft, tags: draft.tags.filter((v) => v !== t) })}
              >
                {t} ×
              </button>
            ))}
            <input
              id="ed-tag"
              value={tag}
              onFocus={() => setFocus(true)}
              onBlur={() => setFocus(false)}
              onChange={(e) => {
                setTag(e.target.value)
                setIndex(-1)
                setFocus(true)
              }}
              onKeyDown={(e) => {
                if (e.nativeEvent.isComposing) return
                if (e.key === 'Escape') {
                  setFocus(false)
                  setIndex(-1)
                }
                if (['Enter', ',', '、', '，'].includes(e.key)) {
                  e.preventDefault()
                  add(e.key === 'Enter' ? (suggestions[index]?.[0] ?? tag) : tag)
                }
                if (suggestions.length && ['ArrowDown', 'ArrowUp'].includes(e.key)) {
                  e.preventDefault()
                  setIndex(
                    (Math.max(index, e.key === 'ArrowDown' ? -1 : 0) +
                      (e.key === 'ArrowDown' ? 1 : -1) +
                      suggestions.length) %
                      suggestions.length,
                  )
                }
              }}
            />
          </div>
          {suggestions.map(([name, n], i) => (
            <button
              key={name}
              className="ed-option"
              aria-pressed={i === index}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => add(name)}
            >
              {n ? name : '＋「' + name + '」を新しいタグとして追加'}
              {n > 0 && <small>{n} 件で使用</small>}
            </button>
          ))}
          <small>Enter かカンマで追加。英字は小文字・全角英数字は半角にそろえて保存します。</small>
        </div>
        {dirty && (
          <button className="primary" disabled={!valid} onClick={() => run(persist)}>
            変更を保存
          </button>
        )}
      </fieldset>
      <div className="panel ed-row">
        <div>
          <strong>共有</strong>
          <br />
          <small>この曲を SNS にも投稿できます（任意）</small>
        </div>
        <button
          disabled={busy || !valid}
          onClick={() =>
            run(async () => {
              if (dirty) await persist()
              setDialog('share')
            })
          }
        >
          {dirty && '保存して '}Facebook に投稿…
        </button>
      </div>
      <div className="ed-row">
        <small>
          記録日時 {new Date(saved.created_at).toLocaleString('ja-JP')}
          {saved.updated_at !== saved.created_at &&
            '　最終更新 ' + new Date(saved.updated_at).toLocaleString('ja-JP')}
        </small>
        <button className="link ed-danger" disabled={busy} onClick={() => setDialog('delete')}>
          この記録を削除
        </button>
      </div>
      {dialog && (
        <dialog ref={modal} onCancel={(e) => (busy ? e.preventDefault() : setDialog(null))}>
          {dialog === 'share' ? (
            <Share entry={saved} close={() => setDialog(null)} />
          ) : dialog === 'back' ? (
            <>
              <h2>変更を保存して戻りますか？</h2>
              <p>保存すると一覧に反映されます。</p>
              {!valid && <p role="alert">URL を修正してください。</p>}
              <div className="ed-actions">
                <button disabled={busy} onClick={() => setDialog(null)}>
                  編集を続ける
                </button>
                <button
                  className="primary"
                  autoFocus
                  disabled={busy || !valid}
                  onClick={() =>
                    run(async () => {
                      await persist()
                      back()
                    })
                  }
                >
                  保存して戻る
                </button>
              </div>
            </>
          ) : (
            <>
              <h2>この記録を削除しますか？</h2>
              <strong>{saved.title || saved.url}</strong>
              <p>
                {saved.artist}　{date(saved.created_at)} に記録
              </p>
              <p>削除した記録は元に戻せません。</p>
              <div className="ed-actions">
                <button disabled={busy} onClick={() => setDialog(null)}>
                  キャンセル
                </button>
                <button className="ed-delete" disabled={busy} onClick={() => run(() => remove(saved))}>
                  削除する
                </button>
              </div>
            </>
          )}
        </dialog>
      )}
    </div>
  )
}

type Action = 'fill' | 'check'

const tones: Record<string, 'info' | 'warn' | undefined> = {
  取得済み: 'info',
  取得可能: 'info',
  保存済み: 'info',
  手入力が必要: 'warn',
  未補完: 'warn',
  手入力のみ: undefined,
  '確認中…': undefined,
  '保存中…': undefined,
}

/** Shows a row's state as a pill, with failure details and notes underneath. */
function State({ text, note }: { text: string; note?: string }) {
  const known = text in tones
  const failed = text.startsWith('保存失敗')
  return (
    <div className="ed-state">
      <span className="pill" data-tone={known ? tones[text] : 'danger'}>
        {known ? text : failed ? '保存失敗' : '取得失敗'}
      </span>
      {!known && <small role="alert">{failed ? text.replace(/^保存失敗\s*/, '') : text}</small>}
      {note && <small>{note}</small>}
    </div>
  )
}

export function Fill({ records, save, open, reload }: Props) {
  const [batch, setBatch] = useState<Action | null>(null)
  const [summary, setSummary] = useState('')
  const [status, setStatus] = useState<Record<number, string>>({})
  const [drafts, setDrafts] = useState<Record<number, Entry>>({})
  const [restoring, setRestoring] = useState<number>()
  const [limit, setLimit] = useState(50)
  const [missingLimit, setMissingLimit] = useState(50)
  const [filter, setFilter] = useState<'all' | Exclusion>('all')
  const [requested, setRequested] = useState(0)
  const [notes, setNotes] = useState<Record<number, string>>({})
  const batches = useBatches(requested)
  const missingSection = useRef<HTMLElement>(null)
  const claudeSection = useRef<HTMLElement>(null)
  const writes = useRef(new Map<number, Promise<string>>())
  const active = useRef(true)
  const stop = useRef(false)
  useEffect(() => {
    active.current = true
    return () => {
      active.current = false
    }
  }, [])
  const pending = records.filter(needsFill)
  const excluded = records.filter((e) => exclusionReason(e))
  const filters = {
    all: 'すべて',
    videoForbidden: 'アクセス拒否',
    videoMissing: '見つからない動画',
    videoUnplayable: '再生不可',
    channel: 'チャンネル',
    playlist: '再生リスト',
  }
  const filtered = filter === 'all' ? excluded : excluded.filter((e) => exclusionReason(e) === filter)
  const rows = records.filter(
    (e) => !exclusionLabel(e) && (incomplete(e) || status[e.id] === '取得済み' || drafts[e.id]),
  )
  const busy = !!batch || restoring !== undefined
  const blocked = busy || !!Object.keys(drafts).length
  const targets = pending.filter((e) => canLookup(e.url))
  const spotifyCount = targets.filter((e) => service(e.url) === 'Spotify').length
  const claudeWork = batches.list.reduce((n, p) => n + workload(p), 0)
  function report(id: number, text: string) {
    setStatus((prev) => ({ ...prev, [id]: text }))
  }
  function jump(section: HTMLElement | null) {
    section?.focus({ preventScroll: true })
    section?.scrollIntoView()
  }

  async function restore(e: Entry) {
    setRestoring(e.id)
    try {
      await save({ ...e, ...clearedExclusion })
      report(e.id, '')
      setSummary(incomplete(e) ? '1 件を補完待ちに戻しました。' : '対象外の設定を解除しました。')
    } catch (error) {
      report(e.id, '保存失敗　' + message(error))
    } finally {
      setRestoring(undefined)
    }
  }

  async function acquire(action: Action) {
    stop.current = false
    setBatch(action)
    setStatus({})
    setNotes({})
    const checking = action === 'check'
    const claude = fillBatch(new Date())
    let success = 0,
      moved = 0,
      done = 0,
      queued = 0
    const unavailable = new Map<string, UnavailableVideo>()
    for (const e of targets) {
      if (!active.current || stop.current) break
      setSummary((checking ? '確認中' : '取得中') + '　' + (done + 1) + ' / ' + targets.length + ' 件')
      report(e.id, '確認中…')
      try {
        const info =
          unavailable.get(e.url) ??
          (await lookup(e.url).catch((error) => {
            if (!(error instanceof UnavailableVideo)) throw error
            unavailable.set(e.url, error)
            return error
          }))
        if (!active.current) return
        if (info instanceof UnavailableVideo) {
          await save({ ...e, ...clearedExclusion, [info.reason]: true })
          report(e.id, '')
          moved++
        } else if (checking) {
          report(e.id, '取得可能')
          success++
        } else {
          const result = await save({
            ...e,
            ...guessed(info),
            title: e.title.trim() ? e.title : info.title,
            artist: e.artist.trim() ? e.artist : info.artist,
          })
          if (incomplete(result)) report(e.id, '手入力が必要')
          else {
            report(e.id, '取得済み')
            success++
            // The guess is saved either way; Claude Code only proposes corrections.
            if (info.review?.length) {
              const note = await queue(claude, e, info, result).then(
                () => 'Claude Code の確認候補',
                (error) => '確認候補に書き出せません　' + message(error),
              )
              if (note.startsWith('Claude')) queued++
              setNotes((prev) => ({ ...prev, [e.id]: note }))
            }
          }
        }
      } catch (error) {
        report(e.id, message(error))
      }
      done++
    }
    if (!active.current) return
    setSummary(
      (done < targets.length ? '中断しました。' : '') +
        done +
        ' 件を処理　' +
        (checking ? '取得可能 ' : '取得済み ') +
        success +
        ' 件　今回の移動 ' +
        moved +
        ' 件　要確認 ' +
        (done - success - moved) +
        ' 件' +
        (queued
          ? '　推定に自信がない ' + queued + ' 件を ' + requestPath(claude) + ' に書き出しました'
          : ''),
    )
    if (queued) setRequested((n) => n + 1)
    setBatch(null)
  }

  function commit(draft: Entry, lastSaved: string) {
    const id = draft.id
    report(id, '保存中…')
    // Serialize blurs for this row, leaving the next field editable during a write.
    const previous = writes.current.get(id) ?? Promise.resolve(lastSaved)
    const write = previous.then(async (version) => {
      try {
        const saved = await save({ ...draft, updated_at: version })
        setDrafts((prev) => {
          if (prev[id] !== draft) return prev
          const next = { ...prev }
          delete next[id]
          return next
        })
        if (writes.current.get(id) === write) report(id, '保存済み')
        return saved.updated_at
      } catch (error) {
        report(id, '保存失敗　' + message(error))
        return version
      } finally {
        if (writes.current.get(id) === write) writes.current.delete(id)
      }
    })
    writes.current.set(id, write)
  }

  return (
    <section className="ed-fill">
      <header className="ed-head">
        <div>
          <h1>
            補完待ち <small>{pending.length} 件</small>
          </h1>
          <p className="muted">曲名かアーティストが空の記録です。YouTube の動画と Spotify の楽曲は URL から自動で取得できます。</p>
        </div>
        <nav className="ed-jump" aria-label="この画面の下の一覧">
          {!!claudeWork && (
            <button className="link" onClick={() => jump(claudeSection.current)}>
              Claude Code で確認 {claudeWork} 件 ↓
            </button>
          )}
          {!!excluded.length && (
            <button className="link" onClick={() => jump(missingSection.current)}>
              補完対象外 {excluded.length} 件 ↓
            </button>
          )}
        </nav>
      </header>
      <div className="ed-tools">
        <button className="primary" disabled={blocked || !targets.length} onClick={() => acquire('fill')}>
          まとめて取得
        </button>
        <button disabled={blocked || !targets.length} onClick={() => acquire('check')}>
          取得できるか確認
        </button>
        {!batch && <small>対象　YouTube {targets.length - spotifyCount} 件・Spotify {spotifyCount} 件</small>}
        {batch && (
          <button
            onClick={() => {
              stop.current = true
              setSummary('現在の1件が終わったら停止します。')
            }}
          >
            停止
          </button>
        )}
      </div>
      <p className="muted">
        {'「まとめて取得」は空欄だけを埋め、推定に自信がない記録は Claude Code の確認候補にも加えます。' +
          '「取得できるか確認」は曲名とアーティストを変えません。' +
          'アクセス拒否・見つからない・再生不可の動画は補完対象外に移します。'}
      </p>
      {summary && (
        <p role="status" className="ed-status">
          {summary}
        </p>
      )}
      {!rows.length ? (
        <p className="ed-note">補完待ちの記録はありません。</p>
      ) : (
        <div className="ed-table">
          <table>
            <thead>
              <tr>
                <th scope="col">記録日</th>
                <th scope="col">URL</th>
                <th scope="col">曲名</th>
                <th scope="col">アーティスト</th>
                <th scope="col">状態</th>
              </tr>
            </thead>
            <tbody>
              {rows.slice(0, limit).map((e) => {
                const row = drafts[e.id] ?? e
                return (
                  <tr key={e.id}>
                    <td className="ed-date">{date(e.created_at)}</td>
                    <td>
                      <a href={e.url} title={e.url} target="_blank" rel="noreferrer">
                        {e.url.replace(/^https?:\/\/(www\.)?/, '')}
                      </a>
                    </td>
                    {keys.map((k) => (
                      <td key={k}>
                        <input
                          disabled={busy}
                          aria-label={fields[k]}
                          value={row[k]}
                          onChange={(event) =>
                            setDrafts({ ...drafts, [e.id]: { ...row, [k]: event.target.value } })
                          }
                          onBlur={() => {
                            if (drafts[e.id]) commit(row, e.updated_at)
                          }}
                          onKeyDown={(event) => {
                            if (!event.nativeEvent.isComposing && event.key === 'Enter')
                              event.currentTarget.blur()
                          }}
                        />
                      </td>
                    ))}
                    <td>
                      <State
                        text={status[e.id] || (canLookup(e.url) ? '未補完' : '手入力のみ')}
                        note={notes[e.id]}
                      />
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      {rows.length > limit && (
        <button onClick={() => setLimit(limit + 50)}>さらに表示（残り {rows.length - limit} 件）</button>
      )}
      {!!rows.length && (
        <p className="muted ed-note">
          表の中で直接書き直せます。入力欄から離れると保存され、曲名とアーティストがそろうと次回の補完対象から外れます。
        </p>
      )}
      <ClaudeFill
        records={records}
        open={open}
        reload={reload}
        batches={batches}
        disabled={blocked}
        sectionRef={claudeSection}
      />
      {!!excluded.length && (
        <section
          className="ed-sub ed-missing"
          ref={missingSection}
          tabIndex={-1}
          aria-labelledby="missing-heading"
        >
          <h2 id="missing-heading">
            補完対象外　<small>{excluded.length} 件</small>
          </h2>
          <p className="muted">
            「再生不可」は YouTube
            が再生できないと表示した動画です。「アクセス拒否」は動画情報を取得できず、再生できるかは不明です。
            再試行するには「補完待ちに戻す」を押してください。チャンネルや再生リストは「詳細を編集」で個別の動画 URL
            に変更すると補完できます。
          </p>
          <div className="ed-tools" role="group" aria-label="補完対象外の理由で絞り込む">
            {(Object.keys(filters) as (keyof typeof filters)[]).map((key) => (
              <button
                key={key}
                aria-pressed={filter === key}
                onClick={() => {
                  setFilter(key)
                  setMissingLimit(50)
                }}
              >
                {filters[key]}{' '}
                {key === 'all' ? excluded.length : excluded.filter((e) => exclusionReason(e) === key).length}{' '}
                件
              </button>
            ))}
          </div>
          {!filtered.length && <p>この理由で対象外になった記録はありません。</p>}
          {!!filtered.length && (
            <ul className="panel">
              {filtered.slice(0, missingLimit).map((e) => (
                <li key={e.id}>
                  <span>
                    <time dateTime={e.created_at}>{date(e.created_at)}</time>
                    <span className="pill" data-tone={e.videoForbidden ? 'warn' : undefined}>
                      {exclusionLabel(e)}
                    </span>
                  </span>
                  <div>
                    {(e.title || e.artist) && (
                      <strong>{[e.title, e.artist].filter(Boolean).join(' ／ ')}</strong>
                    )}
                    <a href={e.url} target="_blank" rel="noreferrer">
                      {e.url} ↗
                    </a>
                    {e.memo && <small title={e.memo}>{e.memo}</small>}
                    {status[e.id] && <p role="alert">{status[e.id]}</p>}
                  </div>
                  <button className="link" disabled={blocked} onClick={() => open(e)}>
                    詳細を編集
                  </button>
                  {!youtubeCollection(e.url) && (
                    <button disabled={blocked} onClick={() => restore(e)}>
                      {restoring === e.id ? '保存中…' : incomplete(e) ? '補完待ちに戻す' : '対象外を解除'}
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
          {filtered.length > missingLimit && (
            <button onClick={() => setMissingLimit(missingLimit + 50)}>
              さらに表示（残り {filtered.length - missingLimit} 件）
            </button>
          )}
        </section>
      )}
    </section>
  )
}
