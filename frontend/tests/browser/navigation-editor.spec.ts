import { test,expect } from '@playwright/test'

test('compose a drawer, preview it, then save the nested changes',async({page})=>{
  const inventory={directory:[{id:'employees',title:'Employees',path:'/directory/employees'}]}
  let entries:any[]=[]
  await page.route('**/api/**',async route=>{
    const req=route.request(),path=new URL(req.url()).pathname
    if(path.endsWith('/me'))return route.fulfill({json:{user:{id:'tester'},permissions:['policy:manage'],applications:[{id:'administration',api:1}]}})
    if(path.endsWith('/roles'))return route.fulfill({json:{pages:inventory}})
    if(path.endsWith('/navigation')){
      if(req.method()==='POST'){entries=req.postDataJSON().entries;return route.fulfill({status:204})}
      return route.fulfill({json:{entries,applicationModules:['directory']}})
    }
    return route.fulfill({json:[]})
  })
  await page.goto('/administration/administration/navigation')
  const editor=page.locator('.builder')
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
