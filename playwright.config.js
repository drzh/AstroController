const {defineConfig} = require('@playwright/test')
const baseURL = 'http://127.0.0.1:18765'
module.exports = defineConfig({
  testDir:'./tests', workers:1, timeout:20000,
  use:{baseURL,viewport:{width:1334,height:750},hasTouch:true,
    launchOptions:{executablePath:process.env.CHROME_PATH || undefined}},
  webServer:[{
    command:'go run ./cmd/astrocontroller --demo --port 18765 --config-dir test-results/prefs',
    url:baseURL,timeout:120000
  },{
    command:'go run ./cmd/astrocontroller --real --port 18766 --config-dir test-results/prefs',
    url:'http://127.0.0.1:18766',timeout:120000
  }]
})
