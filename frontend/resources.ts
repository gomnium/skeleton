import type { Binding, FormContext, GridField, GridRow, Option, PreparedForm, Resource, Translate } from '@gomnium/vue'

export function recordId(row: Pick<GridRow, 'key'>): string {
  if (!row.key?.startsWith('g1:')) throw new Error('Missing skeleton record identity')
  const tuple: unknown = JSON.parse(row.key.slice(3))
  if (!Array.isArray(tuple) || tuple.length !== 1 || !Array.isArray(tuple[0]) ||
      tuple[0].length !== 2 || tuple[0][0] !== 'integer' || typeof tuple[0][1] !== 'string' ||
      !/^[1-9]\d*$/.test(tuple[0][1])) throw new Error('Unsupported skeleton record identity')
  return tuple[0][1]
}

export function employeeDeleteMessage({ values }: GridRow, t: Translate): string {
  const name = [values.first_name, values.last_name].filter(Boolean).join(' ')
  return t('directory.employee_delete', undefined, { Name: name || t('directory.this_employee') })
}

interface DirectoryResource extends Resource { detailRoute: string }
export const resources: DirectoryResource[] = ['employees', 'departments', 'projects'].map(id => {
  const base = '/api/' + id
  const item = (row: GridRow) => base + '/' + recordId(row)
  const routes: Record<string, Binding> = { [id + '.details']: { method: 'GET', path: item } }
  if (id === 'employees') Object.assign(routes, {
    'employees.create': { method: 'POST', path: base },
    'employees.edit': { method: 'PATCH', path: item },
    'employees.delete': { method: 'DELETE', path: item },
    'employees.department_options': { method: 'POST', path: '/api/grids/employees/options/department' },
    'employees.project_options': { method: 'POST', path: '/api/grids/employees/options/projects' }
  } satisfies Record<string, Binding>)
  return { id, routes, detailRoute: id + '.details' }
})

function relationOption(item: unknown): Option | undefined {
  if (typeof item !== 'object' || !item || !('id' in item) || !('name' in item)) return
  if (typeof item.id === 'number' && typeof item.name === 'string') return { value: item.id, label: item.name }
}

function projectOptions(value: unknown): Option[] | undefined {
  if (typeof value !== 'object' || !value || !('hasMore' in value) || value.hasMore !== false ||
      !('items' in value) || !Array.isArray(value.items)) return
  const options: Option[] = []
  for (const item of value.items) {
    const opt = relationOption(item)
    if (!opt) return
    options.push(opt)
  }
  return options
}

const employeeInputs = new Set(['first_name', 'last_name', 'email', 'status', 'skills', 'birth_date', 'salary', 'department_id'])
export function employeeForm({ fields, record, mode, schema }: FormContext, permissions: string[]): PreparedForm {
  const draftRecord = { ...record }
  const byId = new Map(schema.fields.map(f => [f.id, f]))
  const department = byId.get('department')
  const writable: GridField[] = fields.filter(f => employeeInputs.has(f.id)).map(f => {
    if (f.id === 'email') return { ...f, inputType: 'email' }
    if (f.id !== 'department_id' || !department?.relation?.optionsRoute) return f
    const selected = relationOption(record.department)
    return { ...f, label: department.label, labelKey: department.labelKey, relation: department.relation, selections: selected ? [selected] : [] }
  })
  const projects = byId.get('projects')
  const options = mode === 'create' ? [] : projectOptions(record.projects)
  if (permissions.includes('employees.projects:' + mode) && projects?.relation?.optionsRoute && options) {
    draftRecord.project_ids = options.map(o => o.value)
    writable.push({ id: 'project_ids', type: 'relation', label: projects.label, labelKey: projects.labelKey, views: { [mode]: true },
      relation: projects.relation, selections: options })
  }
  return { fields: writable, record: draftRecord }
}
