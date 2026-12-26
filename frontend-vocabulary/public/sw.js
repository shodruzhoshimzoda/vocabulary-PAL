// Only top-level navigation. Never cache account data, API responses or tokens.
self.addEventListener('fetch', (event) => {
  const {request} = event
  const url = new URL(request.url)
  if (request.mode !== 'navigate' || request.method !== 'GET' ||
      url.origin !== self.location.origin || url.pathname !== '/') return
  event.respondWith(fetch(request).catch(() => new Response(
    '<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Vocabulary PAL</title><body style="background:#1a2027;color:white;font:16px monospace;text-align:center;padding:20vh 20px"><h1>Vocabulary <span style="color:#2dd4bf">PAL</span></h1><p>Connect to the internet to open your vocabulary.</p><a href="/" style="display:inline-block;padding:16px;color:white;background:#0f766e;border-radius:12px">Try again</a></body></html>',
    {status:503,headers:{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'}}
  )))
})
