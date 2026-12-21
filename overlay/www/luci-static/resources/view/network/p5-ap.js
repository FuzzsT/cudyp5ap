'use strict';
'require view';
'require rpc';
'require uci';
'require ui';

const board = rpc.declare({ object: 'system', method: 'board', expect: { '': {} } });

function check(info, changes, cfg) {
	if (info.board_name !== 'cudy,p5' || (info.release || {}).target !== 'qualcommax/ipq50xx')
		return 'Wymagany profil cudy,p5 z oryginalnym układem NAND.';
	if (Object.values(changes).some(v => v.length))
		return 'Najpierw zastosuj lub odrzuć oczekujące zmiany UCI.';
	if (cfg.device !== 'br-lan' || cfg.proto !== 'static' || !cfg.ip || cfg.dhcp !== 'lan')
		return 'Sprawdź statyczne LAN br-lan i sekcję DHCP LAN.';
	return '';
}
function config() {
	return { device: uci.get('network','lan','device'), proto: uci.get('network','lan','proto'),
		ip: uci.get('network','lan','ipaddr'), dhcp: uci.get('dhcp','lan','interface') };
}
const options = { ignore:'1', dhcpv4:'disabled', dhcpv6:'disabled', ra:'disabled', ndp:'disabled' };
function stage() {
	return Promise.all([board(),uci.changes(),uci.load(['network','dhcp'])]).then(data => {
		const stop = check(data[0],data[1],config());
		if (stop) throw new Error(stop);
		if (!window.confirm('Potwierdź dostęp do panelu po statycznym adresie LAN i kopię ustawień. Przygotować wyłączenie DHCPv4/v6, RA i NDP na LAN? Nadal trzeba przejrzeć i zastosować zmiany.'))
			return;
		for (const opt of Object.keys(options))
			uci.set('dhcp','lan',opt,options[opt]);
		return uci.save().then(() => ui.changes.init()).then(() => ui.changes.displayChanges());
	});
}

return view.extend({
	load() {
		return Promise.all([board(),uci.changes(),uci.load(['network','dhcp'])]);
	},
	render(data) {
		const cfg = config(), stop = check(data[0],data[1],cfg);
		const button = E('button', { 'class':'cbi-button cbi-button-action',
			'click':ui.createHandlerFn(this,stage), 'type':'button' }, 'Przygotuj ustawienia AP');
		button.disabled = !!stop || !L.hasViewPermission();
		return E('div', {}, [
			E('h2', {}, 'Cudy P5 · Access Point'),
			E('p', {}, document.createTextNode('Adres LAN: '+(cfg.ip || 'nieznany')+' · '+(cfg.device || '?'))),
			E('div', {'class':'alert-message '+(stop?'warning':'notice')},
				stop || 'Konfiguracja umożliwia przygotowanie trybu AP z zachowaniem zarządzania przez LAN.'),
			E('p', {}, 'Najpierw ustaw wolny statyczny adres P5 poza pulą DHCP głównego routera. Sprawdź bramę, DNS, hasło, SSID i most br-lan.'),
			E('p', {}, 'Asystent przygotuje wyłączenie usług DHCPv4, DHCPv6, RA i NDP na LAN. Nie zmienia adresu LAN, WAN, portów ani ustawień Wi-Fi.'),
			E('div', {}, [
				E('a', {'class':'btn cbi-button cbi-button-action', href:L.url('admin/network/network')}, 'Interfejsy LAN'),
				' ',
				E('a', {'class':'btn cbi-button cbi-button-action', href:L.url('admin/network/wireless')}, 'Wi-Fi / SSID')
			]),
			E('p', {}, button),
			E('p', {}, 'Przejrzyj oczekujące zmiany i użyj standardowego Save & Apply z możliwością wycofania. Po sprawdzeniu dostępu podłącz LAN głównego routera do LAN P5.'),
		]);
	},
	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
