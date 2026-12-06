import { useEffect, useState } from 'react'
import { KIND_OPTIONS } from '../utils/collections'

const MESSAGES = {
  required: 'Обязательное поле',
  'too long': 'Слишком длинное значение',
  invalid: 'Недопустимое значение',
}

export default function CollectionModal({ collection, onSave, onClose }) {
  const [name, setName] = useState(collection?.name ?? '')
  const [kind, setKind] = useState(collection?.kind ?? 'movie')
  const [fields, setFields] = useState({})
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    const onKey = (e) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  async function submit(e) {
    e.preventDefault()
    setSaving(true)
    setError('')
    setFields({})
    try {
      await onSave({ name, kind })
    } catch (err) {
      setFields(err.fields ?? {})
      setError(Object.keys(err.fields ?? {}).length ? '' : err.message)
      setSaving(false)
    }
  }

  const fieldError = (field) =>
    fields[field] && <small className="field-error">{MESSAGES[fields[field]] ?? fields[field]}</small>

  return (
    <div className="modal open" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <form className="card" onSubmit={submit}>
        <h2>{collection ? 'Edit collection' : 'New collection'}</h2>

        <input
          className={fields.name ? 'invalid' : ''}
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Название фильма, сериала или книги"
          maxLength={100}
          autoFocus
        />
        {fieldError('name')}

        <select
          className={fields.kind ? 'invalid' : ''}
          value={kind}
          onChange={(e) => setKind(e.target.value)}
        >
          {KIND_OPTIONS.map((k) => (
            <option key={k.value} value={k.value}>{k.label}</option>
          ))}
        </select>
        {fieldError('kind')}

        {error && <small className="field-error">{error}</small>}

        <button className="btn" type="submit" disabled={saving}>Save</button>
        <button className="btn cancel" type="button" onClick={onClose}>Cancel</button>
      </form>
    </div>
  )
}