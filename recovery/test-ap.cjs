const assert=require('node:assert/strict');
const fs=require('node:fs');
const src=fs.readFileSync('overlay/www/luci-static/resources/view/network/p5-ap.js','utf8');
const ok={board_name:'cudy,p5',release:{target:'qualcommax/ipq50xx'}};
const cfg={device:'br-lan',proto:'static',ip:'192.168.1.2',dhcp:'lan'};
const calls=[];
const data={network:{lan:{device:'br-lan',proto:'static',ipaddr:'192.168.1.2'}},dhcp:{lan:{interface:'lan'}}};
let changes={}, confirmed=true;
const uci={get:(p,s,o)=>data[p]?.[s]?.[o],changes:()=>Promise.resolve(changes),load:()=>Promise.resolve(),
    set:(p,s,o,v)=>{calls.push([p,s,o,v]);data[p][s][o]=v;},save:()=>{calls.push('save');return Promise.resolve();}};
const ui={changes:{init:()=>{calls.push('init');return Promise.resolve();},displayChanges:()=>{calls.push('review');}}};
const checks = new Function('rpc','view','uci','ui','window',src.replace('return view.extend({','return { check, options, managementAddresses, servicesReady, stage, view: view.extend({').replace(/\}\);\s*$/,'}) };'))({declare:()=>()=>Promise.resolve(ok)},{extend:x=>x},uci,ui,{confirm:()=>confirmed});
assert.equal(checks.check(ok,{},cfg),'');
assert.notEqual(checks.check({...ok,board_name:'cudy,p5-ubootmod'}, {},cfg),'');
assert.notEqual(checks.check(ok,{network:[['set']]},cfg),'');
assert.notEqual(checks.check(ok,{}, {...cfg,proto:'dhcp'}),'');
assert.notEqual(checks.check(ok,{}, {...cfg,ip:''}),'');
for (const ip of ['256.1.2.3','127.0.0.1','0.0.0.0','224.1.2.3','255.255.255.255','192.168.1.2/33','192.168.1.2/0','::1'])
    assert.notEqual(checks.check(ok,{}, {...cfg,ip}),'',ip);
assert.deepEqual(checks.managementAddresses(['192.168.1.2/24', '10.0.0.1','::1','bad']),['192.168.1.2/24','10.0.0.1']);
assert.equal(checks.check(ok,{}, {...cfg,ip:['192.168.1.2/24'] }),'');
assert.deepEqual(checks.options,{ignore:'1',dhcpv4:'disabled',dhcpv6:'disabled',ra:'disabled',ndp:'disabled'});
assert.equal(checks.servicesReady(checks.options),true);
assert.equal(checks.servicesReady({...checks.options,ra:'server'}),false);
assert.equal(checks.servicesReady({}),false);

(async()=>{
    confirmed=false;
    await checks.stage();
    assert.equal(calls.length,0,'cancel leaves UCI unchanged');
    confirmed=true;
    changes={network:[['set']]};
    await assert.rejects(checks.stage());
    assert.equal(calls.length,0,'pending changes block staging');
    changes={};
    await checks.stage();
    assert.deepEqual(calls, [...Object.entries(checks.options).map(([k,v])=>['dhcp','lan',k,v]),'save','init','review']);
    assert.equal(data.network.lan.ipaddr,'192.168.1.2');
    calls.length=0;
    await checks.stage();
    assert.equal(calls.length,0,'already-configured staging is idempotent');
    console.log('PASS AP board, pending-change, IPv4, option status, cancellation, staging and idempotence checks');
})().catch(err=>{console.error(err);process.exitCode=1;});
