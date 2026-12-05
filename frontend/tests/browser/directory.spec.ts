import type { GridSchema, GridPage, GridPageResource, Placement, Session } from '@gomnium/vue'
import type { Page } from '@playwright/test'
import { expect, test } from '@playwright/test'
import { readFileSync } from 'node:fs'

const fixture = <T>(name: string): T => JSON.parse(readFileSync(new URL('../../../tests/testdata/employees-' + name + '.json', import.meta.url), 'utf8'))
async function mockDirectory(page: Page, admin: boolean, includeProjects = false, persistentQuickFilter = false) {
  const schema = fixture<GridSchema>('schema'), data = fixture<GridPage>('page')
  const row = data.rows[0], record = { ...row.values, id: 1, projects: { items: [], hasMore: false } }
  schema.grid.persistentQuickFilter = persistentQuickFilter
  data.rows = [row]
  data.pagination = { page: 1, pageSize: schema.grid.pageSize, totalPages: 1, totalRows: 1, hasNext: false, hasPrevious: false }
  const writes: [string, unknown][] = []
  const gridPage = (id: string) => {
    const item = { operation: 'record', keys: ['id'], keyTypes: ['integer'] }
    const detail = id + '.details'
    const resource: GridPageResource = {
      base: '/api/' + id + '/grid', keyFormat: 'g1', viewSchemas: true, detail,
      routes: { [detail]: { ...item, method: 'GET' } }
    }
    if (id === 'employees') Object.assign(resource.routes, {
      'employees.create': { method: 'POST', operation: 'create' },
      'employees.edit': { ...item, method: 'PATCH' },
      'employees.delete': { ...item, method: 'DELETE' },
      'employees.department_options': { method: 'POST', operation: 'department_options' },
      'employees.project_options': { method: 'POST', operation: 'project_options' }
    })
    return { id, grid: id, title: id, component: id, permission: id + ':read', builtin: true, gridResource: resource }
  }
  const pages: NonNullable<Session['pages']> = { directory: [gridPage('employees')] }
  if (includeProjects) {
    pages.directory.push(gridPage('departments'))
    pages.projects = [gridPage('projects')]
  }
  if (admin) pages.administration = ['dashboard','scheduler','uptime'].map(name => ({
    id: 'settings.' + name, title: name, permission: 'settings:read'
  }))
  let signedIn = false
  if (admin) {
    for (const f of schema.fields.filter(f => ['first_name', 'last_name', 'email', 'birth_date', 'status'].includes(f.id))) {
      f.views.create = true
      f.views.update = true
    }
    for (const [id, placement] of [['create', 'toolbar'], ['edit', 'row'], ['delete', 'row']] satisfies [string, Placement][]) {
      (schema.actions ??= []).push({ id, placement, route: 'employees.' + id, enabled: true })
      if (placement === 'row') (row.actions ??= {})[id] = { enabled: true }
    }
    data.actions = schema.actions
  }
  await page.route('**/api/**', async route => {
    const req = route.request(), path = new URL(req.url()).pathname, method = req.method()
    const json = (body: unknown) => route.fulfill({ json: body })
    if (path === '/api/auth/login') { signedIn = true; return route.fulfill({ status: 204 }) }
    if (path === '/api/auth/logout') { signedIn = false; return route.fulfill({ status: 204 }) }
    if (!signedIn) return route.fulfill({ status: 401, json: { code: 'unauthenticated' } })
    if (path === '/api/auth/me') return json({ user: { id: 'fixture' }, pages, applications: ['directory', ...(includeProjects ? ['projects'] : []), ...(admin ? ['administration'] : [])].map(id => ({id, api: 1})), permissions: ['employees:read', ...(includeProjects ? ['departments:read', 'projects:read'] : []), ...(admin ? ['settings:read'] : [])] })
    if (path === '/api/projects/grid/schema') return json({ ...schema, grid: { ...schema.grid, id: 'projects', title: 'Projects', titleKey: 'grids.projects.title', rowActionsPosition: 'left' } })
    if (path === '/api/projects/grid/query') return json({ ...data, gridId: 'projects' })
    if (path.endsWith('/schema') || path.includes('/schema/view/')) return json(schema)
    if (path.endsWith('/query')) return json(data)
    if (path === '/api/employees/grid/record/id/1' && method === 'GET') return json(record)
    if (['POST', 'PATCH', 'DELETE'].includes(method) && /^\/api\/employees\/grid\/(?:create|record\/id\/1)$/.test(path)) {
      writes.push([method, req.postDataJSON()])
      if (method === 'PATCH') Object.assign(row.values, req.postDataJSON())
      if (method === 'DELETE') data.rows = []
      return method === 'DELETE' ? route.fulfill({ status: 204 }) : json({ version: '1', id: 1 })
    }
    return route.fulfill({ status: 404, json: {code: 'unexpected_route'} })
  })
  await page.goto('/')
  await page.getByLabel('Username or email').fill('fixture')
  await page.getByLabel('Password', { exact: true }).fill('fixture-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await expect(page.getByRole('cell', { name: 'Anna', exact: true })).toBeVisible()
  return writes
}
test('login shows the Skeleton artwork beside the form and follows the browser theme', async ({ page }) => {
  await page.route('**/api/auth/me', route => route.fulfill({ status: 401, json: {} }))
  await page.route('**/api/local-demo-logins', route => route.fulfill({ status: 404 }))
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.emulateMedia({ colorScheme: 'light' })
  await page.goto('/')
  const artwork = page.locator('.login-panels img')
  await expect(page.locator('.login-brand')).toHaveText('Gomnium Skeleton')
  const form = page.getByRole('button', { name: 'Sign in', exact: true })
  await expect(artwork).toHaveAttribute('src', /panels-day/)
  await artwork.evaluate((image: HTMLImageElement) => image.decode())
  const brand = await page.locator('.login-brand').boundingBox()
  const card = await page.locator('.gm-login-form').boundingBox()
  expect(brand!.y).toBeLessThan(card!.y)
  expect(brand!.y + brand!.height).toBeGreaterThan(card!.y)
  const art = (await artwork.boundingBox())!
  expect(await page.evaluate(() => document.documentElement.scrollHeight)).toBeLessThanOrEqual(800)
  expect(art.y + art.height).toBeLessThanOrEqual(800)
  const button = (await form.boundingBox())!
  const title = page.getByRole('heading', { name: 'Try the Skeleton demo.' })
  await expect(title).toBeVisible()
  expect((await title.boundingBox())!.x).toBeGreaterThan(button.x + button.width)
  expect((await title.boundingBox())!.y).toBeLessThan(800 / 3)
  expect(art.x).toBe(0)
  expect(art.width).toBe(1280)
  await page.getByLabel('Username or email').fill('fixture')
  await page.emulateMedia({ colorScheme: 'dark' })
  await expect(artwork).toHaveAttribute('src', /panels-night/)
  await artwork.evaluate((image: HTMLImageElement) => image.decode())
  await expect(page.getByLabel('Username or email')).toHaveValue('fixture')
  const themeToggle = page.getByRole('button', { name: /^Appearance:/ })
  await expect(themeToggle).toHaveAccessibleName('Appearance: System → Light')
  await expect(themeToggle.locator('.lucide-sun-moon')).toHaveCount(1)
  await themeToggle.click()
  await expect(artwork).toHaveAttribute('src', /panels-day/)
  await expect(page.getByLabel('Username or email')).toHaveValue('fixture')
  await page.reload()
  await expect(themeToggle).toHaveAccessibleName('Appearance: Light → Dark')
  await expect(themeToggle.locator('.lucide-sun')).toHaveCount(1)
  await expect(artwork).toHaveAttribute('src', /panels-day/)
  await themeToggle.click()
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.emulateMedia({ colorScheme: 'light' })
  await expect(artwork).toHaveAttribute('src', /panels-night/)
  await expect(themeToggle).toHaveAccessibleName('Appearance: Dark → System')
  await expect(themeToggle.locator('.lucide-moon')).toHaveCount(1)
  await themeToggle.click()
  await expect(artwork).toHaveAttribute('src', /panels-day/)
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(themeToggle).toBeInViewport()
  await expect(form).toBeInViewport()
  expect((await title.boundingBox())!.y).toBeLessThan((await form.boundingBox())!.y)
  expect((await artwork.boundingBox())!.width).toBe(390)
})
test('login shows only explicitly published demo credentials', async ({ page }) => {
  await page.route('**/api/auth/me', route => route.fulfill({ status: 401, json: {} }))
  await page.route('**/api/local-demo-logins', route => route.fulfill({ status: 404 }))
  let published = false
  await page.route('**/assets/app/preview-demo.json', route => published
    ? route.fulfill({ json: [
      { login: 'employee', password: 'fixture-demo-password' },
      { login: 'administrator', password: 'fixture-admin-password' },
    ] })
    : route.fulfill({ status: 404 }))
  await page.goto('/')
  const card = page.getByRole('complementary', { name: 'Demo account' })
  await expect(card).toHaveCount(0)
  published = true
  await page.reload()
  await expect(card).toContainText('employee')
  await expect(card).toContainText('fixture-demo-password')
  await expect(card).toContainText('administrator')
  await expect(card).toContainText('fixture-admin-password')
  await expect(page.locator('link[rel="icon"]')).toHaveAttribute('href', '/assets/favicon.svg')
})
test('local launcher can show employee and administrator sign-ins', async ({ page }) => {
  await page.route('**/api/auth/me', route => route.fulfill({ status: 401, json: {} }))
  await page.route('**/api/local-demo-logins', route => route.fulfill({ json: [
    { login: 'employee', password: 'local-employee-fixture' },
    { login: 'administrator', password: 'local-administrator-fixture' },
  ] }))
  await page.goto('/')
  const card = page.getByRole('complementary', { name: 'Demo account' })
  await expect(card).toContainText('employee')
  await expect(card).toContainText('local-employee-fixture')
  await expect(card).toContainText('administrator')
  await expect(card).toContainText('local-administrator-fixture')
})
test('employee sees the server projection and can view then sign out', async ({ page }) => {
  await mockDirectory(page, false)
  await expect(page.getByRole('heading', { name: 'Organization', includeHidden: true })).toHaveCount(0)
  await expect(page.locator('.gm-menu').getByRole('separator', { includeHidden: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Administration', exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^(Create|Edit|Delete)$/ })).toHaveCount(0)
  await expect(page.getByRole('columnheader', { name: /Salary/ })).toHaveCount(0)
  await page.getByRole('button', { name: 'View', exact: true }).click()
  await expect(page.getByRole('dialog')).toContainText('Bauer')
  await page.getByRole('button', { name: 'Close' }).click()
  await page.getByRole('button', { name: 'Account', exact: true }).click()
  await page.getByText('Profile', { exact: true }).click()
  const profile = page.getByRole('dialog', { name: 'Profile' })
  await expect(profile).toContainText('fixture')
  await profile.getByRole('button', { name: 'Cancel', exact: true }).click()
  await page.getByRole('button', { name: 'Account', exact: true }).click()
  await page.getByText('Sign out', { exact: true }).click()
  await expect(page.getByLabel('Username or email')).toBeVisible()
})
test('admin creates, changes only a date, and confirms before deleting', async ({ page }) => {
  const writes = await mockDirectory(page, true)
  const actionCell = page.locator('tbody tr').first().getByRole('cell').last()
  await expect(actionCell.getByRole('button')).toHaveCount(3)
  for (const [index, name] of ['View', 'Edit', 'Delete'].entries()) {
    await expect(actionCell.getByRole('button').nth(index)).toHaveAccessibleName(name)
  }
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  const editor = page.locator('.gm-grid-edit-page')
  await expect(editor.getByLabel('First name *', { exact: true })).toHaveAttribute('aria-required', 'true')
  await expect(editor.getByLabel('Birth date', { exact: true })).toBeVisible()
  await editor.getByLabel('First name').fill('New')
  await editor.getByLabel('Last name').fill('Person')
  await expect(editor.getByLabel('Email *', { exact: true })).toHaveAttribute('type', 'email')
  await editor.getByLabel('Email *', { exact: true }).fill('new@example.test')
  await editor.getByRole('button', { name: 'Save' }).click()
  await expect(editor).toHaveCount(0)
  expect(writes[0]).toEqual(['POST', { first_name: 'New', last_name: 'Person', email: 'new@example.test', status: 'active' }])
  await page.getByRole('button', { name: 'Edit', exact: true }).click()
  await expect(editor.getByLabel('Last name *', { exact: true })).toHaveAttribute('aria-required', 'true')
  await expect(editor.getByLabel('Email *', { exact: true })).toHaveAttribute('type', 'email')
  const birthDate = editor.getByRole('textbox', { name: 'Birth date', exact: true })
  await birthDate.fill('04/12/1998')
  await birthDate.press('Tab')
  await editor.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('cell', { name: 'Apr 12, 1998', exact: true })).toBeVisible()
  expect(writes[1]).toEqual(['PATCH', { birth_date: '1998-04-12' }])
  const dialog = page.getByRole('dialog')
  await page.getByRole('button', { name: 'Delete', exact: true }).click()
  await expect(dialog.getByRole('heading')).toHaveText('Are you sure you want to delete?')
  await expect(dialog).toContainText('Anna Bauer will be removed from the employee directory.')
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  expect(writes).toHaveLength(2)
  await page.getByRole('button', { name: 'Delete', exact: true }).click()
  await dialog.getByRole('button', { name: 'Delete', exact: true }).click()
  await expect(page.getByText('No records found.')).toBeVisible()
  expect(writes[2][0]).toBe('DELETE')
})

test('sortable headers show priority badges and send the full ordered query', async ({ page }) => {
  await mockDirectory(page, false)
  const header = (name: string) => page.getByRole('columnheader').filter({ has: page.getByRole('button', { name: new RegExp('^' + name) }) })
  const priority = (name: string) => header(name).locator('.gm-sort-priority')
  async function click(name: string, expected: [string, string][]) {
    const request = page.waitForRequest(req => req.method() === 'POST' && req.url().endsWith('/query'))
    await header(name).getByRole('button').click()
    expect((await request).postDataJSON()).toMatchObject({
      page: 1, sort: expected.map(([field, direction]) => ({ field, direction }))
    })
  }
  await expect(page.locator('.gm-sort-priority')).toHaveCount(0)
  const table = page.locator('.gm-table')
  const top = () => table.evaluate(element => element.getBoundingClientRect().top)
  const initialTop = await top()
  let release!: () => void
  const held = new Promise<void>(resolve => { release = resolve })
  await page.route('**/api/employees/grid/query', async route => {
    await held
    await route.fallback()
  }, { times: 1 })
  await click('Last name', [['last_name', 'asc']])
  try {
    await expect(page.getByRole('progressbar')).toBeVisible()
    await expect(page.getByRole('cell', { name: 'Anna', exact: true })).toBeVisible()
    expect(await top()).toBe(initialTop)
  } finally { release() }
  await expect(page.locator('.gm-grid')).toHaveAttribute('aria-busy', 'false')
  expect(await top()).toBe(initialTop)
  await expect(priority('Last name')).toHaveText('1')
  await click('First name', [['last_name', 'asc'], ['first_name', 'asc']])
  await expect(priority('First name')).toHaveText('2')
  await expect(header('Email')).toHaveText('Email')
  await expect(header('Email').getByRole('button')).toHaveCSS('cursor', 'pointer')
  await expect(page.getByRole('columnheader', { name: 'Skills' }).getByRole('button')).toHaveCount(0)
  await click('Email', [['last_name', 'asc'], ['first_name', 'asc'], ['email', 'asc']])
  await expect(priority('Email')).toHaveText('3')
  await click('Last name', [['last_name', 'desc'], ['first_name', 'asc'], ['email', 'asc']])
  await expect(header('Last name')).toHaveAttribute('aria-sort', 'descending')
  await click('Last name', [['first_name', 'asc'], ['email', 'asc']])
  await expect(priority('First name')).toHaveText('1')
  await expect(priority('Email')).toHaveText('2')
  await click('Email', [['first_name', 'asc'], ['email', 'desc']])
  await click('Email', [['first_name', 'asc']])
  await click('First name', [['first_name', 'desc']])
  await click('First name', [])
  await expect(header('First name')).toBeVisible()
  await expect(page.locator('.gm-sort-priority')).toHaveCount(0)
})

test('quick filters keep focus across queries and combine text and date bounds', async ({ page }) => {
  await mockDirectory(page, false)
  await page.getByRole('button', { name: 'Quick filter', exact: true }).click()
  const row = page.getByRole('row', { name: 'Column quick filters' })
  const text = row.getByRole('textbox', { name: 'Filter Last name' })
  await expect(page.locator('.gm-filter-tools button')).toHaveCount(1)
  const fieldTops = await row.locator('td').evaluateAll(cells => cells.flatMap(cell => {
    const field = cell.querySelector('.v-field')
    return field ? [field.getBoundingClientRect().top] : []
  }))
  expect(fieldTops.length).toBeGreaterThan(1)
  expect(Math.max(...fieldTops) - Math.min(...fieldTops)).toBeLessThanOrEqual(1)
  const query = () => page.waitForRequest(req => req.method() === 'POST' && req.url().endsWith('/query'))
  const first = query()
  await text.fill('Bau')
  expect((await first).postDataJSON().filters).toEqual({ field: 'last_name', operator: 'containsFold', value: 'Bau' })
  await expect(text).toBeFocused()
  await row.getByLabel('Filter Birth date', { exact: true }).click()
  const dates = page.locator('.v-date-picker [data-v-date]:visible')
  const firstDay = await dates.nth(1).getAttribute('data-v-date')
  const lastDay = await dates.nth(3).getAttribute('data-v-date')
  await dates.nth(1).click()
  await expect(page.getByRole('button', { name: 'Apply', exact: true })).toHaveCount(0)
  const second = query()
  await dates.nth(3).click()
  expect((await second).postDataJSON().filters.and).toContainEqual({ field: 'birth_date', operator: 'between', value: [firstDay, lastDay] })
  await expect(row.getByRole('spinbutton', { name: 'Filter Department id' })).toBeVisible()
  await expect(row.getByRole('combobox', { name: 'Filter Status' })).toBeVisible()
  const cleared = query()
  await page.getByRole('button', { name: 'Clear quick filters' }).click()
  expect((await cleared).postDataJSON().filters).toBeUndefined()
  await expect(row).toBeHidden()
  await expect(page.getByRole('button', { name: 'Quick filter', exact: true })).toHaveAttribute('aria-expanded', 'false')
})

test('date filters can require confirmation for an individual field', async ({ page }) => {
  await mockDirectory(page, false)
  await page.route('**/api/employees/grid/schema', async route => {
    const schema = fixture<GridSchema>('schema')
    schema.fields.find(field => field.id === 'birth_date')!.confirmDateFilter = true
    await route.fulfill({ json: schema })
  })
  await page.reload()
  await page.getByRole('button', { name: 'Quick filter', exact: true }).click()
  await page.getByLabel('Filter Birth date', { exact: true }).click()
  await page.getByRole('button', { name: 'Until', exact: true }).click()
  const day = page.locator('.v-date-picker [data-v-date]:visible').first()
  const cutoff = await day.getAttribute('data-v-date')
  await day.click()
  const request = page.waitForRequest(req => req.method() === 'POST' && req.url().endsWith('/query'))
  await page.getByRole('button', { name: 'Apply', exact: true }).click()
  expect((await request).postDataJSON().filters.or).toEqual(['eq', 'before'].map(operator => ({ field: 'birth_date', operator, value: cutoff })))
})

test('returning to a view restores its column filter in the first query', async ({ page }) => {
  await mockDirectory(page, false, true, true)
  await page.getByRole('button', { name: 'Quick filter', exact: true }).click()
  const name = page.getByRole('textbox', { name: 'Filter Last name' })
  await name.fill('Bau')
  const apps = page.getByRole('group', { name: 'Applications' })
  await apps.getByRole('button', { name: 'Projects' }).click()
  await expect(page.getByRole('heading', { name: 'Projects', exact: true })).toBeVisible()
  await expect(name).toBeHidden()
  const firstQuery = page.waitForRequest(req => req.url().endsWith('/api/employees/grid/query'))
  await apps.getByRole('button', { name: 'Directory' }).click()
  expect((await firstQuery).postDataJSON().filters).toEqual({ field: 'last_name', operator: 'containsFold', value: 'Bau' })
  await expect(name).toHaveValue('Bau')
})

test('the app rail stays aligned when the contextual drawer closes and can switch applications', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await mockDirectory(page, false, true)
  const nav = page.getByRole('navigation', { name: 'Main navigation' })
  const apps = nav.getByRole('group', { name: 'Applications' })
  const directory = apps.getByRole('button', { name: 'Directory' })
  await expect(apps.getByText('Gomnium', {exact:true})).toContainText('Gomnium')
  await expect(nav.getByRole('heading')).toHaveText(['People', 'Organization'])
  await expect(nav.locator('.gm-menu').getByRole('separator')).toHaveCount(1)
  const toggle = nav.getByRole('button', { name: 'Collapse navigation' })
  const centerX = async (locator: typeof toggle) => {
    const box = (await locator.boundingBox())!
    return box.x + box.width / 2
  }
  const x = await centerX(directory)
  await toggle.click()
  await expect(nav.getByRole('listitem', { name: 'Employees', exact: true })).toBeVisible()
  await expect(apps.getByText('Gomnium', {exact:true})).toBeVisible()
  await expect(nav.getByRole('button', { name: 'Expand navigation' })).toBeVisible()
  expect(await centerX(directory)).toBeCloseTo(x, 0)
  await apps.getByRole('button', { name: 'Projects' }).click()
  await expect(page.getByRole('heading', { name: 'Projects', exact: true })).toBeVisible()
  await expect(page.getByRole('columnheader').first()).toHaveText('Actions')
  await expect(nav.getByRole('heading')).toHaveText(['Work'])
  await expect(nav.locator('.gm-menu').getByRole('separator')).toHaveCount(0)
  await expect(nav.getByRole('button', { name: 'Collapse navigation' })).toBeVisible()
  await directory.click()
  await expect(page.getByRole('heading', { name: 'Employees', exact: true })).toBeVisible()
})

test('the footer uses server sizes, row ranges and page counts', async ({ page }) => {
  await mockDirectory(page, false)
  const rows = fixture<GridPage>('page').rows
  await page.route('**/api/employees/grid/query', async route => {
    const query = route.request().postDataJSON()
    const total = 31, pageSize = query.pageSize, number = query.page
    const data = fixture<GridPage>('page')
    const count = Math.min(pageSize, total - (number - 1) * pageSize)
    data.rows = Array.from({ length: count }, (_, index) => ({ ...rows[index % rows.length], key: 'fixture-' + index }))
    data.pagination = { page: number, pageSize, totalRows: total, totalPages: Math.ceil(total / pageSize),
      hasPrevious: number > 1, hasNext: number * pageSize < total }
    return route.fulfill({ json: data })
  })
  const footer = page.locator('.v-data-table-footer')
  const size = footer.getByRole('combobox', { name: /Items per page/ })
  async function selectSize(value: string) {
    await size.press('ArrowDown')
    await page.getByRole('option', { name: value, exact: true }).click()
  }
  await expect(size).toHaveValue('10')
  await selectSize('25')
  await expect(footer).toContainText('1-25 of 31')
  await selectSize('10')
  await expect(footer).toContainText('1-10 of 31')
  await footer.getByRole('button', { name: 'Last page' }).click()
  await expect(footer).toContainText('31-31 of 31')
  await expect(footer.getByRole('button', { name: 'Next page' })).toBeDisabled()
  await selectSize('25')
  await expect(footer).toContainText('1-25 of 31')
})

test('A monitoring-only role opens the dashboard and retains the most recent job failure after recovery', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await mockDirectory(page, true)
  let overdue = true
  await page.route('**/api/settings/overview', route => route.fulfill({ json: {
    attention: overdue ? [{ id: 'app/import', titleKey: 'monitor.job_overdue', detail: 'Outbound import', path: '/imports' }] : [],
    databases: [{ name: 'primary', open: 5, inUse: 3, idle: 2, maxOpen: 8 }],
    caches: [{ name: 'memory', available: true, entries: 9, hits: 3, misses: 1, payloadBytes: 64 }],
    scheduler: { status: 'running', total: 1, active: 0, nextRun: '2026-11-29T12:00:00Z' }
  } }))
  await page.route('**/api/settings/scheduler', route => route.fulfill({ json: { status: 'running', jobs: [{
    id: '1', name: 'database.ping.primary', schedule: 'interval', runs: 3, failures: 1, running: 0,
    outcome: 'success', lastFailedAt: '2026-11-28T12:00:00Z', lastError: 'database connection check failed'
  }] } }))
  await page.getByRole('button', { name: 'Administration', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Users & sessions' })).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Dashboard', exact: true })).toBeVisible()
  const attention = page.getByRole('region', { name: 'Attention needed' })
  await expect(attention).toContainText('Outbound import')
  await expect(attention.getByRole('link', { name: 'Open details' })).toHaveAttribute('href', '/imports')
  overdue = false
  await page.getByRole('button', { name: 'Refresh' }).click()
  await expect(attention).toHaveCount(0)
  await expect(page.getByText('75%', { exact: true })).toBeVisible()
  await expect(page.getByText('64 B', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'View jobs' }).click()
  await expect(page.getByRole('cell', { name: 'Succeeded' })).toBeVisible()
  await expect(page.getByText('database connection check failed', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Directory', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Employees', exact: true })).toBeVisible()
})

test('leaving a dirty full-page employee editor preserves the draft until discard', async ({page}) => {
  const writes = await mockDirectory(page, true, true)
  const nav = page.getByRole('navigation', {name:'Main navigation'})
  await page.getByRole('button', {name:'Edit',exact:true}).click()
  const editor = page.locator('.gm-grid-edit-page')
  const originalURL = page.url()
  await editor.getByLabel('First name').fill('Unsaved')
  await nav.getByRole('listitem',{name:'Departments',exact:true}).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('button',{name:'Keep editing'}).click()
  await expect(editor.getByLabel('First name')).toHaveValue('Unsaved')
  await expect(page).toHaveURL(originalURL)
  await nav.getByRole('group',{name:'Applications'}).getByRole('button',{name:'Projects'}).click()
  await dialog.getByRole('button',{name:/discard/i}).click()
  await expect(page.getByRole('heading',{name:'Projects',exact:true})).toBeVisible()
  expect(writes).toHaveLength(0)
})
