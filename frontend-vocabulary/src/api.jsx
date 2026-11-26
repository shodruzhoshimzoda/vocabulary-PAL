const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

async function request(path, options = {}) {
  let res
  try {
    res = await fetch(`${API_URL}${path}`, {
      headers: { 'Content-Type': 'application/json' },
      ...options,
    })
  } catch {
    throw new Error('Сервер недоступен')
  }

  if (res.status === 204) return null

  const data = await res.json().catch(() => null)
  if (!res.ok) {
    const err = new Error(data?.error?.message ?? `Ошибка ${res.status}`)
    err.fields = data?.error?.fields ?? {}
    throw err
  }
  return data
}

export const listWords = () => request('/api/words')

export const createWord = (word) =>
  request('/api/words', { method: 'POST', body: JSON.stringify(word) })

export const updateWord = (uuid, word) =>
  request(`/api/words/${uuid}`, { method: 'PUT', body: JSON.stringify(word) })

export const deleteWord = (uuid) =>
  request(`/api/words/${uuid}`, { method: 'DELETE' })