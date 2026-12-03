<script setup lang="ts">
import { computed } from 'vue'
import { useTheme } from 'vuetify'
import { VBtn } from 'vuetify/components'
import { useTranslate } from '@gomnium/vue'
const theme = useTheme()
const t = useTranslate()
const themeOptions = [
  { value: 'system' },
  { value: 'light' },
  { value: 'dark' }
] as const
type Appearance = typeof themeOptions[number]['value']
const preferenceKey = 'gomnium-skeleton.appearance'
try {
  const saved = window.localStorage.getItem(preferenceKey)
  const option = themeOptions.find(option => option.value === saved)
  if (option) void theme.change(option.value)
} catch { /* System appearance also works when storage is unavailable. */ }

function selectAppearance(value: Appearance) {
  void theme.change(value)
  try { window.localStorage.setItem(preferenceKey, value) }
  catch { /* Keep the choice active for this visit. */ }
}
const appearanceIndex = computed(() =>
  theme.isSystem.value ? 0 : theme.current.value.dark ? 2 : 1)
const currentAppearance = computed(() => themeOptions[appearanceIndex.value])
const nextAppearance = computed(() => themeOptions[(appearanceIndex.value + 1) % themeOptions.length])
const appearanceLabel = computed(() =>
  t('ui.appearance') + ': ' + t('ui.theme_' + currentAppearance.value.value) +
  ' → ' + t('ui.theme_' + nextAppearance.value.value))
</script>
<template>
<VBtn icon variant="text"
  :aria-label="appearanceLabel" :title="appearanceLabel"
  @click="selectAppearance(nextAppearance.value)">
  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor"
    stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <g v-if="currentAppearance.value === 'system'" class="lucide-sun-moon"><path d="M12 2v2M14.837 16.385a6 6 0 1 1-7.223-7.222c.624-.147.97.66.715 1.248a4 4 0 0 0 5.26 5.259c.589-.255 1.396.09 1.248.715M16 12a4 4 0 0 0-4-4M19 5l-1.256 1.256M20 12h2"/></g>
    <g v-else-if="currentAppearance.value === 'light'" class="lucide-sun"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></g>
    <g v-else class="lucide-moon"><path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"/></g>
  </svg>
</VBtn>
</template>
