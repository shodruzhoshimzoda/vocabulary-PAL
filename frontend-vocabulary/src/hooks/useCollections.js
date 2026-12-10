import { useEffect, useState } from 'react'
import { listCollections, createCollection, updateCollection, deleteCollection } from '../api'

export function useCollections() {
  const [collections, setCollections] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    listCollections()
      .then(setCollections)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false))
  }, [])

  async function addCollection(data) {
    const created = await createCollection(data)
    setCollections((cs) => [created, ...cs])
    return created
  }

  async function editCollection(id, data) {
    const updated = await updateCollection(id, data)
    setCollections((cs) => cs.map((c) => (c.id === updated.id ? updated : c)))
  }

  async function removeCollection(id) {
    try {
      await deleteCollection(id)
      setCollections((cs) => cs.filter((c) => c.id !== id))
      return true
    } catch (e) {
      setError(e.message)
      return false
    }
  }

    async function reload() {
    setCollections(await listCollections())
  }

  return { collections, loading, error, addCollection, editCollection, removeCollection, reload }

  return { collections, loading, error, addCollection, editCollection, removeCollection }
}