# AromaType — v0

Telegram Mini App (TMA): подбор парфюма через опрос из 5 вопросов с LLM-рекомендациями.

## Стек

| Слой | Что |
|---|---|
| UI | React 18, react-router-dom v6 |
| Сборка | Vite 5 |
| TMA SDK | `window.Telegram.WebApp` (скрипт из index.html) |
| Бэкенд | пока mock (`src/api/client.js`, `USE_MOCK=true`) |

## Поток приложения

```
/ (Welcome) → /survey (5 шагов) → /loading (POST /survey) → /results
```

## Структура src/

```
src/
├── api/
│   ├── client.js        базовый fetch + mock-режим (USE_MOCK)
│   └── survey.js        submitSurvey(answers) → { profile, recommendations }
├── components/
│   ├── Loader.jsx        анимация пульсирующих колец
│   ├── PerfumeCard.jsx   карточка одного аромата
│   ├── ProgressBar.jsx   шаг X из N
│   └── SurveyCard.jsx    вопрос + варианты ответа (controlled)
├── constants/
│   └── survey.js        STEPS[], INITIAL_ANSWERS — конфиг опроса
├── hooks/
│   └── useTelegram.js   useMainButton / useBackButton / useTelegram
├── pages/
│   ├── Welcome.jsx
│   ├── Survey.jsx
│   ├── Loading.jsx
│   └── Results.jsx
├── App.jsx              <Routes> — маршрутизация
├── main.jsx             точка входа, tg.ready() + tg.expand()
└── styles.css           Telegram CSS-переменные + все стили
```

## Запуск

```bash
npm install
npm run dev          # http://localhost:5173
```

Для теста как TMA через туннель:

```bash
npm run dev &
cloudflared tunnel --url http://localhost:5173 --no-autoupdate
# вставить https-URL в BotFather → /newapp
```

## Подключение к боту

1. `@BotFather` → `/newbot` → получить токен
2. `@BotFather` → `/newapp` → выбрать бота → вставить HTTPS URL
3. Открыть `https://t.me/<bot_username>/app`

Опционально — кнопка меню вместо «Написать сообщение»:
`/mybots → Bot Settings → Menu Button → Configure Menu Button`

## API-контракт (mock → реальный бэкенд)

**POST** `/api/survey`

Request body:
```json
{
  "lifestyle": "Активный",
  "mood": "Свежесть",
  "occasion": "Каждый день",
  "season": "Лето",
  "intensity": "Лёгкий след"
}
```

Response:
```json
{
  "profile": "Активный · Свежесть · ...",
  "recommendations": [
    {
      "id": 1,
      "name": "Acqua di Parma Colonia",
      "brand": "Acqua di Parma",
      "notes": ["Цитрус", "Лаванда"],
      "reason": "..."
    }
  ]
}
```

Переключить на реальный бэк: `USE_MOCK = false` + `BASE_URL = '/api'` в `src/api/client.js`.

Для авторизации передать initData:
```js
headers: { 'X-Telegram-Init-Data': window.Telegram?.WebApp?.initData ?? '' }
```

## Статус v0

- [x] TMA shell с Telegram SDK
- [x] Опрос 5 шагов, BackButton, MainButton
- [x] Loading с анимацией
- [x] Results с карточками
- [x] Mock-режим без бэкенда
- [ ] Реальный бэкенд + LLM
- [ ] Верификация initData на сервере
- [ ] Сохранение истории рекомендаций
