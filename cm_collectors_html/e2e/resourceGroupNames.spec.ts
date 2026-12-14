import { test, expect } from '@playwright/test'

test('管理员通过实际分组面板改名和清空，普通用户只读', async ({page}) => {
  test.setTimeout(90000)
  const library = { id:'lib', name:'演示库', status:true, filesRelatedPerformerBases:[],
    filesBasesSetting:{config_json_data:JSON.stringify({resourcesShowMode:'coverPoster',mergeResourceGroups:true})} }
  const members = ['上集','下集'].map((title,i)=>({title,id:'r'+i,filesBases_id:'lib',associationGroupId:'series',
    abstract:'',status:true,stars:0,hot:0,score:0,tags:[],performers:[],directors:[],dramaSeries:[],coverPoster:'',subtitle:'',issueNumber:''}))
  let admin = true
  let readerSummaries = 0
  let saved = {name:'',version:''}
  const writes:unknown[] = []
  const errors:string[] = []
  page.on('pageerror', e=>errors.push(e.message))
  await page.route('**/api/**',async route=>{
    const path = new URL(route.request().url()).pathname
    let data:unknown = []
    switch(path){
      case '/api/auth/status':
        data={enabled:true,initialized:true,identity:{enabled:true,authenticated:true,userId:admin?'admin':'reader',username:'tester',admin,guest:false,mustChangePassword:false}}
        break
      case '/api/app/data':
        data={appConfig:{homeMode:'classic',appearanceStyle:'modern',theme:'bright'},filesBases:[library],performerBases:[]}
        break
      case '/api/filesBases/info/lib': data=library; break
      case '/api/tag/data/lib': data={tagClass:[],tag:[]}; break
      case '/api/filesBases/resourceGroupDisplay': data=true; break
      case '/api/resource/dataList': data={dataList:members,total:2}; break
      case '/api/resource/groups/summaries':
        if (!admin && ++readerSummaries === 1) {
          await route.fulfill({status:503,json:{status:false,msg:'暂时不可用'}})
          return
        }
        data={dataList:[{id:'series',filesBasesId:'lib',name:saved.name,count:2,preview:members}],total:1}
        break
      case '/api/resource/groups/lib/series': data=members; break
      case '/api/resource/groups/names': data=saved.name?{series:saved}:{}; break
      case '/api/resource/groups/manage/rename': {
        const body=route.request().postDataJSON()
        writes.push(body)
        saved={name:body.name,version:body.name?'v1':''}
        data=saved
        break
      }
    }
    await route.fulfill({json:{status:true,statusCode:0,data}})
  })
  const edit = async (value:string) => {
    await page.getByTitle('开启管理模式').click()
    await page.locator('.resource-selectable').first().click()
    await page.getByRole('button',{name:'查看分组'}).click()
    const panel=page.locator('.resource-group-panel--editable')
    await panel.getByText('编辑组名').click()
    const input=panel.getByRole('textbox',{name:'组名'})
    await expect(input).toHaveValue(saved.name)
    await input.fill(value)
    await panel.getByText('保存').click()
    await expect(panel.getByText(value.trim() || '未设置组名',{exact:true})).toBeVisible()
    await page.getByTitle('关闭管理模式').click()
    await expect(page.locator('.resource-group-stack')).toHaveCount(1)
  }
  await page.goto('/')
  const title = page.locator('.resource-group-stack .title')
  await expect(title).toHaveText('上集')
  await edit('  系列🎬  ')
  await expect(title).toHaveText('系列🎬')
  await expect(page.locator('.resource-group-stack .resource-group-mark')).toHaveCount(0)
  await page.getByTitle('独立显示',{exact:true}).click()
  await expect(page.locator('.content-right-click-menu .title')).toHaveText(['上集','下集'])
  await page.getByTitle('合并同组',{exact:true}).click()
  await expect(title).toHaveText('系列🎬')
  admin=false
  await page.reload()
  await expect(title).toHaveText('系列🎬')
  await expect(page.getByTitle('开启管理模式')).not.toBeVisible()
  expect(readerSummaries).toBe(2)
  admin=true
  await page.reload()
  await edit('')
  await expect(title).toHaveText('上集')
  expect(writes).toEqual([
    {filesBasesId:'lib',groupId:'series',name:'系列🎬',version:''},
    {filesBasesId:'lib',groupId:'series',name:'',version:'v1'},
  ])
  expect(errors).toEqual([])
})
