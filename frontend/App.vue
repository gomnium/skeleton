<script setup lang="ts">
import { mdiAccountGroupOutline, mdiDomain, mdiBriefcaseOutline, mdiFolderOutline, mdiCogOutline, mdiLinkVariant } from '@mdi/js'
import catalogUrl from '@mdi/js/mdi.js?url'
import { defineAsyncComponent, type Component, onMounted, ref, shallowReactive, shallowRef } from 'vue'
import { VAlert, VApp, VMain, VProgressLinear } from 'vuetify/components'
import { useTheme } from 'vuetify'
import type { Session, Preferences, MenuShortcut } from '@gomnium/vue'
import { GomniumGridPage, ApiError, messageOf, createClient, GomniumLayout, GomniumLogin, GomniumToasts, useGomniumNotifications, useGomniumPreferences, useGomniumLocale, GomniumLanguageMenu, GomniumAccountMenu, useTranslate, provideNavigationBadges, provideNavigationEditor, useApplicationHost } from '@gomnium/vue'
import { mdiFileOutline } from '@mdi/js'
import AppearanceButton from './AppearanceButton.vue'
import { installed } from './plugins/index.js'
import panelsDay from './assets/skeleton/panels-day.jpg'
import panelsNight from './assets/skeleton/panels-night.jpg'
const theme = useTheme()
const t = useTranslate()
const toast = useGomniumNotifications()
const preferences = useGomniumPreferences(), locale = useGomniumLocale()
type DemoLogin = { login: string; password: string }
const demoLogins = shallowRef<DemoLogin[]>([])
async function loadDemo() {
  const local = location.hostname === '127.0.0.1'
  const url = local ? '/api/local-demo-logins' : '/assets/directory/preview-demo.json'
  try {
    let response = await fetch(url, { cache: 'no-store' })
    const fromLocal = local && response.ok && response.headers.get('content-type')?.includes('application/json')
    if (local && !fromLocal) response = await fetch('/assets/directory/preview-demo.json', { cache: 'no-store' })
    if (!response.ok || !response.headers.get('content-type')?.includes('application/json')) return
    const value = await response.json()
    const rows = Array.isArray(value) ? value : [value]
    demoLogins.value = rows.filter((row): row is DemoLogin =>
      typeof row?.login === 'string' && !!row.login && typeof row.password === 'string' && !!row.password)
  } catch { /* The optional demo card must never block sign-in. */ }
}
const session = shallowRef<Session | null>(null), restoring = ref(true), signingOut = ref(false)
const shortcuts = ref<MenuShortcut[]>()
const files = import.meta.glob<Component>(['./pages/**/*.vue', './pages/**/*.page.ts'], { import:'default' })
const standaloneViews = Object.fromEntries(Object.entries(files).map(([file,load]) =>
  [file.slice(2), { view:defineAsyncComponent(load) }]))
