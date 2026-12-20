'use strict';
'require view';
'require rpc';
'require fs';

const board = rpc.declare({ object: 'system', method: 'board', expect: { '': {} } });

function checkLayout(info, mtd) {
	if (info.board_name !== 'cudy,p5' || (info.release || {}).target !== 'qualcommax/ipq50xx')
		return false;
	const required = { rootfs: 0x2400000, rootfs_1: 0x2400000,
		'0:bootconfig': 0x40000, '0:bootconfig1': 0x40000 };
	const rows = Object.create(null);
	for (const line of mtd.split('\n')) {
		const r = /^mtd(\d+):\s+([0-9a-f]+)\s+([0-9a-f]+)\s+"([^"]+)"\s*$/i.exec(line);
		if (!r || !Object.prototype.hasOwnProperty.call(required, r[4]))
			continue;
		if (rows[r[4]] !== undefined || parseInt(r[2], 16) !== required[r[4]] ||
				parseInt(r[3], 16) !== 0x20000)
			return false;
		rows[r[4]] = r[1];
	}
	return Object.keys(rows).length === 4 && new Set(Object.values(rows)).size === 4;
}

return view.extend({
	load() {
		return Promise.all([L.resolveDefault(board(), {}), L.resolveDefault(fs.trimmed('/proc/mtd'), ''),
			L.resolveDefault(fs.stat('/lib/upgrade/platform.sh'), {})]);
	},
	render(data) {
		const info = data[0], rel = info.release || {};
		const ok = data[2].type === 'file' && checkLayout(info, data[1]);
		return E('div', {}, [
			E('h2', {}, 'Cudy P5 · LuCI Recovery'),
			E('p', {}, document.createTextNode([info.board_name || '?', rel.target || '?',
				rel.description || '?'].join('  ·  '))),
			E('div', { 'class': ok ? 'alert-message notice' : 'alert-message warning' },
				ok ? 'Wykryto dwa sloty po 36 MiB oraz obie partycje bootconfig. Sprawdź jeszcze zgodność pliku.'
					: 'Nie potwierdzono profilu P5 z dwoma slotami. Wstrzymaj aktualizację i sprawdź układ NAND.'),
			E('p', {}, 'Połącz komputer przewodem LAN. Zachowaj kopię ustawień i partycji poza routerem. Sprawdź sumę SHA-256 obrazu sysupgrade dla cudy_p5.'),
			E('p', {}, 'Przerwij po każdym błędzie zgodności lub podpisu. Nie wymuszaj zapisu. Nie wgrywaj plików ITB, UBI, obrazów R21 ani wersji ubootmod.'),
			ok ? E('a', { 'class': 'btn cbi-button cbi-button-action',
				href: L.url('admin/system/flash') }, 'Kopia zapasowa i aktualizacja w LuCI') : E('span'),
			E('h3', {}, 'Partycje MTD'),
			E('pre', {}, document.createTextNode(data[1] || 'Brak danych'))
		]);
	},
	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
