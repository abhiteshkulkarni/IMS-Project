import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  // @ts-ignore - Vitest types are handled via the triple-slash reference in some environments
  test: {
    environment: 'jsdom',
    globals: true,
  },
  plugins: [react()],
  server: {
    port: 3000,
    strictPort: true,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        rewrite: (path: string) => path.replace(/^\/api/, ''),
      },
    },
  },
  preview: {
    port: 3000,
    strictPort: true,
  }
} as any);