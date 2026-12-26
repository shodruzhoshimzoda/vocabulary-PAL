import { useState } from 'react'
import { Check, Plus, Sparkles } from 'lucide-react'
import { explainWord } from '../api'
import { formatInfo } from '../utils/formatInfo'
import LevelBadge from '../components/LevelBadge'
export default function AiExplainPage({ addWord, initial }) {
  const [text, setText] = useState(initial || '')
  const [result, setResult] = useState(null)
  const [loading, setLoading] = useState(false)
  const [adding, setAdding] = useState(false)
  const [added, setAdded] = useState(false)
  const [error, setError] = useState('')

  async function submit(e) {
    e.preventDefault()
    const query = text.trim()
    if (!query) return

    setLoading(true)
    setError('')
    setResult(null)
    setAdded(false)
    try {
      setResult(await explainWord(query))
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  async function add() {
    setAdding(true)
    setError('')
    try {
      await addWord({
        en: result.headword || text.trim(),
        ru: result.translation,
        info: formatInfo(result),
        level: result.level,
      })
      setAdded(true)
    } catch (err) {
      setError(err.message)
    } finally {
      setAdding(false)
    }
  }

  const inDictionary = result?.in_dictionary || added

  return (
    <div className="ai-page">
      <div className="ai-intro">
        <h2>Explore a word or phrase</h2>
        <p>Get the meaning, usage notes and examples in context.</p>
      <form className="ai-form" onSubmit={submit}>
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="Try “to figure out”" aria-label="English word or phrase" disabled={loading || adding}
          maxLength={100}
          autoFocus
        />
        <button className="btn ai" type="submit" disabled={loading || adding || !text.trim()}>
          {loading ? (
            'Thinking…'
          ) : (
            <>
              <Sparkles size={18} /> Explain
            </>
          )}
        </button>
      </form>
      {!result && !loading && <div className="suggestions">{['serendipity','come across','resilient'].map(word=><button key={word} onClick={()=>setText(word)}>{word}</button>)}</div>}
      </div>

      {error && <div className="ai-error">{error}</div>}

      {result && (
        <article className="ai-card">
          <div className="ai-card-head">
            <div>
              <h2 className="ai-word">{result.headword || text.trim()}</h2>
              <p className="ai-translation">{result.translation}</p>
            </div>
                     <LevelBadge level={result.level} />
          </div>

          {inDictionary ? (
            <div className="ai-dict yes">
              <Check size={16} />
              {added ? 'Saved to vocabulary' : 'Already in your vocabulary'}
            </div>
          ) : (
            <div className="ai-dict no">

              <button className="btn" type="button" onClick={add} disabled={adding}>
                <Plus size={16} /> {adding ? 'Adding…' : 'Add to vocabulary'}
              </button>
            </div>
          )}

          {result.explanation && <section>
            <h3>When to use it</h3>
            <p>{result.explanation}</p>
          </section>}

          {result.nuances?.length > 0 && (
            <section>
              <h3>Nuances</h3>
              <ul>
                {result.nuances.map((n, i) => (
                  <li key={i}>{n}</li>
                ))}
              </ul>
            </section>
          )}

          {result.synonyms?.length > 0 && (
            <section>
              <h3>Synonyms</h3>
              <ul>
                {result.synonyms.map((s) => (
                  <li key={s.word}>
                    <b>{s.word}</b>
                    {s.note && ` — ${s.note}`}
                  </li>
                ))}
              </ul>
            </section>
          )}

          {result.examples?.length > 0 && <section>
            <h3>Examples</h3>
            <ul className="ai-examples">
              {result.examples?.map((example, i) => (
                <li key={i}>{example}</li>
              ))}
            </ul>
          </section>}
        </article>
      )}
    </div>
  )
}