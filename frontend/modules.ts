import { defineAsyncComponent, h } from 'vue'
import { mdiAccountGroupOutline, mdiDomain, mdiFolderOutline, mdiBriefcaseOutline, mdiCogOutline } from '@mdi/js'
import { GomniumGridPage, type ApplicationPlugin, type ApplicationViewProps, type NavigationEntry } from '@gomnium/vue'
import { administrationPlugin } from '@gomnium/plugin-administration-vue'

function standardGrid(props: ApplicationViewProps) {
  return h(GomniumGridPage, { ...props, hideQuickSearch: true })
}

export const directoryPlugin: ApplicationPlugin = {
  id: 'directory', api: 1, view: standardGrid,
  pages: { employees: { view: defineAsyncComponent(() => import('./modules/directory/EmployeeGrid.vue')) } },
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

export const projectsPlugin: ApplicationPlugin = {
  id: 'projects', api: 1, view: standardGrid,
  navigation: t => ({ title: t('grids.projects.title'), icon: mdiBriefcaseOutline, items: [
    { type: 'header', id: 'work', title: t('directory.work') },
    { id: 'projects', title: t('grids.projects.title'), icon: mdiBriefcaseOutline }
  ] })
}

export const installed = [directoryPlugin, projectsPlugin, administrationPlugin(mdiCogOutline)]
