import { defineAsyncComponent } from 'vue'
import { mdiBriefcaseOutline } from '@mdi/js'
import type { ApplicationPlugin } from '@gomnium/vue'

export const projectsPlugin: ApplicationPlugin = {
  id: 'projects', api: 1, view: defineAsyncComponent(() => import('../ResourceView.vue')),
  navigation: t => ({ title: t('grids.projects.title'), icon: mdiBriefcaseOutline, items: [
    { type: 'header', id: 'work', title: t('directory.work') },
    { id: 'projects', title: t('grids.projects.title'), icon: mdiBriefcaseOutline }
  ] })
}
