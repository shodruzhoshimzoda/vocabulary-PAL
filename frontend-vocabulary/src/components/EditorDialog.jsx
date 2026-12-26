import { useEffect, useRef } from 'react'

export default function EditorDialog({ children, onClose, label }) {
  const ref = useRef(null)
  useEffect(() => {
    const dialog = ref.current
    dialog.showModal()
    return () => dialog.close()
  }, [])

  return (
    <dialog ref={ref} className="modal" aria-label={label}
      onCancel={onClose} onClick={e => e.target === e.currentTarget && onClose()}>
      {children}
    </dialog>
  )
}
