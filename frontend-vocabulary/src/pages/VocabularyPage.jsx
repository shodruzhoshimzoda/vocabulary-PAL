import { useState } from 'react'
import { Plus } from 'lucide-react'
import WordRow from '../components/WordRow'
import WordModal from '../components/WordModal'
import Pagination from '../components/Pagination'

const PAGE_SIZE = 30

export default function VocabularyPage({
  words,
  loading,
  error,
  addWord,
  editWord,
  removeWord,
  toggleFavorite,
  favoritesOnly = false,
}) {
  const [openId, setOpenId] = useState(null)
  const [modal, setModal] = useState(null) // null | { word: Word | null }
  const [page, setPage] = useState(1)

  const visible = favoritesOnly ? words.filter((w) => w.is_favorite) : words

  const totalPages = Math.max(1, Math.ceil(visible.length / PAGE_SIZE))
  const currentPage = Math.min(page, totalPages)
  const pageWords = visible.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE)

  function changePage(next) {
    setPage(next)
    setOpenId(null)
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  async function handleSave(data) {
    if (modal.word) {
      await editWord(modal.word.id, data)
    } else {
      await addWord(data)
      setPage(1)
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
      {!loading && !error && visible.length === 0 && (
        <div className="status">
          {favoritesOnly
            ? 'Пока нет избранных слов. Отметь слово звездой на странице Vocabulary.'
            : 'Пока нет слов. Нажми Add'}
        </div>
      )}

      <div>
        {pageWords.map((word) => (
          <WordRow
            key={word.id}
            word={word}
            open={openId === word.id}
            onToggle={() => setOpenId(openId === word.id ? null : word.id)}
            onFavorite={() => toggleFavorite(word)}
            onEdit={() => setModal({ word })}
            onDelete={() => handleDelete(word)}
          />
        ))}
      </div>

      <Pagination page={currentPage} totalPages={totalPages} onChange={changePage} />

      <footer>
        <b>{visible.length} {favoritesOnly ? 'favorites' : 'words'}</b>
        {!favoritesOnly && (
          <button className="btn add" onClick={() => setModal({ word: null })}>
            <Plus size={20} /> Add
          </button>
        )}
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