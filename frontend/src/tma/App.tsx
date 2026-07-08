import { Routes, Route, Navigate } from 'react-router-dom'
import Survey from '../pages/Survey'
import Loading from '../pages/Loading'
import Results from '../pages/Results'
import AromaTypeSurvey from '../pages/AromaTypeSurvey'
import AromaTypeResultPage from '../pages/AromaTypeResult'

// The welcome screen with button choices is gone — the choice is made at the
// Telegram message level (bot sends two WebApp buttons before TMA opens).
// "/" redirects to "/aroma-type-survey" as the primary TMA entry point.
export function TMAApp() {
  return (
    <Routes>
      <Route path="/"                  element={<Navigate to="/aroma-type-survey" replace />} />
      <Route path="/survey"            element={<Survey />} />
      <Route path="/loading"           element={<Loading />} />
      <Route path="/results"           element={<Results />} />
      <Route path="/aroma-type-survey" element={<AromaTypeSurvey />} />
      <Route path="/aroma-type-result" element={<AromaTypeResultPage />} />
      <Route path="*" element={<Navigate to="/aroma-type-survey" replace />} />
    </Routes>
  )
}
