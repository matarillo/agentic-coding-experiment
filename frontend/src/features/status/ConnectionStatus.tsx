import { Button } from '@base-ui/react/button'
import { useEffect, useState } from 'react'

const messages = {
  checking: '接続を確認中…',
  ready: 'サーバーとデータベースに接続しました',
  failed: '接続できません。サーバーの起動状況を確認してください。',
}

export function ConnectionStatus() {
  const [status, setStatus] = useState<keyof typeof messages>('checking')

  useEffect(() => {
    if (status !== 'checking') return
    fetch('/api/health', { cache: 'no-store', signal: AbortSignal.timeout(5000) })
      .then(response => setStatus(response.status === 204 ? 'ready' : 'failed'))
      .catch(() => setStatus('failed'))
  }, [status])

  return (
    <section>
      <h2>接続状態</h2>
      <p role="status" data-state={status}>{messages[status]}</p>
      <Button disabled={status === 'checking'} onClick={() => setStatus('checking')}>
        再確認
      </Button>
    </section>
  )
}
