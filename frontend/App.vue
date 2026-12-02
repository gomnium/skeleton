<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from 'vue'
import { VAlert, VApp, VMain, VBtn, VProgressLinear } from 'vuetify/components'
import { useTheme } from 'vuetify'
import type { Session } from '@gomnium/vue'
import { ApiError, messageOf, createClient, GomniumLayout, GomniumLogin, GomniumLanguageMenu, GomniumAccountMenu, useTranslate, useApplicationHost } from '@gomnium/vue'
import { installed } from './plugins/index.js'
import deskDay from '../docs/assets/images/architects-desk-light.png'
import deskNight from '../docs/assets/images/architects-desk-dark.png'
const theme = useTheme()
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
const t = useTranslate()
const appearanceLabel = computed(() =>
  t('ui.appearance') + ': ' + t('ui.theme_' + currentAppearance.value.value) +
  ' → ' + t('ui.theme_' + nextAppearance.value.value))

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
const session = shallowRef<Session | null>(null), restoring = ref(true), error = ref(''), signingOut = ref(false)
const { applications, unavailable, current, select, selectLocal, reset } = useApplicationHost(installed, session, t)
function clear() { session.value = null; reset() }
const client = createClient({ onUnauthorized: clear })
function signedIn(value: Session) { error.value = ''; session.value = value }
async function restore() {
  restoring.value = true
  error.value = ''
  try { signedIn(await client.me()) }
  catch (e) { if (!(e instanceof ApiError && e.status === 401)) error.value = messageOf(e) }
  finally { restoring.value = false }
}
async function logout() {
  signingOut.value = true
  try { await client.logout(); clear(); error.value = '' }
  catch (e) { if (!(e instanceof ApiError && e.status === 401)) error.value = messageOf(e) }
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
      <VAlert v-if="error" type="error">{{ error }} <VBtn variant="text" @click="restore">{{ t('ui.retry') }}</VBtn></VAlert>
      <header class="login-header">
        <div class="login-controls">
          <VBtn class="login-appearance" icon variant="text"
            :aria-label="appearanceLabel" :title="appearanceLabel"
            @click="selectAppearance(nextAppearance.value)">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor"
              stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <g v-if="currentAppearance.value === 'system'" class="lucide-sun-moon"><path d="M12 2v2M14.837 16.385a6 6 0 1 1-7.223-7.222c.624-.147.97.66.715 1.248a4 4 0 0 0 5.26 5.259c.589-.255 1.396.09 1.248.715M16 12a4 4 0 0 0-4-4M19 5l-1.256 1.256M20 12h2"/></g>
              <g v-else-if="currentAppearance.value === 'light'" class="lucide-sun"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></g>
              <g v-else class="lucide-moon"><path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"/></g>
            </svg>
          </VBtn>
          <GomniumLanguageMenu />
        </div>
      </header>
      <GomniumLogin class="architect-login" appearance="seamless" image-side="right"
        :login="client.login" @authenticated="signedIn">
        <template #heading>
          <div class="login-brand">
            <svg viewBox="0 0 62 67" aria-hidden="true"><path fill="currentColor" d="M32 1 59 16.5 46 24 32 16 17 24.5v17L32 50l13-7.5V37H32V24.5h27v26L32 66 3 49.5v-32Z" /></svg>
            <span>Gomnium</span>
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
            <div class="login-desk" aria-hidden="true">
              <img :src="theme.current.value.dark ? deskNight : deskDay" width="1536" height="1024" alt="" />
              <span class="login-monitor"></span>
              <template v-if="theme.current.value.dark">
                <span class="login-moon"></span>
                <span class="login-stars"></span>
              </template>
            </div>
          </div>
        </template>
      </GomniumLogin>
    </template>
  </VMain></VApp>
  <GomniumLayout v-else :applications="applications" :application="current?.plugin.id" :active="current?.key" @select="select">
    <template #drawer-brand>
      <span class="brand"><span class="brand-mark" aria-hidden="true">G</span> Gomnium</span>
    </template>
    <template #brand="{ application }">{{ application?.title }}</template>
    <template #bar-actions>
      <GomniumLanguageMenu />
      <GomniumAccountMenu v-if="session" :session="session" :busy="signingOut" @logout="logout" />
    </template>
    <VAlert v-if="error" type="error" class="mb-4">{{ error }} <VBtn variant="text" @click="restore">{{ t('ui.retry') }}</VBtn></VAlert>
    <VAlert v-if="!session.applications || unavailable.length" type="warning" class="mb-4">{{ t('directory.plugins_incompatible') }} {{ unavailable.join(', ') }}</VAlert>
    <component v-if="current" :is="current.plugin.view" :key="current.key" :page="current.page" :client="client" :session="session" @select="selectLocal" />
    <VAlert v-else-if="session.applications && !unavailable.length" type="info">{{ t('directory.no_access') }}</VAlert>
  </GomniumLayout>
</template>
<style>
body { margin:0; font-family: Inter, system-ui, sans-serif; }
.brand { display:flex; align-items:center; gap:.75rem; }
.brand { font-size:1.1rem; font-weight:700; }.brand-mark { border:1px solid #97c4b6; border-radius:8px; padding:.14rem .54rem; }

.login-shell {
  --login-sky:#faf8f0;
  --login-card:#fffdf8;
  --login-ink:#173b38;
  --login-wash:#d8e8dd;
  background:radial-gradient(ellipse at 77% 57%,var(--login-wash) -22%,transparent 57%),var(--login-sky);
}
.login-shell.v-theme--dark { --login-sky:#071b21; --login-card:#10272c; --login-ink:#e0efea; --login-wash:#11414c; }
.login-shell .v-main { display:flex; flex-direction:column; }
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
  font-size:clamp(1.95rem,3.15vw,3rem);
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
.architect-login.gm-split { flex:1; min-height:auto; background:transparent; }
.architect-login .gm-login-panel { grid-row:1; grid-column:1; }
.architect-login .gm-login-form {
  position:relative;
  max-width:25rem;
  padding:3.65rem clamp(1.25rem,2.55vw,2.5rem) 2.3rem;
  border:1px solid rgba(var(--v-theme-on-surface),.2);
  border-radius:1rem;
  background:var(--login-card);
}
.login-shell .architect-login .gm-login-form h1 {
  color:var(--login-ink);
  font:650 clamp(1.65rem,2.3vw,2.25rem)/1.2 system-ui,sans-serif;
}
.architect-login .gm-login-visual { display:grid; padding:0; isolation:auto; }
.architect-login .gm-art { position:relative; z-index:auto; }
.login-drawing { position:relative; height:100%; display:flex; flex-direction:column; align-items:center; justify-content:center;
  gap:clamp(.65rem,1.4vw,1.4rem); padding:clamp(1rem,2vw,3rem); }
.login-intro { position:relative; width:min(100%,64rem); padding-inline:4%; }
.login-intro h2 { margin:0; color:var(--login-ink); font:400 clamp(1.95rem,3.45vw,3.65rem)/1.12 Georgia,serif; letter-spacing:-.035em; }
.login-intro p { margin:.5rem 0 0; color:rgb(var(--v-theme-on-surface)); font-size:clamp(.94rem,1.1vw,1.1rem); line-height:1.5; }
.login-desk { position:relative; width:100%; max-width:64rem; margin-top:.35rem; aspect-ratio:3/2; }
.architect-login .login-desk img { display:block; width:100%; height:100%; object-fit:contain; }
.login-monitor { position:absolute; left:81.9%; top:11.35%; width:6.5%; height:8.8%;
  background:url('../docs/assets/images/crt-smile.png') center/100% 100%;
  clip-path:polygon(9% 0,95% 12%,100% 18%,91% 97%,84% 100%,0 84%,0 77%); }
/* Sample the painted moon from the same 3:2 artwork as the desk. */
.login-shell.v-theme--dark .login-desk { --night-art:url('../docs/assets/images/architects-desk-dark.png'); }
.login-shell.v-theme--dark .login-desk::before {
  content:"";
  position:absolute;
  inset:0;
  background:var(--night-art) center / contain no-repeat;
  transform:scale(1.055);
  filter:blur(clamp(13px,2vw,34px));
  opacity:.25;
  mix-blend-mode:screen;
  mask-image:radial-gradient(ellipse 70% 76% at 53% 50%,black 40%,transparent 87%);
}
.login-shell.v-theme--dark .login-desk img {
  position:relative;
  filter:contrast(1.17);
  mix-blend-mode:screen;
  mask-image:radial-gradient(ellipse 3.8% 5.7% at 74.35% 6.45%,transparent 55%,black),
    linear-gradient(to bottom,transparent,black 11%,black 82%,transparent),
    linear-gradient(to right,transparent,black 10%,black 92%,transparent);
  mask-composite:intersect;
}
.login-moon {
  position:absolute;
  top:-7%;
  left:83%;
  width:5.5%;
  aspect-ratio:1;
  border-radius:50%;
  background:var(--night-art) 75.41% 3.54% / 2400% 1600%;
  mask-image:radial-gradient(circle,black 57%,transparent 72%);
  mix-blend-mode:screen;
}
.login-stars { position:absolute; inset:0; pointer-events:none; container-type:inline-size; }
.login-stars::before,.login-stars::after {
  content:"";
  position:absolute;
  top:4%; left:12%;
  width:2px; height:2px;
  border-radius:50%;
  background:#a8d7de;
  box-shadow:14cqw -1cqw #80a7b1,24cqw 0 #c5c9a9,44cqw -2cqw #a4c9d1,65cqw -3cqw #d4c2a0;
}
.login-stars::after {
  top:0; left:6%;
  box-shadow:10cqw 3cqw #9dbac0,36cqw -1cqw #e4cca0,58cqw 0 #a7bac8,88cqw 6cqw #a1c3da;
}
@media (prefers-reduced-motion:no-preference) {
  .login-moon { animation:login-moon-turn 150s linear infinite; }
  .login-stars::before { animation:login-star-shine 4.7s ease-in-out -1s infinite alternate; }
  .login-stars::after { animation:login-star-shine 7s ease-in-out -3.5s infinite alternate-reverse; }
}
@keyframes login-moon-turn { to { transform:rotate(1turn); } }
@keyframes login-star-shine {
  from { opacity:.25; transform:translateY(1px); }
  to { opacity:.95; transform:translateY(-1px); }
}
/* Vuetify reserves a scrollbar globally. Let the login scroll only when its content needs it. */
html:has(.login-shell) { overflow-y:auto; }
@media (min-width:701px) {
  .login-shell .architect-login.gm-split { min-height:0; }
  .architect-login .login-drawing {
    height:auto;
    gap:clamp(.5rem,1.2vh,1rem);
    padding-block:clamp(.65rem,1.6vh,1.4rem) clamp(1.65rem,4.8vh,3.4rem);
  }
  .architect-login .login-desk {
    width:min(100%,max(16rem,calc(150svh - 23rem)));
    margin-top:0;
  }
  .architect-login.gm-split { grid-template-columns:minmax(20rem, 43fr) minmax(0,57fr); }
}
@media (max-width:700px) {
  .architect-login.gm-split { grid-template-rows:auto auto; align-content:start; }
  .login-header { padding:1rem clamp(1rem,4vw,1.5rem); }
  .architect-login .gm-login-panel { padding:2rem 1.5rem 1.5rem; }
  .architect-login .gm-login-visual { grid-row:2; }
  .login-drawing { padding:1.25rem 1.5rem; }
  .login-intro, .login-desk { max-width:27rem; }
  .login-intro { padding:0; }
}
</style>
