// Run with NODE_PATH pointing to an installed Playwright module, and serve build/web at port 4173.
const {chromium}=require('playwright');
const path=require('path');const fs=require('fs');const assert=require('assert');
(async()=>{
 const browser=await chromium.launch({headless:true,channel:'msedge'});
 const page=await browser.newPage({viewport:{width:1440,height:1040},deviceScaleFactor:1});
 const errors=[];page.on('pageerror',e=>errors.push(String(e)));page.on('console',msg=>{if(msg.type()==='error')errors.push(msg.text());});
 const output=path.resolve(__dirname,'../docs');
 const shot=async name=>{await page.mouse.move(0,0);await page.waitForTimeout(450);await page.screenshot({path:path.join(output,name),fullPage:true});};
 await page.goto('http://127.0.0.1:4173');await page.waitForTimeout(2200);
 await page.locator('flt-semantics-placeholder').evaluate(e=>e.click());await page.waitForTimeout(300);
 await page.getByText('交互演示模式',{exact:false}).waitFor();
 await shot('overview-light.png');
 await page.getByRole('button',{name:/设备\s+设备\s+3/}).click();await page.getByText('你的设备，始终在一起',{exact:true}).waitFor();await shot('devices-light.png');
 await page.getByRole('button',{name:'添加设备',exact:true}).click();await page.getByRole('button',{name:'信任并连接',exact:true}).click();await page.getByText('请输入有效的 64 位设备公钥',{exact:true}).waitFor();await shot('add-device-validation.png');await page.getByRole('button',{name:'取消',exact:true}).click();
 await page.getByRole('button',{name:/服务\s+服务/}).click();await page.getByText('让服务跨越网络',{exact:true}).waitFor();
 await page.getByRole('button',{name:'访问远端服务',exact:true}).click();await page.getByRole('button',{name:'开始访问',exact:true}).waitFor();await shot('access-service-dialog.png');await page.getByRole('button',{name:'取消',exact:true}).click();
 await page.waitForTimeout(400);await page.mouse.click(454,235);await page.waitForTimeout(300);await page.getByRole('button',{name:'发布本地服务',exact:true}).click();await page.getByRole('button',{name:'发布服务',exact:true}).click();await page.getByText('端口范围为 1–65535',{exact:true}).first().waitFor();
 const fields=page.getByRole('textbox');await fields.nth(0).fill('浏览器验收服务');await fields.nth(2).fill('8080');await page.getByRole('button',{name:'发布服务',exact:true}).click();await page.waitForTimeout(400);assert((await page.locator('flt-semantics-host').innerHTML()).includes('浏览器验收服务')); await page.waitForTimeout(4500);await shot('services-light.png');
 await page.getByRole('button',{name:/设置\s+设置/}).click();await page.getByText('让 Gullix 更合你意',{exact:true}).waitFor();await shot('settings-light.png');
 await page.getByRole('button',{name:'切换明暗主题',exact:true}).click();await page.waitForTimeout(400);await shot('settings-dark.png');
 await page.getByRole('button',{name:/总览\s+总览/}).click();await page.waitForTimeout(350);await shot('overview-dark.png');
 await page.setViewportSize({width:960,height:700});await page.waitForTimeout(400);await shot('minimum-window-dark.png');
 await page.getByRole('button',{name:'切换明暗主题',exact:true}).click();await page.setViewportSize({width:1440,height:1040});
 assert.deepStrictEqual(errors,[]);
 fs.writeFileSync(path.join(output,'browser-qa.json'),JSON.stringify({passed:true,viewport:[1440,1040],minimumViewport:[960,700],checks:['navigation','demo banner','add-device validation','remote-service discovery dialog','publish validation','publish state update','light/dark theme','minimum window'],errors},null,2));
 console.log('Browser interaction and screenshot QA passed');await browser.close();
})().catch(e=>{console.error(e);process.exit(1);});
