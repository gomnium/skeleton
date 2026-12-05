import { test, expect, type Page } from '@playwright/test'
import type { GridPageResource } from '@gomnium/vue'

// Exercise the stock standalone page with no Directory components or permissions.
async function warehouse(page: Page, editable: boolean) {
  const base = '/api/inventory/grid'
  const resource: GridPageResource = {
    base, keyFormat: 'raw', viewSchemas: editable, detail: 'stock.read',
    routes: {
      'stock.read': { method: 'GET', operation: 'record', keys: ['code'] },
      'stock.patch': { method: 'PATCH', operation: 'record', keys: ['code'] },
      'stock.labels': { method: 'POST', operation: 'labels' }
    }
  }
  const actions = [{id:'edit',route:'stock.patch',enabled:true,placement:'row'}]
  const common = {version:'1',schemaVersion:'1',actions}
  const schema = {
    ...common, columns:['title'], grid:{id:'stock',rowActions:true,pagination:false,pageSize:10},
    fields:[
      {id:'title',type:'string',label:'Product',component:'file',inputType:'hidden',views:{table:true,detail:true,update:true}},
      {id:'labels',type:'relation',label:'Labels',views:{detail:true},readOnly:true,roleRequired:{update:true},
        relation:{multiple:true,valueType:'string',optionsRoute:'stock.labels',
          assignment:{input:'label_codes',valueField:'code',labelField:'caption',update:true}}}
    ]
  }
  const row = {key:'bin+9',values:{title:'Paper'},actions:{edit:{enabled:true}}}
  const records = {...common,gridId:'stock',rows:[row],pagination:{page:1,pageSize:10,totalRows:1}}
  const writes: unknown[] = []
  await page.route('**/api/**', async route => {
    const req = route.request()
    const path = new URL(req.url()).pathname
    if (path.endsWith('/me')) return route.fulfill({json:{user:{id:'viewer'},permissions:[],applications:[],pages:{
      _frontend:[{id:'supplies',title:'Supplies',path:'/pages/supplies',component:'grid:stock',grid:'stock',gridResource:resource}]
    }}})
    if (path === base + '/query') return route.fulfill({json:records})
    if (path === base + '/schema' || path === base + '/schema/view/update') return route.fulfill({json:schema})
    if (path === base + '/labels') return route.fulfill({json:{
      options:[{value:'A',label:'Amber'},{value:'R',label:'Ruby'}],pagination:{hasNext:false}
    }})
    if (path === base + '/record/code/bin%2B9') {
      if (req.method() === 'PATCH') {
        writes.push(req.postDataJSON())
        return route.fulfill({status:204})
      }
      return route.fulfill({json:{...row.values,labels:{items:[{code:'A',caption:'Amber'}],hasMore:false}}})
    }
    return route.fulfill({status:404,json:{code:'unexpected_route'}})
  })
  await page.goto('/pages/supplies')
  await expect(page.getByRole('cell',{name:'Paper'})).toBeVisible()
  return writes
}

test('standalone grid projects assignments and protects a draft on browser Back', async ({page}) => {
  const writes = await warehouse(page, true)
  await page.getByRole('button',{name:'Edit', exact:true}).click()
  // An unregistered component name must never become an arbitrary HTML input type.
  await expect(page.getByLabel('Product',{exact:true})).toHaveAttribute('type','text')
  const labels = page.getByRole('combobox',{name:'Labels *',exact:true})
  await expect(labels).toBeVisible()
  await expect(page.getByText('Amber',{exact:true})).toBeVisible()
  await labels.click()
  await page.getByRole('option',{name:'Ruby'}).click()
  await labels.press('Escape')
  const editURL = page.url()
  await page.evaluate(() => history.back())
  await page.getByRole('button',{name:'Keep editing'}).click()
  await expect(page).toHaveURL(editURL)
  await page.getByRole('button',{name:'Save',exact:true}).click()
  await expect.poll(() => writes).toEqual([{label_codes:['A','R']}])
  await expect(page).toHaveURL(/\/pages\/supplies$/)
})

test('table-only page suppresses stock actions even if the source advertises custom forms', async ({page}) => {
  await warehouse(page, false)
  await expect(page.getByRole('button',{name:'Edit', exact:true})).toHaveCount(0)
  await expect(page.getByRole('columnheader',{name:'Actions'})).toHaveCount(0)
})
