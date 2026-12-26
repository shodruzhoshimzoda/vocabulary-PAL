import { useState } from 'react'
import EditorDialog from './EditorDialog'
import { explainWord } from '../api'
import { Sparkles } from 'lucide-react'
import { formatInfo } from '../utils/formatInfo'

const MESSAGES = {
  required: 'Required field',
  'too long': 'Value is too long',
   invalid: 'Invalid value',
  'not found': 'Collection not found',

}

const LEVELS = ['A1', 'A2', 'B1', 'B2', 'C1', 'C2']

export default function WordModal({ word, onSave, onClose, collections = [], defaultCollectionId = null, words = [] }) {
  const [en, setEn] = useState(word?.en ?? '')
  const [ru, setRu] = useState(word?.ru ?? '')
  const [info, setInfo] = useState(word?.info ?? '')
  const [level, setLevel] = useState(word?.level ?? '')
  const [collectionId, setCollectionId] = useState(word?.collection_id ?? defaultCollectionId ?? '')
  const [fields, setFields] = useState({})
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const [generating, setGenerating] = useState(false)


    // при добавлении нового слова проверяем, нет ли такого в словаре
  function confirmDuplicate() {
    const name = en.trim().toLowerCase()
    const duplicate = name && words.find((w) => w.en.trim().toLowerCase() === name)
    if (!duplicate) return true

    const collection = collections.find((c) => c.id === duplicate.collection_id)
    const place = collection ? ` (collection "${collection.name}")` : ''
    return window.confirm(`The word "${duplicate.en}" already exists in your dictionary: ${duplicate.ru}${place}.\nAdd it again?`)
  }

  async function submit(e) {
    e.preventDefault()
    if (!word && !confirmDuplicate()) return
    setSaving(true)
    setError('')
    setFields({})
    try {
           await onSave({ en, ru, info, level, collection_id: collectionId || null })
    } catch (err) {
      setFields(err.fields ?? {})
      setError(Object.keys(err.fields ?? {}).length ? '' : err.message)
      setSaving(false)
    }
  }

  async function generate() {
    if (!en.trim()) {
      setFields({ en: 'required' })
      return
    }
    setGenerating(true)
    setError('')
    setFields({})
    try {
      const result = await explainWord(en, ru)
      if (!ru.trim()) setRu(result.translation)
      if (!info.trim() || window.confirm("Replace your notes with the AI explanation?")) setInfo(formatInfo(result))
      setLevel(result.level)
    } catch (err) {
      setError(err.message)
    } finally {
      setGenerating(false)
    }
  }

  const fieldError = (name) =>
    fields[name] && <small className="field-error">{MESSAGES[fields[name]] ?? fields[name]}</small>

  return (
    <EditorDialog label="Word editor" onClose={onClose}>
      <form className="card" onSubmit={submit}>
        <h2>{word ? 'Edit word' : 'Add word'}</h2>

        <input
          className={fields.en ? 'invalid' : ''}
          value={en}
          onChange={(e) => setEn(e.target.value)}
          aria-label="English" placeholder="English word or phrase" maxLength={100}
          autoFocus
        />
        {fieldError('en')}

        <input
          className={fields.ru ? 'invalid' : ''}
          value={ru}
          onChange={(e) => setRu(e.target.value)}
          aria-label="Russian" placeholder="Russian translation" maxLength={100}
        />
        {fieldError('ru')}

        <button className="btn ai" type="button" onClick={generate} disabled={generating || saving}>
                    {generating ? 'Generating…' : (
            <>
              <Sparkles size={18} /> Generate with AI
            </>
          )}
        </button>

        <select
          aria-label="Level" className={fields.level ? 'invalid' : ''}
          value={level}
          onChange={(e) => setLevel(e.target.value)}
        >
          <option value="">Level (CEFR)</option>
          {LEVELS.map((l) => (
            <option key={l} value={l}>{l}</option>
          ))}
        </select>
        {fieldError('level')}
          {collections.length > 0 && (
          <select
            aria-label="Collection" className={fields.collection_id ? 'invalid' : ''}
            value={collectionId}
            onChange={(e) => setCollectionId(e.target.value)}
          >
            <option value="">No collection</option>
            {collections.map((c) => (
              <option key={c.id} value={c.id}>{c.name}</option>
            ))}
          </select>
        )}
        {fieldError('collection_id')}
        <textarea
          className={fields.info ? 'invalid' : ''}
          value={info}
          onChange={(e) => setInfo(e.target.value)}
          rows={5} aria-label="Notes" maxLength={2000}
          placeholder="Notes or AI explanation (optional)"
        />
        {fieldError('info')}

        {error && <small className="field-error">{error}</small>}

        <button className="btn" type="submit" disabled={saving || generating}>Save</button>
        <button className="btn cancel" type="button" onClick={onClose}>Cancel</button>
      </form>
    </EditorDialog>
  )
}