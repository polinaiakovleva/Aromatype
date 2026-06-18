interface Props {
  top: string[]
  middle: string[]
  base: string[]
}

export function NotesBubbles({ top, middle, base }: Props) {
  if (!top.length && !middle.length && !base.length) return null

  return (
    <div className="notes-section">
      {top.length > 0 && (
        <div>
          <p className="notes-group__label">Верхние ноты</p>
          <div className="notes-bubbles">
            {top.map((n) => (
              <span key={n} className="note-bubble note-bubble--top">{n}</span>
            ))}
          </div>
        </div>
      )}
      {middle.length > 0 && (
        <div>
          <p className="notes-group__label">Сердце</p>
          <div className="notes-bubbles">
            {middle.map((n) => (
              <span key={n} className="note-bubble note-bubble--middle">{n}</span>
            ))}
          </div>
        </div>
      )}
      {base.length > 0 && (
        <div>
          <p className="notes-group__label">База</p>
          <div className="notes-bubbles">
            {base.map((n) => (
              <span key={n} className="note-bubble note-bubble--base">{n}</span>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
