import type { AromaTypeResult } from '../../types/api'

export async function mockAromaTypeSurvey(
  _answers: Record<string, string>,
): Promise<AromaTypeResult> {
  await new Promise(r => setTimeout(r, 1200))
  return {
    type: 'refiner',
    explanation:
      'Твоя кожа хорошо удерживает ароматы и придаёт им особую утончённость. ' +
      'Лёгкие и деликатные парфюмы на тебе раскрываются наиболее гармонично — ' +
      'без лишней интенсивности, но с долгим запоминающимся шлейфом.',
    families: ['floral', 'musky', 'aquatic'],
    recommendations: [],
  }
}
