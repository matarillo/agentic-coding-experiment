import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import './style.css'
import { needsFill, request, type Entry, type Page, type Props } from './model'
import Home from './features/search/Home'
import { Period, Artist } from './features/search/Browse'
import { Detail, Fill } from './features/records/Edit'
import Import from './features/imports/Import'

function App() {
  const [records, setRecords] = useState<Entry[]>([])
  const [status, setStatus] = useState('読み込み中…')
  const [page, setPage] = useState<Page>('home')
  const [value, setValue] = useState('')
  const [detail, setDetail] = useState<{ entry: Entry; fresh: boolean; scroll: number }>()
  useEffect(() => {
    request<Entry[]>('records')
      .then((list) => {
        setRecords(list)
        setStatus('')
      })
      .catch(() => setStatus('記録を読み込めません。サーバーを確認し、再読み込みしてください。'))
  }, [])
  async function reload() {
    setRecords(await request<Entry[]>('records'))
  }
  function navigate(next: Page, initial = '') {
    setPage(next)
    setValue(initial)
    window.scrollTo(0, 0)
  }
  function open(entry: Entry, fresh = false) {
    setDetail({ entry, fresh, scroll: detail?.scroll ?? window.scrollY })
    window.scrollTo(0, 0)
  }
  function back() {
    setDetail(undefined)
    requestAnimationFrame(() => window.scrollTo(0, detail?.scroll ?? 0))
  }
  async function remove(e: Entry) {
    await request('records/' + e.id, 'DELETE')
    setRecords((old) => old.filter((r) => r.id !== e.id))
    back()
  }
  async function save(e: Partial<Entry>) {
    const result = await request<Entry>('records', 'POST', e)
    setRecords((old) => (e.id ? old.map((r) => (r.id === result.id ? result : r)) : [result, ...old]))
    return result
  }
  async function commit(list: Entry[]) {
    const added = await request<Entry[]>('import', 'POST', list)
    setRecords((old) =>
      [...added, ...old].sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at)),
    )
  }
  const props: Props = { records, navigate, open: (e) => open(e), save, reload }
  const pending = records.filter(needsFill).length
  if (status) return <main role="status">{status}</main>
  return (
    <>
      <div hidden={!!detail}>
        <header className="top">
          <div>
            <button className="brand" onClick={() => navigate('home')}>
              <svg width="28" height="28" viewBox="0 0 28 28" fill="none" strokeWidth="2" aria-hidden>
                <circle cx="14" cy="14" r="12" stroke="currentColor" />
                <circle cx="14" cy="14" r="4" stroke="#2446c8" />
              </svg>
              musiclog
            </button>
            <nav aria-label="メイン">
              <button
                aria-current={['home', 'period', 'artist'].includes(page)}
                onClick={() => navigate('home')}
              >
                記録
              </button>
              <button aria-current={page === 'fill'} onClick={() => navigate('fill')}>
                補完待ち {pending > 0 && <b>{pending}</b>}
              </button>
              <button aria-current={page === 'import'} onClick={() => navigate('import')}>
                取り込み
              </button>
            </nav>
          </div>
        </header>
        <main>
          {page === 'home' && (
            <Home
              key={value}
              {...props}
              initialTag={value}
              capture={async (url) => open(await save({ url }), true)}
            />
          )}
          {page === 'period' && <Period {...props} />}
          {page === 'artist' && <Artist {...props} initial={value} />}
          {page === 'fill' && <Fill {...props} />}
          {page === 'import' && <Import {...props} commit={commit} />}
        </main>
      </div>
      {detail && (
        <main>
          <Detail key={detail.entry.id} {...props} {...detail} back={back} remove={remove} />
        </main>
      )}
    </>
  )
}
createRoot(document.getElementById('root')!).render(<App />)
