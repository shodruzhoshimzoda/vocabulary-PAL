import { useState } from 'react'
import WordRow from '../components/WordRow'
import WordModal from '../components/WordModal'

export default function VocabularyPage({ words, loading, error, addWord, editWord, removeWord }) {
  const [openId, setOpenId] = useState(null)
  const [modal, setModal] = useState(null) // null | { word: Word | null }

  async function handleSave(data) {
    if (modal.word) {
      await editWord(modal.word.id, data)
    } else {
      await addWord(data)
    }
    setModal(null)
  }

  async function handleDelete(word) {
    if (!window.confirm(`Удалить "${word.en} - ${word.ru}"?`)) return
    const ok = await removeWord(word.id)
    if (ok && openId === word.id) setOpenId(null)
  }

  return (
    <>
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
    </>
  )
}