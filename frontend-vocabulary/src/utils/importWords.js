export const MAX_IMPORT_WORDS = 1000

const TEXT_FIELDS = ['en', 'ru', 'info', 'level', 'collection', 'collection_kind']

// Приводим запись из файла к виду, который ждёт сервер: все поля - строки
function normalizeItem(item) {
  const source = item && typeof item === 'object' ? item : {}
  const result = {}
  for (const field of TEXT_FIELDS) result[field] = source[field] == null ? '' : String(source[field])
  result.is_favorite = source.is_favorite === true
  return result
}

// Принимает текст JSON: либо массив слов, либо объект {"words": [...]}
export function parseImport(text) {
  let data
  try {
    data = JSON.parse(text)
  } catch {
    throw new Error('Это не похоже на JSON: проверь запятые, скобки и кавычки')
  }

  const items = Array.isArray(data) ? data : data?.words
  if (!Array.isArray(items)) throw new Error('Нужен массив слов или объект вида {"words": [...]}')
  if (items.length === 0) throw new Error('В файле нет слов')
  if (items.length > MAX_IMPORT_WORDS) {
    throw new Error(`Слишком много слов: ${items.length}. В одном файле максимум ${MAX_IMPORT_WORDS}`)
  }
  return items.map(normalizeItem)
}

// Слова для экспорта в том же формате, который понимает импорт
export function buildExport(words, collections) {
  const byId = Object.fromEntries(collections.map((c) => [c.id, c]))

  // список приходит "новые сверху", а в файл пишем от старых к новым:
  // тогда при импорте сохранится порядок, в котором слова добавлялись
  return [...words].reverse().map((word) => {
    const collection = byId[word.collection_id]
    return {
      en: word.en,
      ru: word.ru,
      info: word.info,
      level: word.level,
      ...(collection ? { collection: collection.name, collection_kind: collection.kind } : {}),
      is_favorite: word.is_favorite,
    }
  })
}

export function downloadJson(fileName, data) {
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName
  link.click()
  URL.revokeObjectURL(url)
}