// Keep the short keys used by existing navigation entries.
const drawerIcons = shallowReactive<Record<string, string>>({
  people: mdiAccountGroupOutline,
  building: mdiDomain,
  briefcase: mdiBriefcaseOutline,
  folder: mdiFolderOutline,
  settings: mdiCogOutline,
  link: mdiLinkVariant,
})
let iconLoad: Promise<void> | undefined
function loadIcons() {
  iconLoad ??= import(/* @vite-ignore */ catalogUrl).then(catalog => {
    for (const [name, path] of Object.entries(catalog)) {
      if (name.startsWith('mdi') && typeof path === 'string') {
        drawerIcons[name.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase()] = path
      }
    }
  }).catch(error => {
    iconLoad = undefined
    throw error
  })
  return iconLoad
}
const { setBadges, pageKeys, applications, unavailable, current, select, selectLocal, reset } = useApplicationHost(installed, session, t, shortcuts, window, '/', {
  icons:drawerIcons, gridView:GomniumGridPage, views:standaloneViews, title:'Pages', icon:mdiFileOutline
})
provideNavigationBadges(setBadges)
function clear() {
  if (session.value) { toast?.clear(); preferences?.apply(); void locale?.select() }
  shortcuts.value=undefined;session.value = null; reset()
}
const client = createClient({ onUnauthorized: clear })
async function refreshMenu() {
  const owner=session.value
  if (!owner) return
  const entries=await client.request<MenuShortcut[]>('/api/administration/menu')
  if (owner===session.value) {
    shortcuts.value=entries
    if (entries.some(entry => entry.icon?.startsWith('mdi-') || entry.drawerSettings?.icon.startsWith('mdi-'))) await loadIcons()
  }
}
provideNavigationEditor({icons:drawerIcons,loadIcons,pages:pageKeys,componentFiles:Object.keys(standaloneViews),refresh:async () => {
  const owner=session.value
  const updated=await client.me()
  if (owner!==session.value) return
  session.value=updated
  await refreshMenu()
}})
function signedIn(value: Session) {
  session.value = value
  void refreshMenu().catch(() => { /* An optional administration plugin may be absent. */ })
  preferences?.apply(value.preferences)
  void locale?.select(value.preferences?.language || undefined, false)
}
async function savePreferences(value: Preferences) {
  await client.request('/api/auth/me/preferences', {method:'PUT',body:value})
  if (session.value) session.value = {...session.value, preferences:value}
  preferences?.apply(value)
  await locale?.select(value.language || undefined, false)
}
async function restore() {
  restoring.value = true
  try { signedIn(await client.me()) }
  catch (e) { if (!(e instanceof ApiError && e.status === 401)) toast?.error(messageOf(e), { label: t('ui.retry','Retry'), run: restore }) }
  finally { restoring.value = false }
}
async function logout() {
  signingOut.value = true
  try { await client.logout(); clear() }
  catch (e) { if (!(e instanceof ApiError && e.status === 401)) toast?.error(messageOf(e), { label: t('ui.retry','Retry'), run: logout }) }
  finally { signingOut.value = false }
}
onMounted(() => {
  void restore()
  void loadDemo()
})
</script>
<template>
  <VApp v-if="restoring || !session" class="login-shell"><VMain>
    <VProgressLinear v-if="restoring" indeterminate :aria-label="t('directory.restoring')" />
    <template v-else>
      <div class="login-panels" aria-hidden="true">
        <img :src="theme.current.value.dark ? panelsNight : panelsDay" width="1254" height="627" alt="" />
      </div>
      <header class="login-header">
        <div class="login-controls">
          <AppearanceButton />
          <GomniumLanguageMenu />
        </div>
      </header>
      <GomniumLogin class="skeleton-login" appearance="seamless" image-side="right"
        :login="client.login" @authenticated="signedIn">
        <template #heading>
          <div class="login-brand">
            <svg viewBox="0 0 62 67" aria-hidden="true"><path fill="currentColor" d="M32 1 59 16.5 46 24 32 16 17 24.5v17L32 50l13-7.5V37H32V24.5h27v26L32 66 3 49.5v-32Z" /></svg>
            <span>Gomnium <span class="login-product">Skeleton</span></span>
          </div>
          <h1>{{ t('ui.signin') }}</h1>
          <aside v-if="demoLogins.length" class="login-demo" :aria-label="t('login.demo_title')">
            <strong>{{ t('login.demo_title') }}</strong>
            <dl v-for="demo in demoLogins" :key="demo.login">
              <dt>{{ t('login.demo_username') }}</dt><dd><code>{{ demo.login }}</code></dd>
              <dt>{{ t('ui.password') }}</dt><dd><code>{{ demo.password }}</code></dd>
            </dl>
          </aside>
        </template>
        <template #visual>
          <div class="login-drawing">
            <div class="login-intro">
              <h2>{{ t('login.desk_title') }}</h2>
              <p>{{ t('login.desk_subtitle') }}</p>
            </div>

          </div>
        </template>
      </GomniumLogin>
    </template>
  </VMain></VApp>
  <component :is="current?.plugin.pages?.[current.page]?.layout ?? GomniumLayout" v-else initials-rail compact-header bar-color="background" :applications="applications" :application="current?.drawer ?? current?.plugin.id" :active="current?.key" @select="select">
    <template #rail-brand>
      <div class="rail-wordmark">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 62 67" width="23" height="25" aria-hidden="true"><path fill="currentColor" d="M32 1 59 16.5 46 24 32 16 17 24.5v17L32 50l13-7.5V37H32V24.5h27v26L32 66 3 49.5v-32Z"/></svg>
        <span>Gomnium</span>
      </div>
    </template>
    <template #brand><h1 v-if="current" class="page-label">{{ current.title }}</h1></template>
    <template #bar-actions>
      <AppearanceButton />
      <GomniumLanguageMenu />
      <GomniumAccountMenu v-if="session" :session="session"  :save-preferences="savePreferences" :busy="signingOut" @logout="logout" />
    </template>
    <VAlert v-if="!session.applications || unavailable.length" type="warning" class="mb-4">{{ t('directory.plugins_incompatible') }} {{ unavailable.join(', ') }}</VAlert>
    <div v-if="current" class="skeleton-page">
      <component :is="current.plugin.pages?.[current.page]?.view ?? current.plugin.view" :key="current.key" v-bind="current.page.startsWith('grid:') ? {routePath: current.path} : {}" :page="current.page" :client="client" :session="session" @select="selectLocal" />
    </div>
    <VAlert v-else-if="session.applications && !unavailable.length" type="info">{{ t('directory.no_access') }}</VAlert>
  </component>
  <GomniumToasts />
</template>
<style>
body { margin:0; font-family: Inter, system-ui, sans-serif; }
.rail-wordmark { display:grid; justify-items:center; gap:2px; color:rgb(var(--v-theme-on-surface)); font-size:10px; font-weight:650; line-height:1.1; }
.rail-wordmark svg { color:rgb(var(--v-theme-primary)); }
.page-label { min-width:0; margin:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; font-size:1.125rem; line-height:1.3; font-weight:650; }
/* The Skeleton app bar owns the page heading. Keep descriptions and actions in the view. */
.skeleton-page > h1,
.skeleton-page .gm-monitor > header > h1,
.skeleton-page .gm-heading > div:first-child > h1 { display:none; }
.skeleton-page .gm-heading:has(> div:only-child > h1:only-child) { display:none; }

