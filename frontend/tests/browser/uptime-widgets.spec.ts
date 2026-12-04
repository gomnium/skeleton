import { test, expect } from '@playwright/test'
import { readFileSync } from 'node:fs'

test.beforeEach(async ({ page }) => {
  await page.route('**/api/**', async route => {
    const path = new URL(route.request().url()).pathname
    let response: unknown = []
    if (path === '/api/auth/me') response = {user:{id:'fixture'}, permissions:['settings:read'], applications:[{id:'administration',api:1}]}
    if (path.endsWith('/overview')) response = {attention:[],databases:[{name:'main',maxOpen:10,open:2}],caches:[{name:'main',available:true,entries:17,hits:3,misses:1,payloadBytes:64}],scheduler:{status:'running',total:1}}
    if (path.endsWith('/grid/table') || path.endsWith('/grid/query')) {
      const fixture = path.endsWith('/table') ? 'schema' : 'page'
      const data = JSON.parse(readFileSync(new URL('../../../tests/testdata/employees-'+fixture+'.json',import.meta.url),'utf8'))
      data.actions = [{id:'create',enabled:true,placement:'toolbar',route:'uptime_checks.create',labelKey:'monitor.add_check'}]
      if (data.grid) data.grid.id = 'uptime_checks'
      else { data.gridId = 'uptime_checks'; data.rows = [] }
      response = data
    }
    await route.fulfill({ json: response })
  })
})

test('drag a dashboard card, hide it, and restore it after reload', async ({page}) => {
  await page.goto('/administration/settings/dashboard')
  const edit = async () => {
    await page.locator('.gm-page-actions button[aria-haspopup="menu"]').last().click()
    await page.getByText('Widgets',{exact:true}).click()
  }
  await edit()
  const cards = page.locator('.gm-widget-edit')
  const db = cards.filter({has:page.locator('.gm-widget-label',{hasText:'Database'})})
  const cache = cards.filter({has:page.locator('.gm-widget-label',{hasText:'Cache'})})
  const handle = cache.getByRole('group')
  const start = (await handle.boundingBox())!
  const destination = (await db.boundingBox())!
  const count = cache.getByText('17',{exact:true})
  const before = (await count.boundingBox())!
  const x = start.x + start.width / 2, y = start.y + start.height / 2
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x + 32, y + 24, {steps: 4})
  await expect.poll(async () => Math.round((await count.boundingBox())!.x - before.x)).toBe(32)
  await expect.poll(async () => Math.round((await count.boundingBox())!.y - before.y)).toBe(24)
  await page.mouse.move(destination.x + destination.width / 2, destination.y + destination.height / 2, {steps: 8})
  await page.mouse.up()
  await expect(cards.nth(1)).toContainText('Cache')
  await db.getByRole('button').click()
  await expect(cards.last()).toHaveClass(/gm-widget-hidden/)
  await page.getByRole('button',{name:'Done'}).click()
  await page.reload()
  await expect(page.getByRole('heading',{name:/Cache/})).toBeVisible()
  await expect(page.getByRole('heading',{name:/Database/})).toHaveCount(0)
  await edit()
  await cards.last().getByRole('button').click()
  await page.getByRole('button',{name:'Done'}).click()
  await expect(page.getByRole('heading',{name:/Database/})).toBeVisible()
})

test('new checks and newly added SFTP folders start pristine', async ({page}) => {
  await page.goto('/administration/settings/uptime')
  const add = page.getByRole('button',{name:'Add check'})
  await add.click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByText('Enter a name.')).toHaveCount(0)
  await expect(dialog.getByRole('button',{name:'Save'})).toBeDisabled()
  await dialog.getByLabel('Name',{exact:true}).fill('test')
  await dialog.getByLabel('Name',{exact:true}).fill('')
  await expect(dialog.getByText('Enter a name.')).toBeVisible()
  await expect(dialog.getByText('Enter a hostname or IP address.')).toHaveCount(0)
  await dialog.getByRole('combobox',{name:'Protocol',exact:true}).press('ArrowDown')
  await page.getByRole('option',{name:'sftp',exact:true}).click()
  await dialog.getByRole('button',{name:'Add folder'}).click()
  await expect(dialog.getByLabel('Folder',{exact:true})).toBeVisible()
  await expect(dialog.getByText('Enter a unique folder path.')).toHaveCount(0)
  await dialog.getByRole('button',{name:'Cancel'}).click()
  await add.click()
  await expect(dialog.getByText('Enter a name.')).toHaveCount(0)
})
