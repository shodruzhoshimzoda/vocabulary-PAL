import { useEffect, useRef, useState } from 'react'
import { ChevronLeft, ChevronRight, Ellipsis, Folder, Pencil, Sparkles, Star, Sun, Trash2, Volume2, X } from 'lucide-react'
import LevelBadge from './LevelBadge'
import { KIND_ICONS } from '../utils/collections'

function Voice({text}) {
  const [failed,setFailed]=useState(false)
  const [speaking,setSpeaking]=useState(false)
  if(!window.speechSynthesis) return null
  function play(){
    speechSynthesis.cancel()
    if(speaking){ setSpeaking(false);return }
    const line=new SpeechSynthesisUtterance(text)
    line.lang='en-US'
    line.rate=.9
    line.onend=()=>setSpeaking(false)
    line.onerror=e=>{setSpeaking(false);if(!['canceled','interrupted'].includes(e.error)) setFailed(true)}
    setFailed(false)
    setSpeaking(true)
    speechSynthesis.speak(line)
  }
  return <><button className={'voice icon-btn'+(speaking?' playing':'')} onClick={play} aria-label={'Pronounce '+text} title="Listen"><Volume2 size={19}/></button>
    {failed && <small role="alert">Voice unavailable</small>}</>
}

function sections(info=''){
  const result={meaning:[],notes:[],synonyms:[],examples:[]}
  for(const line of (info||'').split(/\r?\n/).filter(s=>s.trim())){
    const match=line.match(/^(Example|Note|Synonyms?):\s*(.+)$/)
    if(!match) result.meaning.push(line)
    else result[match[1]==='Example'?'examples':match[1]==='Note'?'notes':'synonyms'].push(match[2])
  }
  return result
}

export function DailyWord({ words, show }) {
  const [shift, setShift]=useState(0)
  const [day]=useState(()=>{
    const now=new Date()
    return Date.UTC(now.getFullYear(),now.getMonth(),now.getDate())/86400000
  })
  const idx=((day+shift)%words.length + words.length)%words.length
  const word=words[idx]
  const example=sections(word.info).examples[0]
  return <section className={'feature scene'+(Math.abs(shift)%4)} aria-label="Daily word">
    <div className="feature-copy" aria-live="polite">
      <div className="eyebrow"><Sun size={17}/>{shift===0?'Word of the day':'From your vocabulary'}</div>
      <div className="featured-term">
        <button onClick={()=>show(word.id)} title="View word" className={word.en.length>19?'long':''}>{word.en}</button>
        <Voice text={word.en} key={word.id}/>
      </div>
      <div className="featured-ru" lang="ru">{word.ru}</div>
      {example && <p title={example}>“{example}”</p>}
    </div>
    {words.length>1 && <div className="feature-nav">{[-1,1].map(n=>{
      const Icon=n<0?ChevronLeft:ChevronRight
      return <button className="icon-btn" key={n} aria-label={n<0?'Previous word':'Next word'} onClick={()=>setShift((shift+n)%words.length)}><Icon size={18}/></button>
    })}</div>}
  </section>
}

function Favorite({word,toggle}){
  return <button className="icon-btn favorite" onClick={toggle} aria-label={'Favorite '+word.en} aria-pressed={word.is_favorite}
    title={word.is_favorite?'Remove from favorites':'Add to favorites'}><Star size={17} fill={word.is_favorite?'currentColor':'none'}/></button>
}

export function WordDetails({word,collection,close,favorite,edit,remove,explain}){
  const ref=useRef(null)
  useEffect(()=>{const dialog=ref.current; dialog.showModal(); return ()=>dialog.close()},[])
  const info=sections(word.info)
  return <dialog className="detail" ref={ref} onCancel={close} aria-label={word.en} onClick={e=>{if(e.target===e.currentTarget)close()}}>
    <div className="detail-body">
      <div className="detail-meta"><LevelBadge level={word.level}/><span>{collection?.name || 'Vocabulary'}</span>
        <Favorite word={word} toggle={favorite}/><button className="icon-btn" aria-label="Close" onClick={close}><X size={20}/></button></div>
      <div className="featured-term"><h2>{word.en}</h2><Voice text={word.en}/></div>
      <p className="ai-translation" lang="ru">{word.ru}</p>
      <div className="detail-tools">
        <button className="btn cancel" onClick={edit}><Pencil size={15}/> Edit</button>
        <button className="btn ai" onClick={explain}><Sparkles size={16}/> AI Explain</button>
        <button className="icon-btn del" aria-label="Delete word" title="Delete word" onClick={remove}><Trash2 size={17}/></button>
      </div>
      {!word.info && <p className="soft">Edit this word to add notes or examples.</p>}
      {[['meaning',info.examples.length||info.notes.length?'When to use it':'Notes'],['notes','Nuances'],['synonyms','Synonyms'],['examples','Examples']].map(([k,title])=>
        info[k].length>0 && <section key={k} className={k}><h3>{title}</h3>{info[k].map((s,i)=><p key={i}>{s}</p>)}</section>)}
    </div>
  </dialog>
}
export default function WordRow({word,collection,show,onFavorite}){
  const Icon = KIND_ICONS[collection?.kind] || Folder
  return <div className="word-row">
    <Favorite word={word} toggle={onFavorite}/>
    <button className="word-main" onClick={show}>
      <strong>{word.en}</strong>
      <span lang="ru">{word.ru}</span>
      <span className="level-col">{word.level?<LevelBadge level={word.level}/>: '—'}</span>
      <span className={'source '+collection?.kind}>{collection ? <><Icon size={15}/><span>{collection.name}</span></>:'—'}</span>
    </button>
    <button className="icon-btn more" title="Word details and actions" aria-label={'Actions for '+word.en} onClick={show}><Ellipsis size={19}/></button>
  </div>
}
