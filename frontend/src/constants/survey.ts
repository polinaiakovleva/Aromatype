import type { SurveyAnswers, SurveyDraft } from '../types/api'

export interface Step {
  key: keyof SurveyAnswers
  question: string
  options: string[]
  multi?: boolean
}

export const STEPS: Step[] = [
  {
    key: 'gender',
    question: 'Укажи свой пол',
    options: ['Женский', 'Мужской', 'Не важно'],
  },
  {
    key: 'occasion',
    question: 'Для какого случая',
    options: ['Повседневный (работа, прогулки)', 'Романтический вечер', 'Особое событие', 'Спорт и активный отдых', 'Деловая обстановка'],
  },
  {
    key: 'season',
    question: 'Время года',
    options: ['Весна', 'Лето', 'Осень', 'Зима', 'Универсальное'],
  },
  {
    key: 'mood',
    question: 'Желаемый образ',
    options: ['Свежий и чистый', 'Соблазнительный и чувственный', 'Уютный и тёплый', 'Яркий и дерзкий', 'Природный и земной'],
  },
  {
    key: 'intensity',
    question: 'Стойкость',
    options: ['Едва уловимый', 'Заметный, но ненавязчивый', 'Стойкий и насыщенный', 'Чтобы все оборачивались'],
  },
  {
    key: 'families',
    question: 'Какие ароматы тебе близки',
    options: ['Цветочные', 'Древесные', 'Цитрусовые', 'Восточные и пряные', 'Водные и морские', 'Гурманские и сладкие', 'Мускусные и пудровые', 'Зелёные и травяные'],
    multi: true,
  },
]

export const INITIAL_ANSWERS: SurveyDraft = {
  gender:    null,
  occasion:  null,
  season:    null,
  mood:      null,
  intensity: null,
  families:  null,
}
