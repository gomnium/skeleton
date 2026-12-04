import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'
import { loadPublication } from '../../../gomnium/locale/client/locale.mjs'
import { createClient, gridSource, initialDraft, writeBody } from '@gomnium/vue/core'
import type { GridField, GridPage, GridSchema, Translate } from '@gomnium/vue'
import { employeeDeleteMessage, employeeForm, recordId, resources } from '../resources.ts'

const fixture = <T>(name: string): T => JSON.parse(readFileSync(new URL('../../tests/testdata/employees-' + name + '.json', import.meta.url), 'utf8'))
const schema = fixture<GridSchema>('schema'), page = fixture<GridPage>('page')
const writable = (id: string): GridField => ({ type: 'string', ...schema.fields.find(f => f.id === id), id, views: { create: true, update: true } })

test('employee adapter filters DTO, reuses relation routes, and omits incomplete or unauthorized assignments', () => {
  const fields = ['email', 'department_id', 'updated_at'].map(id => writable(id))
  const record = { projects: { hasMore: true, items: [{ id: 7, name: 'Alpha' }] } }
  const ctx = { schema, mode: 'update' as const, fields, record }
  const partial = employeeForm(ctx, ['employees.projects:update'])
  assert.deepEqual(partial.fields.map(f => f.id), ['email', 'department_id', 'projects'])
  assert.equal(partial.fields[2].readOnly, true)
  record.projects.hasMore = false
  const locked = employeeForm(ctx, [])
  assert.equal(locked.fields[2].readOnly, true)
  assert.deepEqual(writeBody(locked.fields, {}, { projects: [] }, 'update'), {})
  const form = employeeForm(ctx, ['employees.projects:update'])
  assert.equal(form.fields[1].relation?.optionsRoute, 'employees.department_options')
  assert.deepEqual(form.record.project_ids, [7])
  const initial = initialDraft(form.fields, form.record)
  assert.deepEqual(writeBody(form.fields, initial, { ...initial, project_ids: [] }, 'update'), { project_ids: [] })
})
test('skeleton key adapter preserves integer IDs beyond JavaScript precision and rejects foreign formats', () => {
  assert.equal(recordId({ key: 'g1:[["integer","9007199254740993"]]' }), '9007199254740993')
  for (const key of ['3', 'g1:[["string","1"]]', 'g1:[["integer","1"],["integer","2"]]', 'g1:[["integer","../1"]]']) {
    assert.throws(() => recordId({ key }))
  }
})
test('grid adapter uses actual schema, query, option, create, patch, delete and detail bindings', async () => {
  const calls: [string, string | undefined, RequestInit['body']][] = []
  const client = createClient({ fetch: async (path, init) => { calls.push([String(path), init?.method, init?.body]); return Response.json({}) } })
  const source = gridSource(client, resources[0]), row = page.rows[0]
  await source.schema()
  await source.query({ page: 2, pageSize: 25 })
  await source.call('employees.project_options', { body: { q: 'Alpha', page: 1 } })
  await source.call('employees.details', { row })
  await source.call('employees.create', { body: { first_name: 'A' } })
  await source.call('employees.edit', { row, body: { birth_date: null } })
  await source.call('employees.delete', { row })
  assert.deepEqual(calls.map(([url, method]) => [method, url]), [['GET', '/api/employees/grid/schema'],
    ['POST', '/api/employees/grid/query'], ['POST', '/api/employees/grid/project_options'],
    ['GET', '/api/employees/grid/record/id/1'], ['POST', '/api/employees/grid/create'], ['PATCH', '/api/employees/grid/record/id/1'], ['DELETE', '/api/employees/grid/record/id/1']])
  await source.viewSchema!('update')
  assert.equal(calls.at(-1)?.[0], '/api/employees/grid/schema/view/update')
  assert.deepEqual(JSON.parse(String(calls[5][2])), { birth_date: null })
  assert.throws(() => source.call('employees.unsupported'))
  assert.equal(gridSource(client, resources[1]).supports('departments.edit'), false)
})

test('employee confirmation and pagination use the published application catalogs', async () => {
  const base = new URL('https://example.test/assets/locales/')
  const directory = new URL('../../public/assets/locales/', import.meta.url)
  const fetchCatalog: typeof fetch = async url =>
    new Response(readFileSync(new URL(new URL(String(url)).pathname.split('/').at(-1)!, directory)))

  for (const [language, label, named, unnamed] of [
    ['en', 'Rows per page', 'Anna Bauer will be removed from the employee directory.', 'This employee will be removed from the employee directory.'],
    ['de', 'Zeilen pro Seite', 'Anna Bauer wird aus dem Mitarbeiterverzeichnis entfernt.', 'Dieser Mitarbeitende wird aus dem Mitarbeiterverzeichnis entfernt.']
  ]) {
    const publication = await loadPublication(base, language, { fetch: fetchCatalog })
    const t: Translate = (key, fallback, data) => key ? publication.translate(key, data) : fallback ?? ''
    assert.equal(t('ui.rows_per_page'), label)
    assert.equal(employeeDeleteMessage(page.rows[0], t), named)
    assert.equal(employeeDeleteMessage({ values: {} }, t), unnamed)
  }
})
