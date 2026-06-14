interface SurveyCardProps {
  question: string
  options: string[]
  selected: string | string[] | null
  multi?: boolean
  onSelect: (value: string) => void
  onConfirm?: () => void
}

export default function SurveyCard({ question, options, selected, multi, onSelect, onConfirm }: SurveyCardProps) {
  const isSelected = (option: string) => {
    if (multi) return Array.isArray(selected) && selected.includes(option)
    return option === selected
  }

  return (
    <div className="survey-card">
      <h2 className="question">{question}</h2>

      <div className="options">
        {options.map(option => (
          <button
            key={option}
            className={`option ${isSelected(option) ? 'option-selected' : ''}`}
            onClick={() => onSelect(option)}
          >
            {option}
          </button>
        ))}
      </div>

      {multi && (
        <button
          className="btn-confirm"
          onClick={onConfirm}
          disabled={!Array.isArray(selected) || selected.length === 0}
        >
          Готово
        </button>
      )}
    </div>
  )
}
