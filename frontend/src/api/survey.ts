import type { SurveyAnswers, SurveyResponse } from '../types/api'
import { request } from './client'

/**
 * Отправляет ответы пользователя на бэкенд.
 * @param answers — объект вида { lifestyle, mood, occasion, season, intensity }
 * @returns { profile, recommendations }
 */
export async function submitSurvey(answers: SurveyAnswers): Promise<SurveyResponse> {
  return request('/survey', {
    method: 'POST',
    body: JSON.stringify(answers),
  }) as Promise<SurveyResponse>
}
