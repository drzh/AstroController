const {test,expect}=require('@playwright/test')

test('screen wake lock follows visibility, survives reload and never connects',async({page})=>{
 const requests=[]
 page.on('request',r=>{if(r.method()==='POST')requests.push(new URL(r.url()).pathname)})
 await page.addInitScript(()=>{
  window.events=[]
  Object.defineProperty(navigator,'wakeLock',{value:{
   async request(kind){
    window.events.push(kind)
    const lock=new EventTarget()
    lock.release=async()=>{
     lock.released=true
     window.events.push('release')
     lock.dispatchEvent(new Event('release'))
    }
    return lock
   }
  }})
 })
 const button=page.locator('#keepScreenOn')
 const visible=active=>page.evaluate(show=>{
  Object.defineProperty(document,'hidden',{configurable:true,value:!show})
  document.dispatchEvent(new Event('visibilitychange'))
 },active)
 await page.goto('/')
 await expect(button).toBeEnabled()
 await expect(button).toHaveAttribute('aria-pressed','false')
 await button.click()
 await expect(button).toHaveAttribute('aria-pressed','true')
 await visible(false)
 await visible(true)
 expect(await page.evaluate(()=>window.events)).toEqual(['screen','release','screen'])
 await page.reload()
 await expect(button).toHaveAttribute('aria-pressed','true')
 await button.click()
 await expect(button).toHaveAttribute('aria-pressed','false')
 expect(await page.evaluate(()=>window.events)).toEqual(['screen','release'])
 await page.reload()
 await expect(button).toBeEnabled()
 await expect(button).toHaveAttribute('aria-pressed','false')
 expect(requests).toEqual(['/api/v1/screen','/api/v1/screen'])
})
