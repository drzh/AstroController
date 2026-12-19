// Run from the project root after changing web/icon.svg. The first path is
// the background. The other paths use Android's 108 x 108 adaptive canvas.
const {chromium} = require('playwright')
const {readFileSync,writeFileSync,mkdtempSync} = require('node:fs')
const {execFileSync} = require('node:child_process')
const {resolve} = require('node:path')

function android([background,...shapes]) {
  const dir = 'platform/android/app/src/main/res/drawable/'
  writeFileSync(dir+'ic_launcher_background.xml',`<shape xmlns:android="http://schemas.android.com/apk/res/android" android:shape="rectangle">
    <solid android:color="${background.fill}" />
</shape>
`)
  const paths=shapes.map(p=>`    <path android:fillColor="${p.fill}"
        android:pathData="${p.d}" />`).join('\n')
  writeFileSync(dir+'ic_launcher_foreground.xml',`<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp" android:height="108dp"
    android:viewportWidth="108" android:viewportHeight="108">
${paths}
</vector>
`)
}

async function windows(page) {
  const sizes = [16,24,32,48,64,128,256]
  const header = Buffer.alloc(6 + sizes.length*16)
  header.writeUInt16LE(1,2)
  header.writeUInt16LE(sizes.length,4)
  const images = []
  let offset = header.length
  for (const [i,size] of sizes.entries()) {
    await page.setViewportSize({width:size,height:size})
    const png = await page.screenshot({omitBackground:true})
    const entry = 6+i*16
    header[entry] = header[entry+1] = size % 256
    header.writeUInt16LE(1,entry+4)
    header.writeUInt16LE(32,entry+6)
    header.writeUInt32LE(png.length,entry+8)
    header.writeUInt32LE(offset,entry+12)
    offset += png.length
    images.push(png)
  }
  const cwd = mkdtempSync('.tools/icons-')
  writeFileSync(cwd+'/app.ico',Buffer.concat([header,...images]))
  writeFileSync(cwd+'/app.rc','1 ICON "app.ico"\n')
  execFileSync('llvm-rc',['/fo','app.res','app.rc'],{cwd})
  const output=resolve('cmd/astrocontroller/icon_windows_amd64.syso')
  execFileSync('llvm-cvtres',['/machine:x64','/timestamp:0','/out:'+output,'app.res'],{cwd})
}

async function generate() {
  const svg = readFileSync('web/icon.svg','utf8')
  const browser = await chromium.launch({executablePath:process.env.CHROME_PATH || undefined})
  try {
    const page = await browser.newPage({viewport:{width:700,height:232}})
    writeFileSync('web/inspect/icon.svg',svg)
    await page.setContent(`<style>
      body{margin:0;display:flex;height:100vh;align-items:center;justify-content:center;gap:32px;background:#e4ebf3}
      svg{width:175px;border-radius:50%}svg:nth-child(2){border-radius:24%}
      svg:nth-child(3){width:100px}svg:nth-child(3) path{fill:#182849}
      svg:nth-child(3) path:first-child{fill:#a0caff}svg:nth-child(4){width:48px}
      svg:nth-child(5){width:32px;border-radius:24%}
    </style>`+svg.repeat(5))
    await page.screenshot({path:'docs/icon-preview.png'})
    await page.setContent('<style>body{margin:0}svg{display:block;width:100%;border-radius:24%}</style>'+svg)
    android(await page.locator('path').evaluateAll(paths=>paths.map(p=>({fill:p.getAttribute('fill'),d:p.getAttribute('d')}))))
    await windows(page)
  } finally {await browser.close()}
}
generate().catch(error=>{console.error(error);process.exitCode=1})
