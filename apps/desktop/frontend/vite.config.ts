import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwind from '@tailwindcss/vite';

export default defineConfig({
  plugins: [react(), tailwind()],
  optimizeDeps: { include: ['@monaco-editor/react', 'monaco-editor/esm/vs/editor/editor.api.js', 'monaco-editor/esm/vs/basic-languages/markdown/markdown.contribution', 'monaco-editor/esm/vs/basic-languages/yaml/yaml.contribution', 'monaco-editor/esm/vs/basic-languages/python/python.contribution'] },
  server: { port: 5173, strictPort: true, proxy: { '/local': 'http://127.0.0.1:34116' } },
  build: { chunkSizeWarningLimit: 800 },
});
