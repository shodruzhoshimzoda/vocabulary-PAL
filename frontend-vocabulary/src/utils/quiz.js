// Подбор вариантов ответа для Quiz.
// Лёгкий режим: случайные чужие переводы.
// Сложный режим: переводы слов, которые больше всего похожи на правильное по смыслу.

function normalize(text) {
  return text.toLowerCase().replace(/ё/g, 'е').trim()
}

// Все варианты перевода: "бежать, бегать" -> ["бежать", "бегать"]
function variants(word) {
  return normalize(word.ru)
    .split(/[,;/]/)
    .map((v) => v.trim())
    .filter(Boolean)
}

// Слова из перевода и первой строки объяснения (укороченные до 5 букв, чтобы
// "передвигаться" и "передвигаются" считались одним словом)
function tokens(word) {
  const explanation = (word.info || '').split('\n')[0]
  const text = normalize(`${word.ru} ${explanation}`)
  return new Set(
    text
      .split(/[^a-zа-я]+/)
      .filter((t) => t.length >= 4)
      .map((t) => t.slice(0, 5)),
  )
}

function jaccard(a, b) {
  if (a.size === 0 || b.size === 0) return 0
  let common = 0
  for (const x of a) if (b.has(x)) common++
  return common / (a.size + b.size - common)
}

function bigrams(text) {
  const result = []
  for (let i = 0; i < text.length - 1; i++) result.push(text.slice(i, i + 2))
  return result
}

// Похожесть двух строк по парам букв, от 0 до 1
function dice(a, b) {
  const first = bigrams(a)
  const second = bigrams(b)
  if (first.length === 0 || second.length === 0) return 0

  const counts = new Map()
  for (const x of first) counts.set(x, (counts.get(x) ?? 0) + 1)

  let hits = 0
  for (const y of second) {
    if ((counts.get(y) ?? 0) > 0) {
      hits++
      counts.set(y, counts.get(y) - 1)
    }
  }
  return (2 * hits) / (first.length + second.length)
}

export function similarity(a, b) {
  const sameLevel = a.level && a.level === b.level ? 1 : 0
  return 0.6 * jaccard(tokens(a), tokens(b)) + 0.3 * dice(normalize(a.ru), normalize(b.ru)) + 0.1 * sameLevel
}

export function shuffle(items) {
  const copy = [...items]
  for (let i = copy.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[copy[i], copy[j]] = [copy[j], copy[i]]
  }
  return copy
}

// Сколько разных переводов есть в словаре. Для теста нужно минимум 4.
export function countUniqueTranslations(words) {
  return new Set(words.map((w) => normalize(w.ru))).size
}

export function buildQuestion(words, previousId, hard) {
  const pool = words.length > 1 ? words.filter((w) => w.id !== previousId) : words
  const target = pool[Math.floor(Math.random() * pool.length)]
  const targetVariants = variants(target)

  // Чужие слова, у которых нет общего варианта перевода с правильным:
  // иначе два варианта окажутся верными одновременно
  const seen = new Set()
  const candidates = []
  for (const word of words) {
    if (word.id === target.id) continue
    if (variants(word).some((v) => targetVariants.includes(v))) continue
    const key = normalize(word.ru)
    if (seen.has(key)) continue
    seen.add(key)
    candidates.push(word)
  }

  let distractors
  if (hard) {
    // сначала перемешиваем, чтобы слова с одинаковой оценкой шли в случайном порядке
    const ranked = shuffle(candidates)
      .map((word) => ({ word, score: similarity(target, word) }))
      .sort((a, b) => b.score - a.score)
    // берём самые похожие и случайные 3 из них, чтобы вопросы не повторялись
    const poolSize = Math.min(6, Math.max(4, Math.ceil(candidates.length / 4)))
    distractors = shuffle(ranked.slice(0, poolSize).map((r) => r.word)).slice(0, 3)
  } else {
    distractors = shuffle(candidates).slice(0, 3)
  }

  const options = shuffle([target, ...distractors]).map((word) => ({
    id: word.id,
    text: word.ru,
    correct: word.id === target.id,
  }))
  return { word: target, options }
}