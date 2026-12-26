import { useMemo, useState } from 'react'
import { ArrowLeft, Folder, Pencil, Plus, Trash2 } from 'lucide-react'
import CollectionModal from '../components/CollectionModal'
import VocabularyPage from './VocabularyPage'
import { KIND_ICONS, KIND_LABELS } from '../utils/collections'
import KindFilter from '../components/KindFilter'
export default function CollectionsPage({ wordsState, collectionsState, onRemoveCollection, openId, go, prefs, create }) {
  const { collections, loading, error, addCollection, editCollection } = collectionsState
  const setOpenId = id => go('collections',id)
  const [modal, setModal] = useState(create ? {collection:null} : null) // null | { collection: Collection | null }
  const [kind, setKind] = useState('all') // фильтр по типу: all | movie | series | book | game | other
  const opened = collections.find((c) => c.id === openId)
  // сколько коллекций каждого типа и какие из них показывать
  const kindCounts = {}
  for (const c of collections) kindCounts[c.kind] = (kindCounts[c.kind] ?? 0) + 1
  const shown = kind === 'all' ? collections : collections.filter((c) => c.kind === kind)
  // сколько слов в каждой коллекции
  const counts = useMemo(() => {
    const result = {}
    for (const word of wordsState.words) {
      if (word.collection_id) result[word.collection_id] = (result[word.collection_id] ?? 0) + 1
    }
    return result
  }, [wordsState.words])

  async function handleSave(data) {
    if (modal.collection) {
      await editCollection(modal.collection.id, data)
    } else {
      const created = await addCollection(data)
      setOpenId(created.id) // сразу открываем новую коллекцию
    }
    setModal(null)
  }

  async function handleDelete(collection) {
    const count = counts[collection.id] ?? 0
    const message =
      count > 0
       ? `Delete the collection "${collection.name}"? Its words (${count}) will remain in your dictionary.`
  : `Delete the collection "${collection.name}"?`
    if (!window.confirm(message)) return

    const ok = await onRemoveCollection(collection.id)
    if (ok) setOpenId(null)
  }

  return (
    <>
      {opened ? (
        <>
          <div className="collection-bar">
            <button className="icon-btn" onClick={() => setOpenId(null)} aria-label="Back" title="Back">
              <ArrowLeft size={18} />
            </button>
            <h2 className="collection-name">{opened.name}</h2>
            <div className="collection-actions">
              <button className="icon-btn edit" onClick={() => setModal({ collection: opened })} aria-label="Edit collection" title="Edit">
                <Pencil size={16} />
              </button>
              <button className="icon-btn del" onClick={() => handleDelete(opened)} aria-label="Delete collection" title="Delete">
                <Trash2 size={16} />
              </button>
            </div>
          </div>
          <VocabularyPage key={opened.id} prefs={prefs} go={go} {...wordsState} collections={collections} collectionId={opened.id} />
        </>
      ) : (
        <div className="collections">
          <div className="page-heading">
            <h1>Collections</h1>
            <span className="counter">{collections.length}</span>
            <button className="btn add" onClick={() => setModal({ collection: null })}>
              <Plus size={19} /> New collection
            </button>
          </div>

          {loading && <div className="status">Loading…</div>}
          {error && <div className="status error">{error}</div>}
          {!loading && !error && collections.length === 0 && (
            <div className="status">
         No collections yet. Create your first one, perhaps based on the title of a movie or book, and start adding words to it
            </div>
          )}
          {collections.length > 0 && (
            <KindFilter value={kind} onChange={setKind} total={collections.length} counts={kindCounts} />
          )}
          {collections.length > 0 && shown.length === 0 && (
            <div className="status">No collections in this category yet.</div>
          )}
          <div className="collection-grid">
            {shown.map((collection) => {
              const Icon = KIND_ICONS[collection.kind] ?? Folder
              return (
                <button key={collection.id} className="collection-card" onClick={() => setOpenId(collection.id)}>
                  <span className={'cover scene0 cover-'+collection.kind}/>
                  <span className={'category '+collection.kind}><Icon size={16}/>{KIND_LABELS[collection.kind]}</span>
                  <span className="collection-card-name">{collection.name}</span>
                  <span className="collection-card-meta">
                    {counts[collection.id] ?? 0} {counts[collection.id]===1?'word':'words'}
                  </span>
                </button>
              )
            })}
          </div>
        </div>
      )}

      {modal && (
        <CollectionModal collection={modal.collection} onSave={handleSave} onClose={() => {setModal(null); if (create) go("collections")}} />
      )}
    </>
  )
}