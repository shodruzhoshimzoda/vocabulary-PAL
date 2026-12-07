// Цветной значок уровня CEFR: у каждого уровня свой цвет (см. .lvl-* в index.css)
export default function LevelBadge({ level }) {
  if (!level) return null
  return <span className={`level lvl-${level.toLowerCase()}`}>{level}</span>
}