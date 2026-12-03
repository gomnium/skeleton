import { mdiCogOutline } from '@mdi/js'
import { administrationPlugin } from '@gomnium/plugin-administration-vue'
import { directoryPlugin } from './directory/index.js'
import { projectsPlugin } from './projects/index.js'

export const installed = [directoryPlugin, projectsPlugin, administrationPlugin(mdiCogOutline)]
