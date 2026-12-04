import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
// Use the Go publisher's default catalog for first paint and offline fallback.
const publication = new URL('../public/assets/locales/', import.meta.url)
const manifest = JSON.parse(readFileSync(new URL('manifest.json', publication), 'utf8'))
const defaultCatalog = readFileSync(new URL(manifest.catalogs[manifest.default_language].file, publication), 'utf8')

export default defineConfig(({ command, isPreview }) => ({
  plugins: [vue()],

  define: { __GOMNIUM_DEFAULT_CATALOG__: defaultCatalog },
  resolve: {
    preserveSymlinks: true, dedupe: ['vue', 'vuetify', '@gomnium/vue'],
    alias: command === 'serve' && !isPreview ? [
      { find: '/assets/favicon.svg', replacement: fileURLToPath(new URL('../public/assets/favicon.svg', import.meta.url)) },
      { find: /^@gomnium\/vue$/, replacement: fileURLToPath(new URL('../../vue/src/index.ts', import.meta.url)) },
      { find: /^@gomnium\/plugin-administration-vue$/, replacement: fileURLToPath(new URL('../extensions/administration/frontend/vue/index.ts', import.meta.url)) },
    ] : [],
  },
  optimizeDeps: { exclude: ['@gomnium/vue', '@gomnium/plugin-administration-vue'] },
  server: { host: '127.0.0.1', port: 5173, strictPort: true,
    fs: { allow: ['.', '../extensions/administration/frontend/vue', '../../vue/src', '../../gomnium/locale/client'] },
    proxy: {
      ...(!isPreview && { '/assets/locales': process.env.GOMNIUM_BACKEND || 'http://127.0.0.1:8080' }),
      '/api': process.env.GOMNIUM_BACKEND || 'http://127.0.0.1:8080'
    } },
  build: {
    // Go serves the checked-in HTML shell. Clean only our generated asset directory.
    outDir: fileURLToPath(new URL('../public/assets/directory/', import.meta.url)),
    emptyOutDir: true, cssCodeSplit: false,
    rollupOptions: {
      input: fileURLToPath(new URL('./main.ts', import.meta.url)),
      output: {
        entryFileNames: 'main.js',
        assetFileNames: '[name][extname]',
        manualChunks(id) {
          if (/\/node_modules\/(?:@vue\/|vue\/)/.test(id)) return 'vue-runtime'
          // Keep the language packs in main.ts independently loadable.
          if (id.includes('/node_modules/vuetify/lib/') && !id.includes('/lib/locale/')) return 'vuetify'
        }
      }
    }
  },
  base: command === 'build' ? '/assets/directory/' : '/'
}))
