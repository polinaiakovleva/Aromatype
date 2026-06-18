import { Navigate } from 'react-router-dom'

// Survey is a TMA-only feature; redirect web users to home
export function Survey() {
  return <Navigate to="/" replace />
}
