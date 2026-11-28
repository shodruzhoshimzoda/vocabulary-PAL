import { useEffect, useState } from 'react'
import { listWords, createWord, updateWord, deleteWord } from '../api'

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
    setWords((ws) => [...ws, created])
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

  return { words, loading, error, addWord, editWord, removeWord }
}