.login-shell {
  --login-sky:#faf8f0;
  --login-card:#fffdf8;
  --login-ink:#173b38;
  position:relative; isolation:isolate;
  background:var(--login-sky);
}
.login-shell.v-theme--dark { --login-sky:#071b21; --login-card:#10272c; --login-ink:#e0efea; }
.login-shell .v-main { position:relative; isolation:isolate; display:flex; flex-direction:column; }
.login-header { display:flex; flex-wrap:wrap; align-items:center; justify-content:flex-end; gap:.5rem 1rem;
  padding:clamp(1rem,2.4vw,2.25rem) 4.5%; }
.login-brand, .login-controls { display:flex; align-items:center; }
.login-brand {
  position:absolute;
  top:0;
  inset-inline-start:clamp(1rem,2vw,2rem);
  transform:translateY(-50%);
  gap:.55rem;
  padding-inline:.45rem;
  line-height:1;
  font-size:clamp(1.45rem,2.4vw,2.25rem);
  font-weight:740;
  letter-spacing:-.065em;
  color:rgb(var(--v-theme-primary));
  background:linear-gradient(var(--login-sky) 50%,var(--login-card) 50%);
}
.login-brand svg { width:1.05em; height:1.13em; }
.login-controls { gap:.45rem; }
.login-controls .login-appearance { color:var(--login-ink); width:44px; height:44px; }
.login-appearance:focus-visible { outline:2px solid currentColor; outline-offset:2px; }
.login-demo { margin-block:.75rem; padding:.7rem .85rem; border:1px solid rgba(var(--v-theme-on-surface),.18); border-radius:.6rem; }
.login-demo dl { display:grid; grid-template-columns:max-content minmax(0,1fr); gap:.15rem .7rem; margin:.35rem 0 0; font-size:.9rem; }
.login-demo dd { margin:0; overflow-wrap:anywhere; }
.skeleton-login.gm-split { flex:1; min-height:auto; background:transparent; }
.skeleton-login .gm-login-panel { grid-row:1; grid-column:1; }
.skeleton-login .gm-login-form {
  position:relative;
  max-width:25rem;
  padding:3.65rem clamp(1.25rem,2.55vw,2.5rem) 2.3rem;
  border:1px solid rgba(var(--v-theme-on-surface),.2);
  border-radius:1rem;
  background:var(--login-card);
}
.login-shell .skeleton-login .gm-login-form h1 {
  color:var(--login-ink);
  font:650 clamp(1.65rem,2.3vw,2.25rem)/1.2 system-ui,sans-serif;
}
.login-panels { position:absolute; inset:0; z-index:-1; overflow:hidden; pointer-events:none; }
.login-panels img { width:100%; height:100%; object-fit:cover; object-position:70% center;
  mask-image:linear-gradient(to right,transparent 10%,rgba(0,0,0,.12) 32%,black 68%); }
.skeleton-login .gm-login-visual { display:grid; align-content:start; justify-content:stretch; padding:0; isolation:auto; }
.skeleton-login .gm-art { position:relative; z-index:auto; }
.login-drawing { padding:clamp(.5rem,2vh,1.5rem) clamp(1.5rem,4vw,4rem); }
.login-intro h2 { margin:0; color:var(--login-ink); font:400 clamp(1.75rem,3vw,3rem)/1.12 Georgia,serif; }
.login-intro p { margin:.5rem 0 0; color:var(--login-ink); }
.login-controls { border-radius:2rem; background:var(--login-card); }
.login-product { font-weight:450; }
.v-theme--dark .v-table thead th { background:color-mix(in srgb,rgb(var(--v-theme-on-surface)) 7%,rgb(var(--v-theme-surface))); color:rgb(var(--v-theme-on-surface)); }
/* Vuetify reserves a scrollbar globally. Let the login scroll only when its content needs it. */
html:has(.login-shell) { overflow-y:auto; }
@media (min-width:701px) {
  .login-shell .skeleton-login.gm-split { min-height:0; }
  .skeleton-login.gm-split { grid-template-columns:minmax(20rem, 43fr) minmax(0,57fr); }
}
@media (max-width:700px) {
  .skeleton-login.gm-split { grid-template-rows:auto auto; align-content:start; }
  .login-header { padding:1rem clamp(1rem,4vw,1.5rem); }
  .skeleton-login .gm-login-panel { padding:2rem 1.5rem 1.5rem; }
  .skeleton-login.gm-visual-right .gm-login-visual { grid-row:1; min-height:0; }
  .skeleton-login .gm-login-panel { grid-row:2; }
  .login-drawing { padding:0 1.5rem 1rem; }
  .login-panels img { object-position:68% center; mask-image:linear-gradient(to bottom,transparent,rgba(0,0,0,.18) 45%,black); }
  .login-intro { padding:0; }
}
</style>
