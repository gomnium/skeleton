// Invoked only by dev/verify-local.sh --browser, against its private server.
import { chromium, expect } from '@playwright/test'

const { GOMNIUM_ORIGIN: origin, GOMNIUM_SMOKE_NONCE: nonce, GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD: password } = process.env
if (!/^http:\/\/127\.0\.0\.1:\d+$/.test(origin) || !nonce || !password) {
  throw new Error('Run this check with dev/verify-local.sh --browser')
}
const proof = await fetch(origin + '/assets/verification.txt', { redirect: 'error' })
if (!proof.ok || await proof.text() !== nonce) throw new Error('Refusing to use an unrelated server')

const browser = await chromium.launch()
try {
  const page = await browser.newPage({ locale: 'en-US' })
  page.setDefaultTimeout(20000)
  page.on('response', response => {
    if (response.status() >= 400 && new URL(response.url()).pathname.startsWith('/api/')) {
      console.error(response.status(), response.request().method(), new URL(response.url()).pathname)
    }
  })
  const button = (within, name) => within.getByRole('button', { name, exact: true })
  const editor = page.locator('.gm-grid-edit-page')
  const row = page.getByRole('row').filter({ hasText: 'live-check@example.test' })
  async function findRecord() {
    await expect(editor).toHaveCount(0, { timeout: 20000 })
    const heading = page.getByRole('columnheader', { name: /Last name/i })
    await heading.waitFor()
    if (await heading.getAttribute('aria-sort') !== 'ascending') {
      await heading.getByRole('button').click()
    }
    await row.waitFor()
  }
  // Address the page explicitly so changing the default drawer order is safe.
  await page.goto(origin + '/directory/employees')
  await page.getByLabel('Username or email').fill('administrator')
  await page.getByLabel('Password', { exact: true }).fill(password)
  await button(page, 'Sign in').click()
  await page.getByRole('columnheader', { name: /Last name/i }).waitFor()
  console.log('Signed in and opened the live employee grid.')
  await button(page, 'Create').click()
  await editor.getByLabel('First name').fill('Ada')
  await editor.getByLabel('Last name').fill('Aardvark')
  await editor.getByLabel('Email').fill('live-check@example.test')
  await button(editor, 'Save').click()
  await findRecord()
  await expect(row.getByRole('cell', { name: 'Ada', exact: true })).toBeVisible()
  await button(row, 'Edit').click()
  await editor.getByLabel('First name').fill('Adaline')
  await button(editor, 'Save').click()
  await expect(editor).toHaveCount(0, { timeout: 20000 })
  await page.reload()
  await findRecord()
  await expect(row.getByRole('cell', { name: 'Adaline', exact: true })).toBeVisible()
  console.log('Created and edited an employee. Reload confirmed persistence.')
} finally {
  await browser.close()
}
