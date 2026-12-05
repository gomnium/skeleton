import { expect, test } from '@playwright/test'

test('SQL history is requested only when opened and stays scoped to its pool', async ({ page }) => {
  const requested: string[] = []
  const sql = 'SELECT "name" FROM "employees" WHERE "id" = $1'
  await page.route('**/api/**', route => {
    const url = new URL(route.request().url())
    let json: unknown = []
    if (url.pathname.endsWith('/me')) json = {
      user: {id:'tester'}, permissions:['settings:read','policy:manage'],
      applications:[{id:'administration',api:1}],
    }
    if (url.pathname.endsWith('/overview')) {
      const pool = url.searchParams.get('slowQueries')
      if (pool) {
        requested.push(pool)
        json = {count:1, thresholdMs:500, recent:[{at:'2026-12-04T10:00:00Z',durationMs:810,sql}]}
      } else json = {databases:['main','other'].map(name => ({
        name, open:2, inUse:1, idle:1, maxOpen:10, slowQueries:{thresholdMs:500,count:1}
      })),caches:[],scheduler:{status:'running',total:0}}
    }
    return route.fulfill({json})
  })
  await page.goto('/administration/settings/dashboard')
  const main = page.getByRole('article').filter({hasText:'main'})
  await expect(main).toContainText('500 ms')
  expect(requested).toEqual([])
  await main.getByRole('button',{name:'Slow queries'}).click()
  await main.getByRole('button',{name:/employees/}).click()
  await expect(page.getByRole('dialog')).toContainText(sql)
  await page.getByRole('button',{name:'Close', exact:true}).click()
  await expect(page.getByRole('article').filter({hasText:'other'}).getByText('Open connections')).toBeVisible()
  expect(requested).toEqual(['main'])
})
