import { useState } from 'react'
import { Download, FileJson, Upload } from 'lucide-react'
import { importWords } from '../api'
import { buildExport, downloadJson, MAX_IMPORT_WORDS, parseImport } from '../utils/importWords'

const REASONS = {
  required: 'обязательное поле',
  'too long': 'слишком длинное значение',
  invalid: 'недопустимое значение',
}

const EXAMPLE = `[
  { "en": "dream", "ru": "сон", "level": "B1", "collection": "Inception" },
  {
    "en": "quest",
    "ru": "задание",
    "info": "Задача в игре.\\nExample: I finished the quest.",
    "collection": "The Witcher 3",
    "collection_kind": "game",
    "is_favorite": true
  }
]`

function describeFields(fields) {
  return Object.entries(fields)
    .map(([field, reason]) => `${field}: ${REASONS[reason] ?? reason}`)
    .join(', ')
}

export default function ImportPage({ words, collections, onImported }) {
  const [text, setText] = useState('')
  const [fileName, setFileName] = useState('')
  const [duplicates, setDuplicates] = useState('skip')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState(null)

  async function pickFile(e) {
    const file = e.target.files?.[0]
    if (!file) return
    setText(await file.text())
    setFileName(file.name)
    setResult(null)
    setError('')
    e.target.value = '' // чтобы тот же файл можно было выбрать ещё раз
  }

  async function submit(e) {
    e.preventDefault()
    setError('')
    setResult(null)

    let items
    try {
      items = parseImport(text)
    } catch (err) {
      setError(err.message)
      return
    }

    setLoading(true)
    try {
      setResult(await importWords({ words: items, duplicates }))
      await onImported() // обновляем списки слов и коллекций
    } catch (err) {
      setError(
        err.fields?.words === 'too many'
          ? `Слишком много слов в одном файле, максимум ${MAX_IMPORT_WORDS}`
          : err.message,
      )
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="import-page">
      <form className="import-box" onSubmit={submit}>
        <h2>Import words</h2>
        <p>
          Выбери файл JSON или вставь текст ниже. Нужен массив слов или объект <code>{'{"words": [...]}'}</code>.
        </p>

        <pre className="code-block">{EXAMPLE}</pre>
        <ul>
          <li><code>en</code> и <code>ru</code> обязательны, остальное можно не указывать</li>
          <li><code>level</code>: A1, A2, B1, B2, C1 или C2</li>
          <li><code>collection</code>: название коллекции; если такой ещё нет, она создастся</li>
          <li><code>collection_kind</code>: movie, series, book, game или other (для новой коллекции)</li>
          <li>Слова добавляются в порядке файла: последнее окажется в списке сверху. Максимум {MAX_IMPORT_WORDS} слов</li>
        </ul>

        <div className="import-row">
          <label className="btn cancel file-btn">
            <Upload size={18} /> Choose file
            <input type="file" accept=".json,application/json" onChange={pickFile} />
          </label>
          {fileName && (
            <span className="file-name">
              <FileJson size={16} /> {fileName}
            </span>
          )}
        </div>

        <textarea
          className="import-textarea"
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder='[{ "en": "apple", "ru": "яблоко" }]'
          spellCheck={false}
        />

        <div className="import-row">
          <select className="import-select" value={duplicates} onChange={(e) => setDuplicates(e.target.value)}>
            <option value="skip">Если слово уже есть: пропустить</option>
            <option value="add">Если слово уже есть: добавить ещё раз</option>
          </select>
          <button className="btn" type="submit" disabled={loading || !text.trim()}>
            {loading ? 'Importing…' : 'Import'}
          </button>
        </div>

        {error && <div className="import-error">{error}</div>}
      </form>

      {result && (
        <section className="import-box">
          <h2>Результат</h2>
          <ul>
            <li>Добавлено: <b>{result.created}</b></li>
            <li>Пропущено (уже есть в словаре): <b>{result.skipped}</b></li>
            {result.collections_created > 0 && <li>Создано коллекций: <b>{result.collections_created}</b></li>}
            <li>С ошибками: <b>{result.failed.length}</b></li>
          </ul>
          {result.failed.length > 0 && (
            <>
              <h3>Что не импортировалось</h3>
              <ul className="import-failed">
                {result.failed.map((f) => (
                  <li key={f.index}>
                    #{f.index}
                    {f.en ? ` "${f.en}"` : ''}: {describeFields(f.fields)}
                  </li>
                ))}
              </ul>
            </>
          )}
        </section>
      )}

      <section className="import-box">
        <h2>Export words</h2>
        <p>
          Скачай все свои слова ({words.length}) в формате JSON: это резервная копия, а файл можно импортировать обратно.
        </p>
        <div className="import-row">
          <button
            className="btn cancel"
            type="button"
            disabled={words.length === 0}
            onClick={() => downloadJson('vocabulary-pal-words.json', buildExport(words, collections))}
          >
            <Download size={18} /> Download JSON
          </button>
        </div>
      </section>
    </div>
  )
}