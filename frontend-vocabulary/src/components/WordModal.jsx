import { useEffect, useState } from 'react'
import { explainWord } from '../api'
import { Sparkles } from 'lucide-react'

const MESSAGES = {
  required: 'Обязательное поле',
  'too long': 'Слишком длинное значение',
  invalid: 'Недопустимое значение',
}

const LEVELS = ['A1', 'A2', 'B1', 'B2', 'C1', 'C2']

// Собирает текст для поля Info в формате, который раскрашивает WordRow:
// первая строка - объяснение, затем строки "Example: ..."
function formatInfo({ explanation, examples }) {
  return [explanation, ...examples.map((e) => `Example: ${e}`)].join('\n')
}

export default function WordModal({ word, onSave, onClose }) {
  const [en, setEn] = useState(word?.en ?? '')
  const [ru, setRu] = useState(word?.ru ?? '')
  const [info, setInfo] = useState(word?.info ?? '')
  const [level, setLevel] = useState(word?.level ?? '')
  const [fields, setFields] = useState({})
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const [generating, setGenerating] = useState(false)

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
      await onSave({ en, ru, info, level })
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
      setInfo(formatInfo(result))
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

        <button className="btn ai" type="button" onClick={generate} disabled={generating || saving}>
                    {generating ? 'Generating…' : (
            <>
              <Sparkles size={18} /> Generate with AI
            </>
          )}
        </button>

        <select
          className={fields.level ? 'invalid' : ''}
          value={level}
          onChange={(e) => setLevel(e.target.value)}
        >
          <option value="">Level (CEFR)</option>
          {LEVELS.map((l) => (
            <option key={l} value={l}>{l}</option>
          ))}
        </select>
        {fieldError('level')}

        <textarea
          className={fields.info ? 'invalid' : ''}
          value={info}
          onChange={(e) => setInfo(e.target.value)}
          rows={6}
          placeholder="Info / AI explanation (необязательно)"
        />
        {fieldError('info')}

        {error && <small className="field-error">{error}</small>}

        <button className="btn" type="submit" disabled={saving || generating}>Save</button>
        <button className="btn cancel" type="button" onClick={onClose}>Cancel</button>
      </form>
    </div>
  )
}