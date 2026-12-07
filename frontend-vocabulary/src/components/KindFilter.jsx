import { KIND_ICONS, KIND_OPTIONS } from '../utils/collections'

// Фильтр по типу: All, Movie, Series, Book, Game, Other (и по желанию "No collection")
export default function KindFilter({ value, onChange, total, counts, withNone = false, noneCount = 0 }) {
  return (
    <div className="kind-filter" role="group" aria-label="Filter by type">
      <button className={`chip ${value === 'all' ? 'active' : ''}`} onClick={() => onChange('all')}>
        All <span>{total}</span>
      </button>

      {KIND_OPTIONS.map((kind) => {
        const Icon = KIND_ICONS[kind.value]
        return (
          <button
            key={kind.value}
            className={`chip ${value === kind.value ? 'active' : ''}`}
            onClick={() => onChange(kind.value)}
          >
            <Icon size={14} /> {kind.label} <span>{counts[kind.value] ?? 0}</span>
          </button>
        )
      })}

      {withNone && (
        <button className={`chip ${value === 'none' ? 'active' : ''}`} onClick={() => onChange('none')}>
          No collection <span>{noneCount}</span>
        </button>
      )}
    </div>
  )
}