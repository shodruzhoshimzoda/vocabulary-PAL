const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'
// вызывается, когда сервер отвечает 401: сессия закончилась или человек не вошёл
let unauthorizedHandler = () => {}
export const setUnauthorizedHandler = (fn) => {
  unauthorizedHandler = fn
}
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

    if (res.status === 401) unauthorizedHandler()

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

export const updateWord = (id, word) =>
  request(`/api/words/${id}`, { method: 'PUT', body: JSON.stringify(word) })

export const deleteWord = (id) =>
  request(`/api/words/${id}`, { method: 'DELETE' })

export const setFavorite = (id, isFavorite) =>
  request(`/api/words/${id}/favorite`, { method: 'PUT', body: JSON.stringify({ is_favorite: isFavorite }) })

export const explainWord = (en, ru) =>
  request('/api/ai/explain', { method: 'POST', body: JSON.stringify({ en, ru }) })


export const listCollections = () => request('/api/collections')

export const createCollection = (collection) =>
  request('/api/collections', { method: 'POST', body: JSON.stringify(collection) })

export const updateCollection = (id, collection) =>
  request(`/api/collections/${id}`, { method: 'PUT', body: JSON.stringify(collection) })

export const deleteCollection = (id) =>
  request(`/api/collections/${id}`, { method: 'DELETE' })

export const importWords = (payload) =>
  request('/api/words/import', { method: 'POST', body: JSON.stringify(payload) })

export const getMe = () => request('/api/auth/me')

export const registerUser = (email, password) =>
  request('/api/auth/register', { method: 'POST', body: JSON.stringify({ email, password }) })

export const loginUser = (email, password) =>
  request('/api/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) })

export const logoutUser = () => request('/api/auth/logout', { method: 'POST' })