import { speak } from '../speech'

function lineClass(line, index) {
  if (index === 0) return ''
  return line.startsWith('Example:') ? 'example' : 'meta'
}

export default function WordRow({ word, open, onToggle, onEdit, onDelete }) {
  const lines = word.info ? word.info.split('\n') : []

  return (
    <div className={`row ${open ? 'open' : ''}`}>
      <div className="word en" onClick={() => speak(word.en, 'en-US')}>{word.en}</div>
      <div className="divider" />
      <div className="word ru" onClick={() => speak(word.ru, 'ru-RU')}>{word.ru}</div>

      <div className="actions">
        <button className={`info ${open ? 'active' : ''}`} onClick={onToggle}>i</button>
        <button className="edit" onClick={onEdit}>Edit</button>
        <button className="del" onClick={onDelete}>×</button>
      </div>

      <div className={`detail ${open ? 'open' : ''}`}>
        <div className="detail-title">AI Explanation • {word.en}</div>
        {lines.length > 0 ? (
          lines.map((line, i) => (
            <p key={i} className={lineClass(line, i)}>{line}</p>
          ))
        ) : (
          <p className="loading">AI ещё не придумало объяснение для этого слова…</p>
        )}
      </div>
    </div>
  )
}