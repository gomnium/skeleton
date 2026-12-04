import {test,expect} from '@playwright/test'

test('expand a language, browse application groups and translate across tabs', async({page})=>{
  const rows=[
    ['grids.departments.title','Departments','application','directory'],
    ['grids.departments.description','Teams across the organization','application','directory'],
    ['grids.employees.title','Employees','application','directory'],
    ['actions.edit','Edit','system','common'],
  ].map(([key,text,origin,owner])=>({key,origin,owner,source:{other:text},value:{other:''},missing:true,canSuggest:true}))
  let batches=0
  await page.route('**/api/**',async route=>{
    const url=new URL(route.request().url())
    let response:unknown=[]
    if(url.pathname==='/api/auth/me')response={user:{id:'fixture'},permissions:['policy:manage'],applications:[{id:'administration',api:1}]}
    if(url.pathname.endsWith('/translations'))response={languages:[
      {tag:'en',name:'English',default:true,total:4,translated:4},
      {tag:'af',name:'Afrikaans',default:false,total:4,translated:batches===2?4:0},
    ],entries:rows,version:'1',options:[],machineEnabled:true}
    if(url.pathname.endsWith('/fill')){
      expect(route.request().postDataJSON()).toEqual({language:'af',after:batches?'actions.edit':''})
      batches++
      if(batches===2)for(const row of rows){row.value.other='Translated';row.missing=false}
      response={next:batches===1?'actions.edit':'',saved:2,failed:0}
    }
    await route.fulfill({json:response})
  })
  await page.goto('/administration/administration/translations')
  await page.getByRole('button',{name:/Afrikaans/}).click()
  await page.getByRole('tab',{name:'Application',exact:true}).click()
  await page.getByRole('button',{name:/departments/i}).click()
  await expect(page.getByText('Teams across the organization')).toBeVisible()
  await page.getByLabel('Missing translations only').check()
  await page.getByRole('button',{name:'Auto-translate language'}).click()
  await expect(page.getByRole('button',{name:/Afrikaans/})).toContainText('100%')
  await expect(page.getByText('No matching messages.')).toBeVisible()
  expect(batches).toBe(2)
})
