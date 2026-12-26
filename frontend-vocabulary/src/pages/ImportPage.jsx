
import { useState } from 'react'
import { Download, FileJson, Upload } from 'lucide-react'
import { importWords } from '../api'
import { buildExport, downloadJson, MAX_IMPORT_WORDS, parseImport } from '../utils/importWords'

const REASONS = {
  required: 'required field',
  'too long': 'value is too long',
  invalid: 'invalid value',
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
    e.target.value = '' // Allows the same file to be selected again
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
      await onImported() // Refresh the word and collection lists
    } catch (err) {
      setError(
        err.fields?.words === 'too many'
          ? `Too many words in one file. Maximum allowed: ${MAX_IMPORT_WORDS}`
          : err.message,
      )
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="import-page">
      <form className="import-box" onSubmit={submit}>
        <h2>Import Words</h2>

        <p>
          Choose a JSON file or paste your data below.
          The file must contain an array of words or an object
          with the structure <code>{'{"words": [...]}'}</code>.
        </p>

        <details><summary>File format and example</summary>
        <pre className="code-block">{EXAMPLE}</pre>

        <ul>
          <li>
            <code>en</code> and <code>ru</code> are required.
            All other fields are optional.
          </li>
          <li>
            <code>level</code>: A1, A2, B1, B2, C1, or C2.
          </li>
          <li>
            <code>collection</code>: Collection name.
            If it does not exist, a new collection will be created.
          </li>
          <li>
            <code>collection_kind</code>: movie, series, book, game,
            or other (for new collections).
          </li>
          <li>
            Words are imported in the order they appear in the file.
            The last imported word will appear at the top of the list.
            Maximum: {MAX_IMPORT_WORDS} words.
          </li>
        </ul></details>

        <div className="import-row">
          <label className="btn cancel file-btn">
            <Upload size={18} /> Choose File
            <input
              type="file"
              accept=".json,application/json"
              onChange={pickFile}
            />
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
          <select
            className="import-select"
            value={duplicates}
            onChange={(e) => setDuplicates(e.target.value)}
          >
            <option value="skip">
              If a word already exists: Skip
            </option>
            <option value="add">
              If a word already exists: Import Anyway
            </option>
          </select>

          <button
            className="btn"
            type="submit"
            disabled={loading || !text.trim()}
          >
            {loading ? 'Importing…' : 'Import'}
          </button>
        </div>

        {error && (
          <div className="import-error">{error}</div>
        )}
      </form>

      {result && (
        <section className="import-box">
          <h2>Import Results</h2>

          <ul>
            <li>
              Successfully imported: <b>{result.created}</b>
            </li>
            <li>
              Skipped (already in dictionary): <b>{result.skipped}</b>
            </li>
            {result.collections_created > 0 && (
              <li>
                Collections created: <b>{result.collections_created}</b>
              </li>
            )}
            <li>
              Failed: <b>{result.failed.length}</b>
            </li>
          </ul>

          {result.failed.length > 0 && (
            <>
              <h3>Words That Could Not Be Imported</h3>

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
        <h2>Export Words</h2>

        <p>
          Download all your words ({words.length}) as a JSON file.
          This file serves as a backup and can be imported back
          into your dictionary at any time.
        </p>

        <div className="import-row">
          <button
            className="btn cancel"
            type="button"
            disabled={words.length === 0}
            onClick={() =>
              downloadJson(
                'vocabulary-pal-words.json',
                buildExport(words, collections)
              )
            }
          >
            <Download size={18} /> Download JSON
          </button>
        </div>
      </section>
    </div>
  )
}
