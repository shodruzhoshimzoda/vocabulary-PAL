import { useEffect, useState } from 'react'
import { listWords, createWord, updateWord, deleteWord, setFavorite } from '../api'

export function useWords() {
  const [words, setWords] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    listWords()
      .then(setWords)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false))
  }, [])

  async function addWord(data) {
    const created = await createWord(data)
    setWords((ws) => [created, ...ws])
  }

  async function editWord(id, data) {
    const updated = await updateWord(id, data)
    setWords((ws) => ws.map((w) => (w.id === updated.id ? updated : w)))
  }

  async function removeWord(id) {
    try {
      await deleteWord(id)
      setWords((ws) => ws.filter((w) => w.id !== id))
      return true
    } catch (e) {
      setError(e.message)
      return false
    }
  }

  async function toggleFavorite(word) {
    try {
      const updated = await setFavorite(word.id, !word.is_favorite)
      setWords((ws) => ws.map((w) => (w.id === updated.id ? updated : w)))
    } catch (e) {
      setError(e.message)
    }
  }
  // заново загружает слова с сервера (например, после импорта)
  async function reload() {
    setWords(await listWords())
  }
  // после удаления коллекции её слова остаются в словаре, но без коллекции
  function detachCollection(collectionId) {
    setWords((ws) => ws.map((w) => (w.collection_id === collectionId ? { ...w, collection_id: null } : w)))
  }

  return {
    words,
    loading,
    error,
    reload,
    addWord,
    editWord,
    removeWord,
    toggleFavorite,
    detachCollection,
  }
}