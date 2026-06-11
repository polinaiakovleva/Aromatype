interface SurveyCardProps {
  question: string
  options: string[]
  selected: string | null
  onSelect: (value: string) => void
}

export default function SurveyCard({ question, options, selected, onSelect }: SurveyCardProps) {
  return (
    <div className="survey-card">
      <h2 className="question">{question}</h2>

      <div className="options">
        {options.map(option => (
          <button
            key={option}
            className={`option ${option === selected ? 'option-selected' : ''}`}
            onClick={() => onSelect(option)}
          >
            {option}
          </button>
        ))}
      </div>
    </div>
  )
}
