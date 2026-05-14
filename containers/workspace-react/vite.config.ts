import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    // Accept connections from outside the container (required for Kubernetes)
    host: '0.0.0.0',
    port: 5173,
    // Fail if port is taken rather than silently switching to another port
    strictPort: true,
    // Allow all hosts including nip.io ingress domains
    // Using true for maximum compatibility across Vite versions
    allowedHosts: true,
    // Disable the HMR error overlay for cleaner iframe preview experience
    hmr: {
      overlay: false,
    },
  },
})