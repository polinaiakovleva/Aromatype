import { request } from './client'
import type { SurveyAnswers, SurveyResponse } from '../types/api'

export function submitSurvey(answers: SurveyAnswers): Promise<SurveyResponse> {
  return request<SurveyResponse>('/survey', {
    method: 'POST',
    body: JSON.stringify(answers),
  })
}
