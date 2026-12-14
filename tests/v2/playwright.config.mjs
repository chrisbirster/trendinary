import { defineConfig } from '@playwright/test'

const sizes = { desktop:[1440,900], tablet:[820,1180], mobile:[390,844] }
export default defineConfig({
  testMatch: '*.spec.mjs',
  forbidOnly:true, retries:0, workers:2, timeout:60000,
  updateSnapshots:'none',
  reporter:[['list'],['html',{open:'never'}]],
  use:{baseURL:'http://127.0.0.1:4188',locale:'en-US',timezoneId:'UTC',colorScheme:'light',
    serviceWorkers:'block', reducedMotion:'reduce', screenshot:'only-on-failure', trace:'retain-on-failure'},
  webServer:{command:'node fixture-server.mjs',url:'http://127.0.0.1:4188/',reuseExistingServer:false},
  projects:['chromium','firefox','webkit'].flatMap(browserName=>
    Object.entries(sizes).map(([size,[width,height]])=>({
      name:browserName+'-'+size,use:{browserName,viewport:{width,height},hasTouch:size!=='desktop'}
    })))
})
