import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv } from 'vite'

// Port dikunci karena backend hanya menerima origin yang sama dengan FRONTEND_URL.
const port = 5173

export default defineConfig(({ command, mode }) => {
  if (command === 'build' && !loadEnv(mode, process.cwd()).VITE_API_URL) {
    console.warn('\nPERINGATAN: VITE_API_URL kosong, hasil build akan memanggil http://localhost:3000.\n')
  }

  return {
    plugins: [vue()],
    server: { port, strictPort: true },
    preview: { port, strictPort: true },
  }
})
