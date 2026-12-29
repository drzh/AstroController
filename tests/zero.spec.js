const {test,expect}=require('@playwright/test')
const {spawn}=require('node:child_process')
const {createInterface}=require('node:readline')

test('Zero Check requires fresh confirmation for every pair of manual zeros',async({page},info)=>{
 const child=spawn('go',['run','./tests/zerohost.go',info.outputPath('data')],{stdio:['pipe','pipe','inherit']})
 const lines=createInterface({input:child.stdout})[Symbol.asyncIterator]()
 const by=id=>page.locator('#'+id)
 const checks=['safeSetup','powerReady','exclusive','confirmZeroOnly']
 const sent=[],errors=[]
 page.on('pageerror',err=>errors.push(err.message))
 page.on('request',req=>{
  if(req.url().endsWith('/zero-check'))sent.push(req.postDataJSON())
 })
 try{
  const url=(await lines.next()).value
  await page.setViewportSize({width:720,height:360})
  await page.goto(url)
  await expect(by('open')).toBeEnabled()
  await expect(by('version')).toHaveText('v'+require('../package.json').version)
  await expect(page.locator('#track,#stop,#scan,#connect,.pad')).toHaveCount(0)
  await by('keepScreenOn').tap()
  await expect(by('keepScreenOn')).toHaveAttribute('aria-pressed','true')
  await by('trace').check()
  await page.screenshot({path:'test-results/zero-ready.png'})
  await by('open').tap()
  for(const id of checks){
   await expect(by('run')).toBeDisabled()
   await by(id).check()
  }
  await expect(by('run')).toBeEnabled()
  await by('run').evaluate(el=>el.click())
  await expect(by('verify')).toBeVisible()
  await by('cancel').tap()
  await by('open').tap()
  await page.screenshot({path:'test-results/zero-confirm.png'})
  for(const id of checks){
   await expect(by(id)).not.toBeChecked()
   await by(id).check()
  }
  expect(sent).toEqual([])
  await by('run').tap()
  await expect(by('status')).toContainText('本轮收到两轴回执')
  for(const id of ['ra','dec']){
   await expect(by(id)).toContainText('已收到回执')
   await expect(by(id)).toContainText('5.07')
  }
  await expect(page.locator('.intro b')).toHaveText('运动状态未知')
  await page.screenshot({path:'test-results/zero-replies.png'})
  await by('report').tap()
  const log=JSON.parse(await by('log').textContent())
  expect(log.appVersion).toBe(require('../package.json').version)
  expect(log.scenario).toBe('manual_zero_ack')
  expect(log.motion).toBe('UNKNOWN')
  for(const id of ['ra','dec']){
   expect(log.timing[id].manualZeroMs).toBeGreaterThanOrEqual(0)
   expect(log.timing[id].versionMs).toBeGreaterThanOrEqual(0)
   await expect(by(id).locator('small')).toContainText('零速')
  }
  expect(log.trace).toHaveLength(12)
  expect(log.trace.filter(f=>f.direction==='tx').map(f=>f.hex)).toEqual(['3b032010fecf','3b032011fece','3b0420102400a8','3b0420112400a7'])
  await expect(by('share')).toHaveAttribute('href','/share')
  await by('close').tap()
  for(const language of ['zh','en']){
   if(language==='en')await by('lang').tap()
   for(const [width,height] of [[600,300],[720,360],[1334,750]]){
    await page.setViewportSize({width,height})
    await expect.soft(by('open')).toBeInViewport({ratio:1})
    await expect.soft(by('lang')).toBeInViewport({ratio:1})
    expect.soft(await page.evaluate(()=>document.documentElement.scrollWidth)).toBe(width)
    await by('open').tap()
    await expect(by('run')).toBeDisabled()
    await expect.soft(by('run')).toBeInViewport({ratio:1})
    await by('cancel').tap()
   }
  }
  await page.goto('about:blank')
  await page.goto(url)
  await expect(by('open')).toBeEnabled()
  await expect(by('report')).toBeDisabled()
  await expect(by('keepScreenOn')).toHaveAttribute('aria-pressed','true')
  expect(sent).toHaveLength(1)
  expect(errors).toEqual([])
 }finally{child.stdin.end()}
})
