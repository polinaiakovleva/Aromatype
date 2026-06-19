import { useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMainButton } from '../hooks/useTelegram'

export default function Welcome() {
  const navigate = useNavigate()

  const handleStart = useCallback(() => navigate('/survey'), [navigate])

  useMainButton({ text: 'Начать подбор', onClick: handleStart })

  return (
    <div className="screen welcome">
      <div className="welcome-logo">
        <svg width="84" height="84" viewBox="0 0 72 72" fill="none">
          <path d="M36 13C36 13 15 33 15 44.5C15 55.5 24.7 65 36 65C47.3 65 57 55.5 57 44.5C57 33 36 13 36 13Z" fill="#f5e8e4" stroke="#6b2737" strokeWidth="1.5"/>
          <path d="M27 47C27 42 30.5 37.5 33.5 35.5" stroke="#c4a09a" strokeWidth="2" strokeLinecap="round"/>
        </svg>
      </div>

      <h1 className="welcome-title">AromaType</h1>
      <p className="welcome-tag">Найди свой аромат</p>

      <ul className="features">
        <li>5 вопросов о твоём стиле жизни</li>
        <li>LLM подберёт лучшие варианты</li>
        <li>Объяснение — почему именно эти</li>
      </ul>

      {/* Запасная кнопка — для тестирования вне Telegram */}
      <button className="btn-fallback" onClick={handleStart}>
        Начать подбор
      </button>
    </div>
  )
}
