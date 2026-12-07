import { useState } from 'react'
import { ChevronRight } from 'lucide-react'
import { buildQuestion, countUniqueTranslations } from '../utils/quiz'
import LevelBadge from '../components/LevelBadge'
function Quiz({ words }) {
  const [hard, setHard] = useState(true)
  const [question, setQuestion] = useState(() => buildQuestion(words, null, true))
  const [pickedId, setPickedId] = useState(null)
  const [score, setScore] = useState({ right: 0, total: 0 })

  const answered = pickedId !== null
  const explanation = question.word.info?.split('\n')[0]

  function choose(option) {
    if (answered) return
    setPickedId(option.id)
    setScore((s) => ({ right: s.right + (option.correct ? 1 : 0), total: s.total + 1 }))
  }

  function next() {
    setQuestion(buildQuestion(words, question.word.id, hard))
    setPickedId(null)
  }

  function changeDifficulty(value) {
    setHard(value)
    setQuestion(buildQuestion(words, question.word.id, value))
    setPickedId(null)
  }

  function optionClass(option) {
    if (!answered) return 'option'
    if (option.correct) return 'option correct'
    return option.id === pickedId ? 'option wrong' : 'option'
  }

  return (
    <div className="stage">
      <div className="quiz-meta">
        <div className="seg">
          <button className={`seg-btn ${!hard ? 'active' : ''}`} onClick={() => changeDifficulty(false)}>Easy</button>
          <button className={`seg-btn ${hard ? 'active' : ''}`} onClick={() => changeDifficulty(true)}>Hard</button>
        </div>
        <span>{score.right} / {score.total}</span>
      </div>

      <div className="fc static">
        <span className="fc-lang">ENGLISH</span>
        <span className="fc-word">{question.word.en}</span>
              <LevelBadge level={question.word.level} />
      </div>

      <div className="options">
        {question.options.map((option) => (
          <button key={option.id} className={optionClass(option)} disabled={answered} onClick={() => choose(option)}>
            {option.text}
          </button>
        ))}
      </div>

      {answered && (
        <div className="quiz-result">
          {explanation && <p>{explanation}</p>}
          <button className="btn" onClick={next}>
            Next <ChevronRight size={18} />
          </button>
        </div>
      )}
    </div>
  )
}

export default function QuizPage({ words, loading, error }) {
  if (loading) return <div className="status">Загрузка…</div>
  if (error) return <div className="status error">{error}</div>
  if (countUniqueTranslations(words) < 4) {
    return <div className="status">Для теста нужно минимум 4 слова с разными переводами. Добавь их на странице Vocabulary.</div>
  }
  return <Quiz words={words} />
}