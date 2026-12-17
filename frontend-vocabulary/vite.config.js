import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
    server: {
    // в разработке запросы к /api идут через Vite на бэкенд: так сайт и API на одном адресе, и cookie работают
    proxy: { '/api': 'http://localhost:8080' },
  },
})
