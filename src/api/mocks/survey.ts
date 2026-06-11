import type { SurveyAnswers, SurveyResponse } from '../../types/api'

export async function mockSurvey(answers: Partial<SurveyAnswers>): Promise<SurveyResponse> {
  await new Promise(r => setTimeout(r, 1800))

  const profile = Object.values(answers).filter(Boolean).join(' · ') || 'Профиль не определён'

  return {
    profile,
    recommendations: [
      {
        id: 1,
        name: 'Acqua di Parma Colonia',
        brand: 'Acqua di Parma',
        notes: ['Цитрус', 'Лаванда', 'Розмарин'],
        reason: 'Свежий и универсальный — подходит для активного дневного ритма.',
      },
      {
        id: 2,
        name: 'Chanel Chance Eau Fraîche',
        brand: 'Chanel',
        notes: ['Цитрус', 'Жасмин', 'Тик'],
        reason: 'Лёгкая нежность с характером — для весны и переменчивого настроения.',
      },
      {
        id: 3,
        name: 'Hermès Un Jardin sur le Nil',
        brand: 'Hermès',
        notes: ['Зелёный мандарин', 'Лотос', 'Манго'],
        reason: 'Освежающий и необычный — спутник для дневных событий.',
      },
    ],
  }
}
