import { test,expect } from '@playwright/test'

test('compose a drawer, preview it, then save the nested changes',async({page})=>{
  const inventory={directory:[{id:'employees',title:'Employees',path:'/directory/employees'}]}
  let entries:any[]=[]
  await page.route('**/api/**',async route=>{
    const req=route.request(),path=new URL(req.url()).pathname
    if(path.endsWith('/me'))return route.fulfill({json:{user:{id:'tester'},permissions:['navigation:manage-drawers','navigation:edit-points'],pages:{administration:[{id:'administration.navigation',title:'Navigation',path:'/administration/administration/navigation'}]},applications:[{id:'administration',api:1}]}})
    if(path.endsWith('/roles'))return route.fulfill({json:{pages:inventory}})
    if(path.endsWith('/navigation')){
      if(req.method()==='POST'){entries=req.postDataJSON().entries;return route.fulfill({status:204})}
      return route.fulfill({json:{entries,pages:inventory,applicationModules:['directory']}})
    }
    return route.fulfill({json:[]})
  })
  await page.goto('/administration/administration/navigation')
  const editor=page.locator('.builder')
  const drawer = editor.getByRole('row').filter({ has: page.getByRole('cell',{name:'Directory',exact:true}) })
  await expect(editor.getByRole('tab')).toHaveCount(0)
  await drawer.getByRole('button',{name:'Edit navigation points'}).click()
  await expect(editor.getByRole('heading',{name:'Directory layout'})).toBeVisible()
  await editor.getByRole('button',{name:'＋ group'}).click()
  await editor.getByLabel('Navigation label').fill('Settings')
  await editor.getByRole('button',{name:'Employees /directory/employees'}).click()
  await editor.getByRole('button',{name:'Entry icon'}).click()
  await page.getByRole('textbox',{name:'Search icons',exact:true}).fill('user')
  await page.getByRole('button',{name:'mdi-account',exact:true}).click()
  await editor.getByRole('button',{name:'Unused only'}).click()
  await expect(editor.getByText('No matching routes.')).toBeVisible()
  await editor.getByRole('button',{name:'Preview',exact:true}).click()
  await editor.getByRole('button',{name:'Settings',exact:true}).click()
  await expect(editor.getByRole('main').getByRole('button',{name:'Employees',exact:true})).toBeVisible()
  expect(entries).toHaveLength(0)
  await editor.getByRole('button',{name:'Save',exact:true}).click()
  await expect.poll(()=>entries.length).toBe(2)
  expect(entries[1]).toMatchObject({parent:entries[0].id,target:'directory/employees',icon:'mdi-account'})
})

test('a role with the Navigation route can read the drawers grid without either edit action', async ({page}) => {
  await page.route('**/api/**', route => {
    const path = new URL(route.request().url()).pathname
    if (path.endsWith('/me')) return route.fulfill({json:{
      user:{id:'viewer'}, permissions:[], applications:[{id:'administration',api:1}],
      pages:{administration:[{id:'administration.navigation',component:'administration.navigation',title:'Navigation',path:'/administration/administration/navigation'}]}
    }})
    if (path.endsWith('/navigation')) return route.fulfill({json:{entries:[],pages:{directory:[]},applicationModules:['directory']}})
    if (path.endsWith('/menu')) return route.fulfill({json:[{id:'nav',owner:'administration',kind:'link',title:'Navigation',target:'administration/administration.navigation'}]})
    return route.fulfill({json:[]})
  })
  await page.goto('/administration/administration/navigation')
  const editor = page.locator('.builder')
  await expect(editor.getByRole('cell',{name:'Directory',exact:true})).toBeVisible()
  for (const name of ['Add drawer','Drawer settings','Edit navigation points']) {
    await expect(editor.getByRole('button',{name,exact:true})).toHaveCount(0)
  }
})

test('drawer rows show the chosen icon and offer delete or restore according to origin', async ({page}) => {
  const custom = '_drawer-6a56941c-554c-4566-a814-6416ba553886'
  const drawers:Record<string,{title:string;icon:string;position:number}> = {
    [custom]:{title:'Operations',icon:'folder',position:100},
    administration:{title:'Admin tools',icon:'folder',position:1}
  }
  const writes:unknown[] = []
  await page.route('**/api/**', route => {
    const path = new URL(route.request().url()).pathname
    if (path.endsWith('/me')) return route.fulfill({json:{
      user:{id:'manager'}, permissions:['navigation:manage-drawers'], applications:[{id:'administration',api:1}],
      pages:{administration:[{id:'administration.navigation',title:'Navigation',path:'/administration/administration/navigation'}]}
    }})
    if (path.endsWith('/navigation')) {
      if (route.request().method()==='POST') {
        const body = route.request().postDataJSON()
        writes.push(body)
        delete drawers[body.drawer]
        return route.fulfill({status:204})
      }
      return route.fulfill({json:{entries:[],drawers,pages:{administration:[]},applicationModules:[]}})
    }
    return route.fulfill({json:[]})
  })
  await page.goto('/administration/administration/navigation')
  const rows = page.locator('.builder').getByRole('row')
  const customRow = rows.filter({hasText:'Operations'})
  const pluginRow = rows.filter({hasText:'Admin tools'})
  await expect(customRow.getByRole('cell',{name:'Operations'}).locator('.v-icon')).toBeVisible()
  await expect(pluginRow.getByRole('button',{name:'Delete drawer'})).toHaveCount(0)
  await expect(customRow.getByRole('button',{name:'Restore plugin defaults'})).toHaveCount(0)
  await customRow.getByRole('button',{name:'Delete drawer'}).click()
  expect(writes).toHaveLength(0)
  await page.getByRole('dialog').getByRole('button',{name:'Delete drawer'}).click()
  await expect(customRow).toHaveCount(0)
  expect(writes[0]).toMatchObject({drawer:custom,settings:{delete:true}})
  await pluginRow.getByRole('button',{name:'Restore plugin defaults'}).click()
  await page.getByRole('dialog').getByRole('button',{name:'Restore defaults'}).click()
  await expect(rows.filter({hasText:'Administration'})).toBeVisible()
  expect(writes[1]).toMatchObject({drawer:'administration',reset:true})
})
