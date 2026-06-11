import { Routes, Route } from 'react-router-dom'
import Welcome from './pages/Welcome'
import Survey from './pages/Survey'
import Loading from './pages/Loading'
import Results from './pages/Results'

export default function App() {
  return (
    <Routes>
      <Route path="/"        element={<Welcome />} />
      <Route path="/survey"  element={<Survey />} />
      <Route path="/loading" element={<Loading />} />
      <Route path="/results" element={<Results />} />
    </Routes>
  )
}
