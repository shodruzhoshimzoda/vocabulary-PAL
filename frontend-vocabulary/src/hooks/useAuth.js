import { useEffect, useState } from 'react'
import { getMe, loginUser, logoutUser, registerUser, setUnauthorizedHandler } from '../api'

export function useAuth() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    // если сервер где-то ответит 401 (сессия кончилась), возвращаем человека на экран входа
    setUnauthorizedHandler(() => setUser(null))

    getMe()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setLoading(false))
  }, [])

  async function login(email, password) {
    setUser(await loginUser(email, password))
  }

  async function register(email, password) {
    setUser(await registerUser(email, password))
  }

  async function logout() {
    try {
      await logoutUser()
    } finally {
      setUser(null)
    }
  }

  return { user, loading, login, register, logout }
}