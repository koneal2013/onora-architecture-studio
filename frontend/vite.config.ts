import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5174,
    strictPort: false,
    proxy: {
      '/api': {
        target: 'http://localhost:8095',
        changeOrigin: true,
        // Keep SSE streams open cleanly without proxy buffering/timeouts
        timeout: 0,
        proxyTimeout: 0,
      },
    },
  },
  preview: {
    port: 4174,
  },
  build: {
    target: 'es2022',
    sourcemap: false,
  },
  test: {
    environment: 'jsdom',
    globals: true,
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
