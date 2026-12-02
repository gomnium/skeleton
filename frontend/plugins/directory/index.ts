import { defineAsyncComponent } from 'vue'
import { mdiAccountGroupOutline, mdiDomain, mdiFolderOutline } from '@mdi/js'
import type { ApplicationPlugin, NavigationEntry } from '@gomnium/vue'

export const directoryPlugin: ApplicationPlugin = {
  id: 'directory', api: 1, view: defineAsyncComponent(() => import('../ResourceView.vue')),
  navigation(t, session) {
    const items: NavigationEntry[] = []
    if (session.permissions.includes('employees:read')) items.push(
      { type: 'header', id: 'people', title: t('directory.people') },
      { id: 'employees', title: t('grids.employees.title'), icon: mdiAccountGroupOutline })
    if (session.permissions.includes('departments:read')) {
      if (items.length) items.push({ type: 'divider', id: 'sections' })
      items.push({ type: 'header', id: 'organization', title: t('directory.organization') },
        { id: 'departments', title: t('grids.departments.title'), icon: mdiDomain })
    }
    return { title: t('directory.directory'), icon: mdiFolderOutline, items }
  }
}
