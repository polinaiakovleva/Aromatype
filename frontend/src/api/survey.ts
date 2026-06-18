import type { SurveyAnswers, SurveyResponse } from '../types/api'
import { request } from './client'

export function submitSurvey(answers: SurveyAnswers): Promise<SurveyResponse> {
  return request<SurveyResponse>('/survey', {
    method: 'POST',
    body: answers,
  })
}
