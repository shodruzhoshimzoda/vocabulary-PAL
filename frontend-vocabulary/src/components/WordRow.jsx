import { Info, Pencil, Star, Trash2 } from 'lucide-react'
import LevelBadge from './LevelBadge'

function lineClass(line, index) {
  if (index === 0) return ''
  return line.startsWith('Example:') ? 'example' : 'meta'
}

export default function WordRow({ word, collectionName, open, onToggle, onFavorite, onEdit, onDelete }) {
  const lines = word.info ? word.info.split('\n') : []

  return (
    <div className={`row ${open ? 'open' : ''}`}>
      <div className="word en">
        <LevelBadge level={word.level} />
        <span>{word.en}</span>
        {collectionName && <span className="tag" title={collectionName}>{collectionName}</span>}
      </div>
      <div className="divider" />
      <div className="word ru">{word.ru}</div>

      <div className="actions">
        <button className={`icon-btn star ${word.is_favorite ? 'on' : ''}`} onClick={onFavorite} aria-label="Favorite" title="Favorite">
          <Star size={17} fill={word.is_favorite ? 'currentColor' : 'none'} />
        </button>
        <button className={`icon-btn info ${open ? 'active' : ''}`} onClick={onToggle} aria-label="Explanation" title="Explanation">
          <Info size={17} />
        </button>
        <button className="icon-btn edit" onClick={onEdit} aria-label="Edit" title="Edit">
          <Pencil size={16} />
        </button>
        <button className="icon-btn del" onClick={onDelete} aria-label="Delete" title="Delete">
          <Trash2 size={16} />
        </button>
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