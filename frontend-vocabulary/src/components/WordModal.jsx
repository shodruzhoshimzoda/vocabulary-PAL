import { useEffect, useState } from 'react'

const MESSAGES = {
  required: 'Обязательное поле',
  'too long': 'Слишком длинное значение',
}

export default function WordModal({ word, onSave, onClose }) {
  const [en, setEn] = useState(word?.en ?? '')
  const [ru, setRu] = useState(word?.ru ?? '')
  const [info, setInfo] = useState(word?.info ?? '')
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
      await onSave({ en, ru, info })
    } catch (err) {
      setFields(err.fields ?? {})
      setError(Object.keys(err.fields ?? {}).length ? '' : err.message)
      setSaving(false)
    }
  }

  const fieldError = (name) =>
    fields[name] && <small className="field-error">{MESSAGES[fields[name]] ?? fields[name]}</small>

  return (
    <div className="modal open" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <form className="card" onSubmit={submit}>
        <h2>{word ? 'Edit word' : 'Add word'}</h2>

        <input
          className={fields.en ? 'invalid' : ''}
          value={en}
          onChange={(e) => setEn(e.target.value)}
          placeholder="English - apple"
          autoFocus
        />
        {fieldError('en')}

        <input
          className={fields.ru ? 'invalid' : ''}
          value={ru}
          onChange={(e) => setRu(e.target.value)}
          placeholder="Russian - яблоко"
        />
        {fieldError('ru')}

        <textarea
          className={fields.info ? 'invalid' : ''}
          value={info}
          onChange={(e) => setInfo(e.target.value)}
          rows={3}
          placeholder="Info / AI explanation (необязательно)"
        />
        {fieldError('info')}

        {error && <small className="field-error">{error}</small>}

        <button className="btn" type="submit" disabled={saving}>Save</button>
        <button className="btn cancel" type="button" onClick={onClose}>Cancel</button>
      </form>
    </div>
  )
}