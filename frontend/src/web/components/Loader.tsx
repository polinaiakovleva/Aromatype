interface Props {
  text?: string
}

export function Loader({ text }: Props) {
  return (
    <div className="loader-wrap">
      <div className="loader-spinner" />
      {text && <p className="loader-text">{text}</p>}
    </div>
  )
}
