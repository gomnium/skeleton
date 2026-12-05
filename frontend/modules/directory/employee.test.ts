import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'
import { loadPublication } from '@gomnium/locale-client'
import { formFields, projectAssignments, writeBody } from '@gomnium/vue/core'
import type { GridSchema, Translate } from '@gomnium/vue'

test('server projection keeps employee fields and relation assignments read-only for an employee', () => {
  const path = new URL('../../../tests/testdata/employees-schema.json', import.meta.url)
  const schema: GridSchema = JSON.parse(readFileSync(path, 'utf8'))
  const record = { projects: { hasMore: false, items: [] }, email: 'anna@example.test' }
  const fields = formFields(schema, 'update', record)
  const form = projectAssignments({ schema, mode: 'update', fields, record }, () => true)
  assert.deepEqual(writeBody(form.fields, record, { project_ids: [7], email: 'changed@example.test' }, 'update'), {})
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
    assert.equal(t('directory.employee_delete', undefined, { Name: 'Anna Bauer' }), named)
    assert.equal(t('directory.employee_delete', undefined, { Name: t('directory.this_employee') }), unnamed)
  }
})
