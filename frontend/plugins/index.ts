import { mdiCogOutline } from '@mdi/js'
import { monitorPlugin } from '@gomnium/plugin-monitor-vue'
import { directoryPlugin } from './directory/index.js'
import { projectsPlugin } from './projects/index.js'

export const installed = [directoryPlugin, projectsPlugin, monitorPlugin(mdiCogOutline)]
