const { spawn } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const { chromium } = require('playwright');

async function main() {
  const root=path.resolve(process.argv[2]);
  const child=spawn(path.join(root,'P5-Go-linux-x64'),[],{stdio:['ignore','pipe','pipe']});
  let browser;
  try {
    const url=await new Promise((resolve,reject)=>{
      let output='';
      const timer=setTimeout(()=>reject(new Error('no local URL: '+output)),10000);
      child.stdout.on('data',data=>{
        output+=data;
        const m=output.match(/http:\/\/127\.0\.0\.1:\d+\/s\/[a-f0-9]+\/?/);
        if(m){clearTimeout(timer);resolve(m[0]);}
      });
      child.once('error',reject);child.once('exit',code=>{clearTimeout(timer);reject(new Error('app exited '+code));});
    });
    browser=await chromium.launch({headless:true,...(process.env.P5_BROWSER?{executablePath:process.env.P5_BROWSER}:{})});
    const page=await browser.newPage({acceptDownloads:true});
    page.setDefaultTimeout(20000);page.setDefaultNavigationTimeout(20000);
    const errors=[];page.on('pageerror',err=>{errors.push(String(err));console.error('PAGE ERROR',String(err))});
    await page.goto(url);
    await page.locator('#file').setInputFiles(path.join(root,'Firmware/LuCI-ONLY/recovery.bin'));
    await page.waitForFunction(()=>document.querySelector('#info').textContent.includes('ZWERYFIKOWANY | luci'));
    assert.equal(await page.locator('#start').isDisabled(),true);
    const [download]=await Promise.all([page.waitForEvent('download'),page.locator('#save').click()]);
    assert.equal(download.suggestedFilename(),'recovery.bin');
    const hash=p=>crypto.createHash('sha256').update(fs.readFileSync(p)).digest('hex');
    assert.equal(hash(await download.path()),hash(path.join(root,'Firmware/LuCI-ONLY/recovery.bin')));
    console.log('PASS browser: selected OpenWrt and exported byte-for-byte LuCI recovery; TFTP disabled');

    const find=(dir,name)=>{
      for(const entry of fs.readdirSync(dir,{withFileTypes:true})){
        const p=path.join(dir,entry.name);
        if(entry.isDirectory()){const result=find(p,name);if(result)return result;}
        else if(entry.name===name)return p;
      }
    };
    const elf=find(path.join(root,'Web-Recovery'),'p5-ramtest-NOT-FOR-FLASH.elf');
    if(process.argv.includes('--compare')){
      await page.locator('summary').filter({hasText:'Porównaj z drugim obrazem'}).click();
      await page.locator('#candidate').setInputFiles(elf);
      await page.locator('#compare').click();
      await page.waitForFunction(()=>document.querySelector('#comparison').textContent.includes('Różne obrazy'));
      assert.equal(await page.locator('#start').isDisabled(),true);
      assert.match(await page.locator('#info').textContent(),/ZWERYFIKOWANY \| luci/);
      const [report]=await Promise.all([page.waitForEvent('download'),page.locator('#report').click()]);
      assert.equal(report.suggestedFilename(),'p5-image-report.json');
      const j=JSON.parse(fs.readFileSync(await report.path(),'utf8'));
      assert.equal(j.Image.SHA,hash(path.join(root,'Firmware/LuCI-ONLY/recovery.bin')));
      assert.equal(j.Comparison.Candidate.SHA,hash(elf));
      assert.equal(j.Comparison.Identical,false);
      await page.locator('#candidate').setInputFiles(path.join(root,'Firmware/LuCI-ONLY/recovery.bin'));
      await page.locator('#compare').click();
      await page.waitForFunction(()=>document.querySelector('#comparison').textContent.includes('identyczne bajtowo'));
      console.log('PASS browser: BIN comparison, JSON report, same-file result, unchanged TFTP selection');
    }
    if(process.argv.includes('--tftp')){
      await page.locator('#file').setInputFiles({name:'local-oem-fixture.bin',mimeType:'application/octet-stream',buffer:Buffer.alloc(1<<20,0x71)});
      await page.waitForFunction(()=>document.querySelector('#info').textContent.includes('NIEZWERYFIKOWANY | unknown'));
      await page.waitForFunction(()=>!document.querySelector('#local-oem').hidden);
      assert.equal(await page.locator('#start').isDisabled(),true);
      assert.match(await page.locator('#start-reason').textContent(),/Własny sprawdzony obraz Cudy/);
      await page.waitForFunction(()=>document.querySelector('#nic').options.length>1);
      const nic=await page.locator('#nic option').nth(1).getAttribute('value');
      await page.locator('#nic').selectOption(nic);
      await page.locator('#confirm').check();
      assert.equal(await page.locator('#start').isDisabled(),true);
      assert.equal(await page.locator('#diagnostic-tftp').isEnabled(),true);
      await page.locator('#local-confirm').check();
      assert.equal(await page.locator('#start').isEnabled(),true);
      assert.match(await page.locator('#start').textContent(),/własny BIN/);
      await page.locator('#local-confirm').uncheck();
      assert.equal(await page.locator('#start').isDisabled(),true);
      console.log('PASS browser: unlisted OEM BIN, explicit consent, disabled reason, diagnostic option');
    }
    await page.locator('#file').setInputFiles(elf);
    await page.waitForFunction(()=>document.querySelector('#info').textContent.includes('ZWERYFIKOWANY | ram'));
    await page.locator('#confirm').check();
    if(process.argv.includes('--uart-edit')){
      console.log('TEST browser: waiting for ELF plan');
      await page.waitForFunction(()=>document.querySelector('#bootsteps').textContent.includes('tftpboot 0x44000000'));
      assert.match(await page.locator('#bootexpect').textContent(),/CRC32 [A-F0-9]{8}/);
      assert.equal(await page.locator('#bootnext').isDisabled(),true);
      await page.locator('summary').filter({hasText:'Edytor firmware'}).click();
      console.log('TEST browser: HEX preview');
      await page.locator('#hexread').click();
      await page.waitForFunction(()=>document.querySelector('#hexout').textContent.includes('7f 45 4c 46'));
      const original=fs.readFileSync(elf);
      await page.locator('#patches').fill('0x0: 7f -> 7e');
      console.log('TEST browser: apply HEX patch');
      await page.locator('#editapply').click();
      await page.waitForFunction(()=>!document.querySelector('#editdownload').classList.contains('disabled'),undefined,{timeout:15000});
      console.log('TEST browser: edited copy ready');
      const [edited]=await Promise.all([page.waitForEvent('download'),page.locator('#editdownload').click()]);
      assert.equal(edited.suggestedFilename(),'p5-edited-NOT-VERIFIED.bin');
      const target=Buffer.from(original);target[0]=0x7e;
      assert.deepEqual(fs.readFileSync(await edited.path()),target);
      const [patchReport]=await Promise.all([page.waitForEvent('download'),page.locator('#editreport').click()]);
      const pr=JSON.parse(fs.readFileSync(await patchReport.path(),'utf8'));
      assert.equal(pr.BaseSHA,hash(elf));
      assert.match(await page.locator('#info').textContent(),/ZWERYFIKOWANY \| ram/);
      console.log('PASS browser: guided UART plan, no COM blocked, HEX read, edited copy/report, unchanged ELF');
    }
    console.log('PASS browser: RAM ELF selected and recovery instructions visible');
    await page.locator('summary').filter({hasText:'Plan AP i test panelu'}).click();
    await page.locator('#plan').click();
    await page.waitForFunction(()=>document.querySelector('#apout').textContent.startsWith('Plan poprawny'));
    await page.locator('#ap').fill('192.168.1.110');
    await page.locator('#plan').click();
    await page.waitForFunction(()=>document.querySelector('#apout').textContent.startsWith('STOP:'));
    await page.locator('summary').filter({hasText:'Sprawdź log'}).click();
    await page.locator('#loginput').fill('RRQ recovery.bin\\nInvalid signature');
    await page.locator('#analyse').click();
    assert.match(await page.locator('#diagnosis').textContent(),/Błąd podpisu/);
    await page.screenshot({path:'p5-ui-smoke.png',fullPage:true});
    assert.deepEqual(errors,[]);
    console.log('PASS browser: AP plan, conflict, UART signature diagnosis, no JS error');
    await page.locator('#exit').click();
  } finally { if(browser)await browser.close();child.kill(); }
}
main().catch(e=>{console.error(e);process.exitCode=1;});
