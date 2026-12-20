const fs = require('node:fs');
const assert = require('node:assert/strict');

const base = 'overlay/www/luci-static/resources/view/system/p5-aio.js';
const source = fs.readFileSync(base, 'utf8');
const read = file => JSON.parse(fs.readFileSync(file, 'utf8'));
const menu = read('overlay/usr/share/luci/menu.d/p5-aio.json')['admin/system/p5-aio-update'];
const grant = read('overlay/usr/share/rpcd/acl.d/p5-aio.json')['p5-aio-board'];
assert.equal(menu.action.path, 'system/p5-aio');
assert.deepEqual(menu.depends.acl, ['luci-mod-system-flash', 'p5-aio-board']);
assert.deepEqual(grant.read, {ubus: {system: ['board']}});
assert.equal(grant.write, undefined);
const page = new Function('rpc', 'view', 'E', 'document', 'L', 'fs', source)(
    {declare: () => () => Promise.reject(new Error('board unavailable'))},
    {extend: v => v}, (tag, attrs, children) => ({tag, attrs, children}),
    {createTextNode: text => ({text})},
    {url: p => '/cgi-bin/luci/' + p, resolveDefault: (p, fallback) => p.catch(() => fallback)},
    {stat: () => Promise.resolve({}), trimmed: () => Promise.resolve('')});
const model = {board_name: 'cudy,p5', release: {target: 'qualcommax/ipq50xx'}};
const good = [
    'dev:    size   erasesize  name',
    'mtd2: 00040000 00020000 "0:bootconfig"',
    'mtd3: 00040000 00020000 "0:bootconfig1"',
    'mtd14: 02400000 00020000 "rootfs"',
    'mtd15: 02400000 00020000 "rootfs_1"'
].join('\n');
function render(input, expected, what) {
    const pageData = page.render(input);
    const buttons = pageData.children.filter(v => v.tag === 'a');
    assert.equal(buttons.length, expected ? 1 : 0);
    if (expected) assert.equal(buttons[0].attrs.href, '/cgi-bin/luci/admin/system/flash');
    console.log('PASS view', what);
}
const ok = {type:'file'};
render([model,good,ok],true,'dual slot');
render([model,good,{}],false,'no platform handler');
render([{},good,ok],false,'missing board');
render([{...model,board_name:'cudy,p5-ubootmod'},good,ok],false,'ubootmod');
render([{...model,release:{target:'ipq'}},good,ok],false,'vendor target');
for (const [label,mtd] of Object.entries({
    short:good.split('\n').slice(0,-1).join('\n'),
    duplicate:good + '\n' + good,
    alias:good.replace('mtd14:', 'mtd15:'),
    oversized:good.replace('02400000', '07840000'),
    badErase:good.replace('00020000','00010000'),
    noBootconfig:good.replace('0:bootconfig1','other'),
    empty:''
})) render([model,mtd,ok],false,label);
page.load().then(data => render(data,false,'RPC failure')).catch(e => { console.error(e); process.exitCode = 1; });
