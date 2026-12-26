import { useEffect, useRef, useState } from 'react'
import { ArrowDownWideNarrow, ArrowUpDown, ChevronDown, ListFilter, Plus, Search, X, Layers3 } from 'lucide-react'
import WordRow, { DailyWord, WordDetails } from '../components/WordRow'
import WordModal from '../components/WordModal'
import Pagination from '../components/Pagination'

const PAGE_SIZE = 30
const levels=['A1','A2','B1','B2','C1','C2']

export default function VocabularyPage({
  words, loading, error, addWord, editWord, removeWord, toggleFavorite, go, prefs,
  favoritesOnly=false, collections=[], collectionId=null,
}) {
  const [openId, setOpenId] = useState(null)
  const [modal, setModal] = useState(null)
  const [search, setSearch] = useState('')
  const [level,setLevel]=useState('')
  const [order,setOrder]=useState('Newest')
  const [page, setPage] = useState(1)
  const searchBox=useRef(null)
  const term = search.trim().toLowerCase()
  const sources = new Map(collections.map(c=>[c.id,c]))
  const base = words.filter(w=>(!favoritesOnly || w.is_favorite) && (!collectionId||w.collection_id===collectionId))
  const visible = base.filter(w=>(!term || w.en.toLowerCase().includes(term) || w.ru.toLowerCase().includes(term)) && (!level || w.level===level))
  if(order==='Oldest') visible.reverse()
  if(order==='A–Z' || order==='Z–A') visible.sort((a,b)=>a.en.localeCompare(b.en,'en')*(order==='A–Z'?1:-1))
  if(order==='Level') visible.sort((a,b)=>(a.level||'Z').localeCompare(b.level||'Z'))
  const totalPages = Math.max(1, Math.ceil(visible.length / PAGE_SIZE))
  const currentPage = Math.min(page, totalPages)
  const start = (currentPage - 1) * PAGE_SIZE
  const selected=words.find(w=>w.id===openId)
  const main=!favoritesOnly&&!collectionId
  function reset(){setSearch('');setLevel('');setPage(1)}
  useEffect(()=>{
    function focus(e){
      if (e.key==='/' && !e.ctrlKey && !e.metaKey && !e.altKey && !document.querySelector('.modal,dialog[open],.sidebar.open') && !e.target.closest('input,textarea,select,[contenteditable]')) {
        e.preventDefault();searchBox.current?.focus()
      }
    }
    window.addEventListener('keydown',focus)
    return ()=>window.removeEventListener('keydown',focus)
  },[])
  async function handleSave(data) {
    if(modal.word) await editWord(modal.word.id,data)
    else { await addWord(data); reset();setOrder('Newest') }
    setModal(null)
  }
  async function handleDelete(word) {
    if (window.confirm('Delete “'+word.en+'” from your vocabulary?') && await removeWord(word.id)) setOpenId(null)
  }
  const edit=word=>{setOpenId(null);setModal({word})}
  return <>
    <header className={'page-heading'+(collectionId?' nested':'')}>
      {!collectionId && <h1>{favoritesOnly?'Favorites':'Vocabulary'}</h1>}
      {!loading && <span className="counter">{base.length} {base.length===1?'word':'words'}</span>}
      <div className="heading-actions">
        {main && base.length>0 && <button className="btn cancel practice" onClick={()=>go('flashcards')}><Layers3 size={17}/> Practice</button>}
        {!favoritesOnly && <button className="btn add" onClick={()=>edit(null)}><Plus size={19}/> Add word</button>}
      </div>
    </header>
    {main && !loading && base.length>0 && prefs.daily && <DailyWord words={base} show={setOpenId}/>}
    {!loading && !error && !base.length && (main?<section className="feature intro scene0"><div className="feature-copy">
      <h2>Your first word</h2><p>Save a word from a book, a film or a conversation.</p>
      <button className="btn" onClick={()=>edit(null)}><Plus size={17}/> Add a word</button></div></section>:
      <div className="status">{favoritesOnly?'Star a word in Vocabulary to see it here.':'No words yet for this collection'}</div>)}
    {loading && <div className="status">Loading words…</div>}
    {error && <div className="status error">{error}</div>}
    {base.length>0 && <>
      <div className="toolbar">
        <div className="pal-search"><Search size={18}/><input ref={searchBox} autoCapitalize="none" placeholder="Search words or translations" aria-label="Search words"
          value={search} onChange={e=>{setSearch(e.target.value);setPage(1)}}/>
          {search?<button className="icon-btn" onClick={()=>{setSearch('');setPage(1)}} aria-label="Clear search"><X size={17}/></button>:<kbd>/</kbd>}
        </div>
        <label className={'select-box'+(level?' filtered':'')}><ListFilter size={17}/><span>{level||'All levels'}</span><ChevronDown size={14}/>
          <select aria-label="Filter by level" value={level} onChange={e=>{setLevel(e.target.value);setPage(1)}}>
            <option value="">All levels</option>{levels.map(l=><option key={l}>{l}</option>)}
          </select></label>
        <label className="select-box"><ArrowDownWideNarrow size={17}/><span>{order}</span><ChevronDown size={14}/>
          <select aria-label="Sort words" value={order} onChange={e=>{setOrder(e.target.value);setPage(1)}}>
            {['Newest','Oldest','A–Z','Z–A','Level'].map(l=><option key={l}>{l}</option>)}
          </select></label>
      </div>
      <div className={'word-list'+(!prefs.levels?' hide-levels':'')}>
        <div className="list-head"><button onClick={()=>{setOrder(order==='A–Z'?'Z–A':'A–Z');setPage(1)}}>English <ArrowUpDown size={13}/></button>
          <span>Russian</span><span className="level-col">Level</span><span className="source">Collection</span></div>
        {!visible.length && <div className="status">No matching words.<button className="reset" onClick={reset}>Reset filters</button></div>}
        {visible.slice(start,start+PAGE_SIZE).map(w=><WordRow key={w.id} word={w} collection={sources.get(w.collection_id)}
          show={()=>setOpenId(w.id)} onFavorite={()=>toggleFavorite(w)}/>)}
      </div>
      <div className="list-end">
        <span>{visible.length ? (start+1)+'–'+Math.min(start+PAGE_SIZE,visible.length)+' of ':''}{visible.length} {visible.length===1?'word':'words'}</span>
        <Pagination page={currentPage} totalPages={totalPages} onChange={p=>{setPage(p);searchBox.current.scrollIntoView({block:'start'})}}/>
      </div>
    </>}
    {selected && <WordDetails word={selected} collection={sources.get(selected.collection_id)} close={()=>setOpenId(null)}
      favorite={()=>toggleFavorite(selected)} edit={()=>edit(selected)} remove={()=>handleDelete(selected)} explain={()=>go('ai',null,false,selected.en)}/>}
    {modal && <WordModal word={modal.word} collections={collections} defaultCollectionId={collectionId}
      onSave={handleSave} onClose={()=>setModal(null)} words={words}/>}
  </>
}
