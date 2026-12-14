import { defineConfig } from '@playwright/test'
export default defineConfig({
  testDir:'./e2e',testMatch:['accounts.spec.ts','resourceGroupNames.spec.ts'],workers:1,reporter:'list',
  outputDir:'../.ai/manual/.local/accounts-playwright',
  use:{baseURL:'http://127.0.0.1:4179',channel:'chrome',headless:true,viewport:{width:1440,height:1000}},
  webServer:{command:'yarn.cmd dev --host 127.0.0.1 --port 4179 --strictPort',url:'http://127.0.0.1:4179',reuseExistingServer:false},
})
