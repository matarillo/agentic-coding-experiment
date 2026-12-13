import { useState } from 'react'
import type { Entry, Props } from '../../model'
import './import.css'

const day = (e: Entry) => new Date(e.created_at).toLocaleDateString('sv-SE')
const key = (e: Entry) => day(e) + ' ' + e.url

export default function Import({
  records,
  open,
  navigate,
  commit,
}: Props & { commit: (entries: Entry[]) => Promise<void> }) {
  const [file, setFile] = useState('')
  const [entries, setEntries] = useState<Entry[]>([])
  const [selected, setSelected] = useState(new Set<string>())
  const [memo, setMemo] = useState(true)
  const [tag, setTag] = useState(false)
  const [recent, setRecent] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [done, setDone] = useState(0)
  const known = new Map<string, Entry>()
  for (const e of records) {
    known.set(key(e), e)
    if (e.importKey) known.set(e.importKey, e)
  }
  const last = records.find((e) => e.importKey)
  const visible = entries.filter(
    (e) => !recent || !last || Date.parse(e.created_at) > Date.parse(last.created_at),
  )
  const available = visible.filter((e) => !known.has(key(e)))
  const chosen = available.filter((e) => selected.has(key(e)))
  async function run(task: () => Promise<void>) {
    setBusy(true)
    setError('')
    try {
      await task()
    } catch (e) {
      setError(e instanceof Error ? e.message : '処理に失敗しました')
    } finally {
      setBusy(false)
    }
  }
  function preview(f: File) {
    void run(async () => {
      const res = await fetch('/api/preview', { method: 'POST', body: f })
      if (!res.ok) throw new Error(await res.text())
      const list: Entry[] = await res.json()
      setFile(f.name)
      setEntries(list)
      setSelected(new Set(list.filter((e) => !known.has(key(e))).map(key)))
      setRecent(true)
    })
  }
  function submit() {
    void run(async () => {
      await commit(chosen.map((e) => ({ ...e, memo: memo ? e.memo : '', tags: tag ? ['facebook'] : [] })))
      setDone(chosen.length)
    })
  }
  return (
    <section className="fb">
      <h1>Facebook から取り込む</h1>
      <p>
        Facebook
        の「個人データをダウンロード」で書き出したファイルから、音楽リンクを含む投稿を探して記録にします。
      </p>
      <ol>
        {['ファイルを選ぶ', '取り込む投稿を選ぶ', '完了'].map((s, i) => (
          <li key={s} aria-current={i === (done ? 2 : file ? 1 : 0) ? 'step' : undefined}>
            {i + 1}　{s}
          </li>
        ))}
      </ol>
      {done ? (
        <div className="panel">
          <h2>{done} 件を取り込みました</h2>
          <button className="primary" onClick={() => navigate('fill')}>
            補完待ちへ
          </button>
          <button onClick={() => navigate('home')}>記録一覧へ</button>
        </div>
      ) : !file ? (
        <div className="panel">
          <label>
            投稿の JSON または ZIP（上限 256 MB）
            <input
              type="file"
              accept=".zip,.json"
              disabled={busy}
              onChange={(e) => {
                const f = e.target.files?.[0]
                if (f) preview(f)
                e.target.value = ''
              }}
            />
          </label>
          <small>大きい場合は ZIP を展開し、投稿の JSON を個別に選んでください。</small>
        </div>
      ) : (
        <>
          <div>
            選んだファイル　<strong>{file}</strong>　
            <button
              disabled={busy}
              onClick={() => {
                setFile('')
                setError('')
              }}
            >
              選び直す
            </button>
          </div>
          {last && (
            <label>
              <input type="checkbox" checked={recent} disabled={busy} onChange={() => setRecent(!recent)} />{' '}
              前回までに取り込んだ最新の投稿（{day(last)}）より後だけを表示
            </label>
          )}
          <h2>
            音楽リンクを含む投稿 {visible.length} 件　
            <small>
              新規 {available.length} 件・記録済み {visible.length - available.length} 件
            </small>
          </h2>
          <div className="fb-table">
            <table>
              <thead>
                <tr>
                  <th>
                    <input
                      type="checkbox"
                      aria-label="すべて選択"
                      disabled={busy || !available.length}
                      checked={!!chosen.length && chosen.length === available.length}
                      onChange={(e) => setSelected(new Set(e.target.checked ? available.map(key) : []))}
                    />
                  </th>
                  <th>投稿日</th>
                  <th>投稿文 → メモ</th>
                  <th>リンク</th>
                  <th>状態</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((e) => {
                  const k = key(e),
                    duplicate = known.get(k)
                  return (
                    <tr key={k}>
                      <td>
                        <input
                          type="checkbox"
                          disabled={busy || !!duplicate}
                          aria-label={day(e) + ' ' + e.url}
                          checked={!duplicate && selected.has(k)}
                          onChange={() => {
                            const next = new Set(selected)
                            if (!next.delete(k)) next.add(k)
                            setSelected(next)
                          }}
                        />
                      </td>
                      <td>{day(e)}</td>
                      <td>{e.memo}</td>
                      <td>
                        <a target="_blank" rel="noreferrer" href={e.url}>
                          {e.url}
                        </a>
                      </td>
                      <td>
                        {duplicate ? (
                          <button className="link" onClick={() => open(duplicate)}>
                            記録済み
                          </button>
                        ) : (
                          '新規'
                        )}
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          <fieldset disabled={busy}>
            <legend>取り込み方</legend>
            <label>
              <input type="checkbox" checked={memo} onChange={() => setMemo(!memo)} /> 投稿文をメモに入れる
            </label>
            <label>
              <input type="checkbox" checked={tag} onChange={() => setTag(!tag)} /> タグ「facebook」を付ける
            </label>
          </fieldset>
          <p>
            取り込んだ YouTube
            動画と Spotify の楽曲は「補完待ち」でまとめて取得できます。YouTube のチャンネルと再生リストは「補完対象外」に表示されます。
          </p>
          <button className="primary" disabled={busy || !chosen.length} onClick={submit}>
            {chosen.length} 件を取り込む
          </button>
        </>
      )}
      {busy && <p role="status">処理中…</p>}
      {error && <p role="alert">{error}</p>}
    </section>
  )
}
