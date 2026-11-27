import { useEffect, useState } from 'react'
import { listWords, createWord, updateWord, deleteWord } from './api'
import WordRow from './components/WordRow'
import WordModal from './components/WordModal'

export default function App() {
  const [words, setWords] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [openId, setOpenId] = useState(null)
  const [modal, setModal] = useState(null) // null | { word: Word | null }

  useEffect(() => {
    listWords()
      .then(setWords)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false))
  }, [])

  async function handleSave(data) {
    if (modal.word) {
      const updated = await updateWord(modal.word.id, data)
      setWords((ws) => ws.map((w) => (w.id === updated.id ? updated : w)))
    } else {
      const created = await createWord(data)
      setWords((ws) => [...ws, created])
    }
    setModal(null)
  }

  async function handleDelete(word) {
    if (!window.confirm(`Удалить "${word.en} - ${word.ru}"?`)) return
    try {
      await deleteWord(word.id)
      setWords((ws) => ws.filter((w) => w.id !== word.id))
      if (openId === word.id) setOpenId(null)
    } catch (e) {
      setError(e.message)
    }
  }

  return (
    <div className="app">
      <header>
        <h1>Vocabulary</h1>
      </header>

      <div className="head">
        <span>ENGLISH</span>
        <span></span>
        <span>RUSSIAN</span>
        <span></span>
      </div>

      {loading && <div className="status">Загрузка…</div>}
      {error && <div className="status error">{error}</div>}
      {!loading && !error && words.length === 0 && (
        <div className="status">Пока нет слов. Нажми Add +</div>
      )}

      <div>
        {words.map((word) => (
          <WordRow
            key={word.id}
            word={word}
            open={openId === word.id}
            onToggle={() => setOpenId(openId === word.id ? null : word.id)}
            onEdit={() => setModal({ word })}
            onDelete={() => handleDelete(word)}
          />
        ))}
      </div>

      <footer>
        <span>Tap any word to hear pronunciation • <b>{words.length} words</b></span>
        <button className="btn add" onClick={() => setModal({ word: null })}>
          Add &nbsp;+
        </button>
      </footer>

      {modal && (
        <WordModal
          word={modal.word}
          onSave={handleSave}
          onClose={() => setModal(null)}
        />
      )}
    </div>
  )
}