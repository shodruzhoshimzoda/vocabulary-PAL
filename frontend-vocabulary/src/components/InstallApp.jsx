import { useEffect, useState } from 'react'
import { Download } from 'lucide-react'

let promptEvent
window.addEventListener('beforeinstallprompt', event => {
  event.preventDefault()
  promptEvent = event
})

export default function InstallApp() {
  const [installed, setInstalled] = useState(() =>
    window.matchMedia('(display-mode: standalone)').matches || navigator.standalone === true)
  const [help, setHelp] = useState(false)
  useEffect(() => {
    const done = () => { promptEvent = null; setInstalled(true) }
    window.addEventListener('appinstalled', done)
    return () => window.removeEventListener('appinstalled', done)
  }, [])
  if (installed) return null
  async function install() {
    const prompt = promptEvent
    if (!prompt) return setHelp(value => !value)
    promptEvent = null
    try { await prompt.prompt() } catch { setHelp(true) }
  }
  const apple = /iPhone|iPad|iPod/.test(navigator.userAgent) ||
    (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
  return <div className="install-app">
    <button type="button" aria-expanded={help} onClick={install}>
      <Download size={17}/> Install app
    </button>
    {help && <div role="status">{apple
      ? 'In Safari, tap Share → Add to Home Screen. Enable Open as Web App if shown, then tap Add.'
      : 'In Chrome, open ⋮ → Install app or Add to Home screen. If installation is unavailable, use the site in your browser.'}</div>}
  </div>
}
