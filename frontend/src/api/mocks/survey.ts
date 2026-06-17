import type { SurveyAnswers, SurveyResponse } from '../../types/api'

export async function mockSurvey(answers: Partial<SurveyAnswers>): Promise<SurveyResponse> {
  await new Promise(r => setTimeout(r, 1800))

  const profile = Object.values(answers).filter(Boolean).join(' · ') || 'Профиль не определён'

  return {
    profile,
    recommendations: [
      {
        perfume: { id: 1, name: 'Acqua di Parma Colonia', brand: 'Acqua di Parma', image_url: '', description: '', gender: 'унисекс', price: 0, accords: ['цитрусовый'], notes_top: ['цитрус'], notes_middle: ['лаванда'], notes_base: ['розмарин'] },
        reason: 'Свежий и универсальный — подходит для активного дневного ритма.',
      },
      {
        perfume: { id: 2, name: 'Chance Eau Fraîche', brand: 'Chanel', image_url: '', description: '', gender: 'женский', price: 0, accords: ['свежий'], notes_top: ['цитрус'], notes_middle: ['жасмин'], notes_base: ['мускус'] },
        reason: 'Лёгкая нежность с характером — для весны и переменчивого настроения.',
      },
      {
        perfume: { id: 3, name: 'Un Jardin sur le Nil', brand: 'Hermès', image_url: '', description: '', gender: 'унисекс', price: 0, accords: ['зелёный'], notes_top: ['мандарин'], notes_middle: ['лотос'], notes_base: ['манго'] },
        reason: 'Освежающий и необычный — спутник для дневных событий.',
      },
    ],
  }
}
