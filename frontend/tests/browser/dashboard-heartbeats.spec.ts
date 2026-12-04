import { test, expect } from '@playwright/test'

test('recovered outage stays visible until acknowledged and real heartbeats remain available',async({page})=>{
  const started='2026-12-03T22:00:00Z', recovered='2026-12-03T22:05:00Z'
  let acknowledged=false
  await page.route('**/api/**',async route=>{
    const url=new URL(route.request().url())
    let json:unknown=[]
    if(url.pathname==='/api/auth/me')json={user:{id:'fixture'},permissions:['settings:read'],applications:[{id:'administration',api:1}]}
    if(url.pathname.endsWith('/overview'))json={attention:[{id:'review',titleKey:'monitor.role_reviews',detail:'101',path:'/administration/administration/roles'}],databases:[{name:'main',maxOpen:10,open:2}],caches:[],scheduler:{status:'running',total:1}}
    if(url.pathname.endsWith('/uptime'))json={jobStatus:'running',checks:[{id:'one',name:'Mail server',kind:'smtp',status:'up',checkedAt:recovered,lastDowntime:{started,recovered},acknowledged,history:[{status:'down',mode:'idle',at:started},{status:'up',mode:'live',at:recovered}]}]}
    if(url.pathname.endsWith('/acknowledge')){expect(route.request().postDataJSON()).toEqual({started});acknowledged=true;await route.fulfill({status:204});return}
    await route.fulfill({json})
  })
  await page.goto('/administration/settings/dashboard')
  await expect(page.getByRole('button',{name:'Statistics'})).toHaveAttribute('aria-pressed','true')
  await expect(page.locator('.gm-incident')).toContainText('Recovered')
  const before=await page.locator('.gm-uptime-card').boundingBox()
  await page.getByRole('button',{name:'Heartbeats'}).click()
  await expect(page.locator('.gm-beat')).toHaveCount(2)
  expect((await page.locator('.gm-uptime-card').boundingBox())!.height).toBeCloseTo(before!.height, 0)
  await expect(page.locator('.gm-beat-down')).toHaveAccessibleName(/Idle/)
  const notice=await page.locator('.gm-notices').boundingBox(), metrics=await page.locator('.gm-metrics').boundingBox()
  expect(notice!.width).toBeCloseTo(metrics!.width,0)
  await page.getByRole('button',{name:'Acknowledge'}).click()
  await expect(page.locator('.gm-incident')).toHaveCount(0)
  await expect(page.locator('.gm-history')).toContainText('Last downtime')
})
