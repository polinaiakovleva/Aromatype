import type { Perfume } from '../types/api'

interface PerfumeCardProps {
  perfume: Perfume
}

export default function PerfumeCard({ perfume }: PerfumeCardProps) {
  return (
    <div className="perfume-card">
      <h3 className="perfume-name">{perfume.name}</h3>
      <p className="perfume-brand">{perfume.brand}</p>

      <div className="notes">
        {perfume.notes.map(note => (
          <span key={note} className="note">{note}</span>
        ))}
      </div>

      <p className="reason">{perfume.reason}</p>
    </div>
  )
}
