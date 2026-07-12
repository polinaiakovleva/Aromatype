import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App'
import './styles.css'

const tg = window.Telegram?.WebApp
if (tg) {
  tg.ready()
  tg.expand()
  tg.setHeaderColor('bg_color')
  // Telegram's WebView paints its own (often black) background before our CSS
  // takes over. Without this, heavy DOM churn — e.g. the catalog grid
  // destroying/recreating dozens of <img> cards on route change — can expose
  // a black frame mid-transition. Match our app background so there's nothing
  // to flash to.
  tg.setBackgroundColor('#faf7f5')
  tg.disableVerticalSwipes?.()
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </StrictMode>
)
