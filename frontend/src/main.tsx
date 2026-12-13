import { createRoot } from 'react-dom/client'
import { ConnectionStatus } from './features/status/ConnectionStatus'
import './style.css'

createRoot(document.getElementById('root')!).render(
  <main>
    <h1>musiclog</h1>
    <ConnectionStatus />
  </main>,
)
