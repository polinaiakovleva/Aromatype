export interface AromaTypeOption {
  label: string
  value: string
}

export interface AromaTypeStep {
  key: string
  question: string
  options: AromaTypeOption[]
}

// `key`/`value` pairs must match the enum strings aroma_scoring.go switches on
// (backend/internal/usecase/aroma_scoring.go) — the survey answers are sent to
// the backend verbatim, with no translation layer in between.
export const AROMA_TYPE_STEPS: AromaTypeStep[] = [
  {
    key: 'gender',
    question: 'Ваш пол?',
    options: [
      { label: 'Мужской', value: 'male' },
      { label: 'Женский', value: 'female' },
    ],
  },
  {
    key: 'skin_feel',
    question: 'Как ощущается твоя кожа через пару часов после умывания без косметики?',
    options: [
      { label: 'Жирная', value: 'oily' },
      { label: 'Нормальная', value: 'normal' },
      { label: 'Сухая', value: 'dry' },
    ],
  },
  {
    key: 'temperature',
    question: 'Тебе обычно теплее или холоднее чем окружающим в одной комнате?',
    options: [
      { label: 'Теплее', value: 'warm' },
      { label: 'Так же как всем', value: 'average' },
      { label: 'Холоднее', value: 'cool' },
    ],
  },
  {
    key: 'fragrance_longevity',
    question: 'Парфюм нанесённый утром всё ещё сильно чувствуется вечером?',
    options: [
      { label: 'Да, очень сильно', value: 'strong_all_day' },
      { label: 'Умеренно', value: 'moderate' },
      { label: 'Выветривается быстро', value: 'fades_fast' },
    ],
  },
  {
    key: 'skin_reaction',
    question: 'Реагирует ли твоя кожа на новую косметику (покраснение, раздражение)?',
    options: [
      { label: 'Да, часто реагирует', value: 'yes_reacts' },
      { label: 'Нет, обычно нормально', value: 'no_reaction' },
      { label: 'Не пользуюсь косметикой', value: 'no_cosmetics' },
    ],
  },
  {
    key: 'hair_color',
    question: 'Какой у тебя натуральный цвет волос?',
    options: [
      { label: 'Рыжий / светлый', value: 'red_blonde' },
      { label: 'Тёмный', value: 'dark' },
      { label: 'Другой', value: 'other' },
    ],
  },
  {
    key: 'body_type',
    question: 'Какое телосложение лучше всего тебя описывает?',
    options: [
      { label: 'Худощавое', value: 'lean' },
      { label: 'Спортивное', value: 'athletic' },
      { label: 'Плотное', value: 'heavier' },
    ],
  },
  {
    key: 'sweating',
    question: 'Ты легко потеешь даже без физической нагрузки?',
    options: [
      { label: 'Да', value: 'yes_easily' },
      { label: 'Нет', value: 'no' },
    ],
  },
]
