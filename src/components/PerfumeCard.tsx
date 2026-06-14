import type { Recommendation } from '../types/api'

interface PerfumeCardProps {
  recommendation: Recommendation
}

export default function PerfumeCard({ recommendation }: PerfumeCardProps) {
  const { perfume, reason } = recommendation
  const notes = [...perfume.notes_top, ...perfume.notes_middle, ...perfume.notes_base]

  return (
    <div className="perfume-card">
      <h3 className="perfume-name">{perfume.name}</h3>
      <p className="perfume-brand">{perfume.brand}</p>

      <div className="notes">
        {notes.map(note => (
          <span key={note} className="note">{note}</span>
        ))}
      </div>

      <p className="reason">{reason}</p>
    </div>
  )
}
