import { useCallback, useEffect, useMemo, useState } from 'react'
import { ChevronLeft, ChevronRight, Shuffle } from 'lucide-react'

function shuffle(items) {
  const copy = [...items]
  for (let i = copy.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[copy[i], copy[j]] = [copy[j], copy[i]]
  }
  return copy
}

export default function FlashcardsPage({ words, loading, error }) {
  const [index, setIndex] = useState(0)
  const [flipped, setFlipped] = useState(false)
  const [seed, setSeed] = useState(0) // 0 = исходный порядок, дальше каждое нажатие Shuffle перемешивает заново

  const deck = useMemo(() => (seed === 0 ? words : shuffle(words)), [words, seed])
  const total = deck.length

  const move = useCallback(
    (step) => {
      setIndex((i) => (i + step + total) % total)
      setFlipped(false)
    },
    [total],
  )

  useEffect(() => {
    function onKey(e) {
      if (total === 0) return
      if (e.key === 'ArrowRight') move(1)
      else if (e.key === 'ArrowLeft') move(-1)
      else if (e.key === 'ArrowUp' || e.key === 'ArrowDown') setFlipped((f) => !f)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [total, move])

  if (loading) return <div className="status">Загрузка…</div>
  if (error) return <div className="status error">{error}</div>
  if (total === 0) return <div className="status">Пока нет слов. Добавь их на странице Vocabulary.</div>

  const card = deck[Math.min(index, total - 1)]

  

  function reshuffle() {
    setSeed((s) => s + 1)
    setIndex(0)
    setFlipped(false)
  }

  return (
    <div className="stage">
      <button className={`fc ${flipped ? 'flip' : ''}`} onClick={() => setFlipped((f) => !f)}>
        <span className="fc-lang">{flipped ? 'RUSSIAN' : 'ENGLISH'}</span>
        <span className="fc-word">{flipped ? card.ru : card.en}</span>
        <small>tap to flip</small>
      </button>

      <div className="ctl">
        <button className="btn" onClick={() => move(-1)} aria-label="Previous">
          <ChevronLeft size={20} />
        </button>
        <span>{Math.min(index, total - 1) + 1} / {total}</span>
        <button className="btn" onClick={() => move(1)} aria-label="Next">
          <ChevronRight size={20} />
        </button>
      </div>

      <div className="ctl">
               <button className="btn cancel" onClick={reshuffle}>
          <Shuffle size={18} /> Shuffle
        </button>
      </div>
    </div>
  )
}