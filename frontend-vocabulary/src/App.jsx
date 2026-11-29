import { useState } from 'react'
import { useWords } from './hooks/useWords'
import Sidebar from './components/Sidebar'
import VocabularyPage from './pages/VocabularyPage'
import FlashcardsPage from './pages/FlashcardsPage'
import PlaceholderPage from './pages/PlaceholderPage'

const PAGES = [
  { id: 'vocabulary', title: 'Vocabulary-PAL' },
  { id: 'flashcards', title: 'Flashcards' },
  { id: 'quiz', title: 'Quiz', description: 'Скоро: тест — выбери правильный перевод из 4 вариантов.' },
  { id: 'ai', title: 'AI Explain', badge: 'NEW', description: 'Скоро: AI объяснит любое слово, придумает пример и синонимы — как во вкладке i.' },
   { id: 'favorites', title: 'Favorites' },
  { id: 'settings', title: 'Settings', description: 'Скоро: язык интерфейса, тёмная/светлая тема, количество слов в день.' },
]

export default function App() {
  const wordsState = useWords()
  const [pageId, setPageId] = useState('vocabulary')
  const [menuOpen, setMenuOpen] = useState(false)

  const page = PAGES.find((p) => p.id === pageId)

  function goTo(id) {
    setPageId(id)
    setMenuOpen(false)
  }

  return (
    <div className="app">
      <header>
        <div className="left">
          <button className="menu-btn" onClick={() => setMenuOpen(true)} aria-label="Menu">≡</button>
          <img className="logo" src="/favicon.svg" alt="vocabulary-PAL" />
          <h1>{page.title}</h1>
        </div>
      </header>

      {pageId === 'vocabulary' && <VocabularyPage {...wordsState} />}
      {pageId === 'favorites' && <VocabularyPage {...wordsState} favoritesOnly />}
      {pageId === 'flashcards' && (
        <FlashcardsPage words={wordsState.words} loading={wordsState.loading} error={wordsState.error} />
      )}
      {page.description && <PlaceholderPage title={page.title} description={page.description} />}

      <Sidebar
        open={menuOpen}
        pages={PAGES}
        activeId={pageId}
        onSelect={goTo}
        onClose={() => setMenuOpen(false)}
      />
    </div>
  )
}