import { useCallback, useState } from 'react'
import { Menu } from 'lucide-react'
import { useWords } from './hooks/useWords'
import { useAuth } from './hooks/useAuth'
import { useCollections } from './hooks/useCollections'
import Sidebar, { Brand, Preferences } from './components/Sidebar'
import { pages } from './utils/navigation'
import VocabularyPage from './pages/VocabularyPage'
import FlashcardsPage from './pages/FlashcardsPage'
import QuizPage from './pages/QuizPage'
import AiExplainPage from './pages/AiExplainPage'
import CollectionsPage from './pages/CollectionsPage'
import ImportPage from './pages/ImportPage'
import AuthPage from './pages/AuthPage'

function getPrefs() {
  const defaults = { daily:true,compact:false,levels:true }
  try { return {...defaults,...JSON.parse(localStorage.getItem('pal.display'))} }
  catch { return defaults }
}

function MainApp({ user, onLogout }) {
  const collectionsState = useCollections()
  const wordsState = useWords()
  const [prefs,setPrefs] = useState(getPrefs)
  const [view,setView] = useState({page:'vocabulary'})
  const [menuOpen, setMenuOpen] = useState(false)
  const close = useCallback(()=>setMenuOpen(false),[])
  const { page, selected, create, query } = view
  const {words,loading,error} = wordsState
  const {collections} = collectionsState
  function go(page,selected=null,create=false,query=''){
    window.scrollTo(0,0)
    setView({page,selected,create,query})
    close()
  }
  function change(key){
    const next={...prefs,[key]:!prefs[key]}
    setPrefs(next)
    try {localStorage.setItem('pal.display',JSON.stringify(next))} catch { /* private browsing */ }
  }
  async function reloadAll() {
    await Promise.all([wordsState.reload(), collectionsState.reload()])
  }
  async function removeCollection(id) {
    const ok = await collectionsState.removeCollection(id)
    if (ok) wordsState.detachCollection(id)
    return ok
  }
  const vocab = {...wordsState,collections,prefs,go}
  return <div className={'app'+(prefs.compact?' compact':'')} data-page={page}>
    <Sidebar open={menuOpen} page={page} go={go} close={close} selected={selected} words={words}
      collections={collections} user={user} onLogout={onLogout}/>
    <div className="workspace">
      <div className="mobile-bar"><button className="menu-btn icon-btn" onClick={()=>setMenuOpen(true)} aria-label="Menu" aria-expanded={menuOpen}><Menu/></button>
        <Brand/><button className="avatar" onClick={()=>go('settings')} aria-label="Account">{user.email[0].toUpperCase()}</button></div>
      <main>
        {!['vocabulary','favorites','collections'].includes(page) && <header className="page-heading"><h1>{pages[page][0]}</h1></header>}
        {['vocabulary','favorites'].includes(page) && <VocabularyPage key={page} {...vocab} favoritesOnly={page==='favorites'}/>}
        {page==='import' && <ImportPage words={words} collections={collections} onImported={reloadAll}/>}
        {page==='collections' && <CollectionsPage wordsState={wordsState} collectionsState={collectionsState} go={go}
          key={create?'new':'list'} prefs={prefs} create={create} openId={selected} onRemoveCollection={removeCollection}/>}
        {page==='ai' && <AiExplainPage initial={query} addWord={wordsState.addWord}/>}
        {page==='flashcards' && <FlashcardsPage words={words} loading={loading} error={error}/>}
        {page==='quiz' && <QuizPage words={words} loading={loading} error={error}/>}
        {page==='settings' && <Preferences prefs={prefs} user={user} onLogout={onLogout} change={change}/>}
      </main>
    </div>
  </div>
}

export default function App() {
  const auth = useAuth()
  if (auth.loading) return <div className="status">Loading…</div>
  if (!auth.user) return <AuthPage auth={auth}/>
  return <MainApp user={auth.user} onLogout={auth.logout}/>
}
