import { Routes, Route } from 'react-router-dom'
import Welcome from '../pages/Welcome'
import Survey from '../pages/Survey'
import Loading from '../pages/Loading'
import Results from '../pages/Results'
import AromaTypeSurvey from '../pages/AromaTypeSurvey'
import AromaTypeResultPage from '../pages/AromaTypeResult'

export function TMAApp() {
  return (
    <Routes>
      <Route path="/"                  element={<Welcome />} />
      <Route path="/survey"            element={<Survey />} />
      <Route path="/loading"           element={<Loading />} />
      <Route path="/results"           element={<Results />} />
      <Route path="/aroma-type-survey" element={<AromaTypeSurvey />} />
      <Route path="/aroma-type-result" element={<AromaTypeResultPage />} />
    </Routes>
  )
}
