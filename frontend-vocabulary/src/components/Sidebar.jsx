import { pages } from '../utils/navigation'
import { LogOut, X, Plus } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { KIND_ICONS } from '../utils/collections'
import InstallApp from './InstallApp'

export function Brand() {
  return <div className="brand"><img src="/favicon.svg" alt="" width="36" height="36"/>Vocabulary<span>PAL</span></div>
}

export default function Sidebar({ open, page, go, close, user, words, collections, onLogout, selected }) {
  const pane = useRef(null)
  useEffect(() => {
    if (!open) return
    const before = document.activeElement
    pane.current.querySelector('.close').focus()
    const key = e => {
      if (e.key === 'Escape') close()
      if(e.key === 'Tab'){
        const nodes = [...pane.current.querySelectorAll('button')].filter(b => b.offsetWidth)
        const first = nodes[0], last = nodes.at(-1)
        if (e.shiftKey && document.activeElement === first) {e.preventDefault(); last.focus()}
        if (!e.shiftKey && document.activeElement === last) {e.preventDefault(); first.focus()}
      }
    }
    window.addEventListener('keydown',key)
    return () => {window.removeEventListener('keydown',key);before?.focus()}
  },[open,close])
  const counts = {vocabulary:words.length, favorites:words.filter(w=>w.is_favorite).length,collections:collections.length}
  function link(id) {
    const [name,Icon]=pages[id]
    return <button key={id} className={'nav-item '+id} onClick={()=>go(id)} aria-current={page===id&&!selected?'page':undefined}>
      <Icon size={18}/>{name}{counts[id]!=null && <small>{counts[id]}</small>}</button>
  }
  return <>
    {open && <div className="overlay" onClick={close}/>}
    <aside ref={pane} aria-label="Navigation" className={'sidebar'+(open?' open':'')}>
      <div className="sidebar-head"><Brand/><button className="close icon-btn" onClick={close} aria-label="Close menu"><X/></button></div>
      <nav>
        <div className="nav-title">Library</div>
        {['vocabulary','favorites','collections'].map(link)}
        <div className="nav-title">Study</div>
        {['flashcards','quiz','ai'].map(link)}
        <div className="nav-title shelf">My collections<button onClick={()=>go('collections',null,true)} aria-label="New collection" title="New collection"><Plus size={16}/></button></div>
        {collections.slice(0,4).map(c=>{
          const Icon=KIND_ICONS[c.kind] || Folders
          return <button className={'nav-item shortcut '+c.kind} onClick={()=>go('collections',c.id)}
             key={c.id} aria-current={selected===c.id?'page':undefined} title={c.name}><Icon size={17}/><span>{c.name}</span></button>
        })}
        {!collections.length && <button className="nav-item" onClick={()=>go('collections',null,true)}>Create a collection</button>}
        {collections.length>4 && <button className="see-all" onClick={()=>go('collections')}>View all collections</button>}
      </nav>
      <div className="sidebar-foot">
        {link('import')}{link('settings')}
        <div className="identity"><span className="avatar">{user.email[0].toUpperCase()}</span>
          <button title={user.email} onClick={()=>go('settings')}>{user.email.split('@')[0]}</button>
          <button title="Sign out" className="icon-btn" onClick={onLogout} aria-label="Sign out"><LogOut size={17}/></button>
        </div>
      </div>
    </aside>
  </>
}

export function Preferences({ user, onLogout, prefs, change }) {
  return <div className="preferences panel">
    <h2>Display</h2>
    {Object.entries({daily:'Show the daily word', compact:'Compact word list', levels:'Show CEFR levels in the list'}).map(([k,text])=>
      <label key={k}>{text}<input type="checkbox" role="switch" checked={prefs[k]} onChange={()=>change(k)}/></label>)}
    <p>These settings apply to this browser.</p>
    <h2>Account</h2>
    <div className="account"><span>{user.email}</span><button className="btn cancel" onClick={onLogout}><LogOut size={16}/> Sign out</button></div>
    <InstallApp/>
  </div>
}
