// На сервере поле Info ограничено 2000 символами, оставляем запас
const MAX_INFO_LENGTH = 1900

// Собирает текст для поля Info в формате, который раскрашивает WordRow:
// первая строка - объяснение, затем "Example: ...", "Synonyms: ..." и "Note: ..."
export function formatInfo({ explanation, examples = [], synonyms = [], nuances = [] }) {
  const lines = [explanation, ...(examples ?? []).map((e) => `Example: ${e}`)]
  if (synonyms?.length > 0) lines.push(`Synonyms: ${synonyms.map((s) => s.word).join(', ')}`)
  lines.push(...(nuances ?? []).map((n) => `Note: ${n}`))

  // если текст слишком длинный, отбрасываем строки с конца
  while (lines.length > 1 && lines.join('\n').length > MAX_INFO_LENGTH) lines.pop()
  return lines.join('\n')
}