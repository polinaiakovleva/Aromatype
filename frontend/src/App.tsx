import { TMAApp } from './tma/App'
import { WebApp } from './web/App'

// Detect Telegram Mini App: initData is non-empty only inside Telegram
const isTMA = Boolean(window.Telegram?.WebApp?.initData)

export default function App() {
  return isTMA ? <TMAApp /> : <WebApp />
}
