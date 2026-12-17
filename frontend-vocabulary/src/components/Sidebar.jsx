import { useEffect } from 'react'
import { X } from 'lucide-react'

export default function Sidebar({ open, pages, activeId, onSelect, onClose, user, onSignOut }) {
  useEffect(() => {
    if (!open) return
    const onKey = (e) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose])

  return (
    <>
      <div className={`overlay ${open ? 'open' : ''}`} onClick={onClose} />
      <aside className={`sidebar ${open ? 'open' : ''}`}>
        <div className="sidebar-head">
            <button className="close" onClick={onClose} aria-label="Close menu">
              <X size={22} />
          </button>
          <h2>Menu</h2>
        </div>

        <nav className="nav">
          {pages.map((page) => (
            <button
              key={page.id}
              className={`nav-item ${page.id === activeId ? 'active' : ''}`}
              onClick={() => onSelect(page.id)}
            >
              {page.title}
              {page.badge ? (
                <span className="badge">{page.badge}</span>
              ) : (
                page.id === activeId && <span className="badge">active</span>
              )}
            </button>
          ))}
        </nav>

        <div className="sidebar-foot">
          <p>User: guest</p>
          <button className="signout" onClick={() => alert('Sign Out — подключим к /api/auth позже')}>
            Sign Out
          </button>
        </div>
      </aside>
    </>
  )
}