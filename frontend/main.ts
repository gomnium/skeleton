import { createApp, watch } from 'vue'
import { createVuetify } from 'vuetify'
import { aliases, mdi } from 'vuetify/iconsets/mdi-svg'
import 'vuetify/styles'
import '@gomnium/vue/style.css'
import type { en } from 'vuetify/locale'
import { createGomniumLocale, matchLanguage } from '@gomnium/vue'
import { createTranslator, loadPublication } from '../../gomnium/locale/client/locale.mjs'
import App from './App.vue'

declare const __GOMNIUM_DEFAULT_CATALOG__: Parameters<typeof createTranslator>[0]
const locale = createGomniumLocale(loadPublication, new URL('/assets/locales/', location.href),
  'gomnium-skeleton.language', createTranslator(__GOMNIUM_DEFAULT_CATALOG__))

// Keep component-library messages separate from the application messages published by Go.
const packs = import.meta.glob<typeof en>([
  '/node_modules/vuetify/lib/locale/*.js',
  '!/node_modules/vuetify/lib/locale/index.js'
], { import: 'default' })
const loadPack = new Map(Object.entries(packs).map(([path, load]) =>
  [path.split('/').at(-1)!.slice(0, -3), load]))
const tags = [...loadPack.keys()]

const vuetify = createVuetify({
  icons: { defaultSet: 'mdi', aliases, sets: { mdi } },
  theme: { defaultTheme: 'system', themes: { light: {
    dark: false, colors: { primary: '#23584e', background: '#f6f8f7', surface: '#ffffff' }
  }, dark: {
    dark: true, colors: { primary: '#9ed9cb', background: '#10252c', surface: '#10252c', 'on-surface': '#e6eeea' }
  } } },
  defaults: { VBtn: { rounded: 'lg' }, VTextField: { variant: 'outlined' }, VSelect: { variant: 'outlined' } }
})
watch(locale.language, async (language, _, onCleanup) => {
  const tag = matchLanguage(tags, [language ?? __GOMNIUM_DEFAULT_CATALOG__.language], 'en')
  let active = true
  onCleanup(() => { active = false })
  if (!vuetify.locale.messages.value[tag]) {
    try {
      const pack = await loadPack.get(tag)?.()
      if (pack) vuetify.locale.messages.value[tag] = pack
    } catch {
      // Vuetify supplies its own default messages when an optional pack is offline.
      return
    }
  }
  if (active) vuetify.locale.current.value = tag
}, { immediate: true })
createApp(App).use(vuetify).use(locale).mount('#app')
void locale.select()
