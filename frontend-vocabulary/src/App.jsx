import { useState } from 'react'
import { useWords } from './hooks/useWords'
import Sidebar from './components/Sidebar'
import VocabularyPage from './pages/VocabularyPage'
import FlashcardsPage from './pages/FlashcardsPage'
import PlaceholderPage from './pages/PlaceholderPage'
import QuizPage from './pages/QuizPage'
import AiExplainPage from './pages/AiExplainPage'
import { useCollections } from './hooks/useCollections'
import CollectionsPage from './pages/CollectionsPage'
import ImportPage from './pages/ImportPage'
import { LogOut, Menu } from 'lucide-react'
import { useAuth } from './hooks/useAuth'
import AuthPage from './pages/AuthPage'
const PAGES = [
  { id: 'vocabulary', title: 'Vocabulary-PAL' },
    { id: 'collections', title: 'Collections' },
  { id: 'ai', title: 'AI Explain', badge: 'NEW' },
  { id: 'flashcards', title: 'Flashcards' },

  { id: 'quiz', title: 'Quiz' },
  { id: 'favorites', title: 'Favorites' },
    { id: 'import', title: 'Import / Export' },
  { id: 'settings', title: 'Settings', description: 'Coming soon: interface language, dark/light mode, and daily word limit.' },
]
function MainApp({ user, onLogout }) {
  const collectionsState = useCollections()
  const wordsState = useWords()
  const [pageId, setPageId] = useState('vocabulary')
  const [menuOpen, setMenuOpen] = useState(false)

  const page = PAGES.find((p) => p.id === pageId)
  // после импорта обновляем и слова, и коллекции: импорт мог создать новые
  async function reloadAll() {
    await Promise.all([wordsState.reload(), collectionsState.reload()])
  }
  function goTo(id) {
    setPageId(id)
    setMenuOpen(false)
  }
  // слова удалённой коллекции остаются в словаре, но без коллекции
  async function removeCollection(id) {
    const ok = await collectionsState.removeCollection(id)
    if (ok) wordsState.detachCollection(id)
    return ok
  }
  return (
    <div className="app">
      <header>
        <div className="left">
          <button className="menu-btn" onClick={() => setMenuOpen(true)} aria-label="Menu">
            <Menu size={28} />
          </button>
          <div className="brand" role="img" aria-label="vocabulary-PAL">
            <img src="/favicon.svg" alt="" />
            <span className="brand-text" aria-hidden="true">ocabulary<b>-PAL</b></span>
          </div>
        </div>
              <div className="header-right">
          <h1 className="page-title">{page.title}</h1>
          <button className="logout-btn" onClick={onLogout} title={user.email}>
            <LogOut size={18} /> <span>Logout</span>
          </button>
        </div>
      </header>
          {pageId === 'vocabulary' && <VocabularyPage {...wordsState} collections={collectionsState.collections} />}
                {pageId === 'import' && (
        <ImportPage words={wordsState.words} collections={collectionsState.collections} onImported={reloadAll} />
      )}
      {pageId === 'collections' && (
        <CollectionsPage
          wordsState={wordsState}
          collectionsState={collectionsState}
          onRemoveCollection={removeCollection}
        />
      )}
      {pageId === 'ai' && <AiExplainPage addWord={wordsState.addWord} />}
      {pageId === 'quiz' && (
        <QuizPage words={wordsState.words} loading={wordsState.loading} error={wordsState.error} />
      )}
        {pageId === 'favorites' && (
        <VocabularyPage {...wordsState} collections={collectionsState.collections} favoritesOnly />
      )}
      {pageId === 'flashcards' && (
        <FlashcardsPage words={wordsState.words} loading={wordsState.loading} error={wordsState.error} />
      )}
      {page.description && <PlaceholderPage title={page.title} description={page.description} />}

      <Sidebar
        user={user}
        onSignOut={onLogout}
        open={menuOpen}
        pages={PAGES}
        activeId={pageId}
        onSelect={goTo}
        onClose={() => setMenuOpen(false)}
      />
    </div>
  )
}

export default function App() {
  const auth = useAuth()

  if (auth.loading) return <div className="status">Загрузка…</div>
  if (!auth.user) return <AuthPage auth={auth} />
  return <MainApp user={auth.user} onLogout={auth.logout} />
}