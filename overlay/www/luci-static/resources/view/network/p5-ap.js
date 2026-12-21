'use strict';
'require view';
'require rpc';
'require uci';
'require ui';

const board = rpc.declare({ object: 'system', method: 'board', expect: { '': {} } });

const options = { ignore:'1', dhcpv4:'disabled', dhcpv6:'disabled', ra:'disabled', ndp:'disabled' };
const labels = { ignore:'DHCP LAN (ignore)', dhcpv4:'DHCPv4', dhcpv6:'DHCPv6', ra:'Router Advertisement', ndp:'NDP' };

function managementAddresses(value) {
	return (Array.isArray(value) ? value : [value]).filter(address => {
		if (typeof address !== 'string') return false;
		const match = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})(?:\/(\d{1,2}))?$/.exec(address);
		if (!match) return false;
		const octets = match.slice(1,5).map(Number);
		return octets.every(n => n <= 255) && octets[0] > 0 && octets[0] !== 127 && octets[0] < 224 &&
			(match[5] === undefined || (Number(match[5]) >= 1 && Number(match[5]) <= 32));
	});
}
function servicesReady(current) {
	return Object.keys(options).every(opt => current && current[opt] === options[opt]);
}
function check(info, changes, cfg) {
	if (info.board_name !== 'cudy,p5' || (info.release || {}).target !== 'qualcommax/ipq50xx')
		return 'Wymagany profil cudy,p5 z oryginalnym układem NAND.';
	if (Object.values(changes).some(v => v.length))
		return 'Najpierw zastosuj lub odrzuć oczekujące zmiany UCI.';
	if (cfg.device !== 'br-lan' || cfg.proto !== 'static' || !managementAddresses(cfg.ip).length || cfg.dhcp !== 'lan')
		return 'Sprawdź statyczne LAN br-lan, poprawny adres IPv4 zarządzania i sekcję DHCP LAN.';
	return '';
}
function config() {
	const current = {};
	for (const opt of Object.keys(options)) current[opt] = uci.get('dhcp','lan',opt);
	return { device: uci.get('network','lan','device'), proto: uci.get('network','lan','proto'),
		ip: uci.get('network','lan','ipaddr'), dhcp: uci.get('dhcp','lan','interface'), current };
}
function stage() {
	return Promise.all([board(),uci.changes(),uci.load(['network','dhcp'])]).then(data => {
		const cfg = config(), stop = check(data[0],data[1],cfg);
		if (stop) throw new Error(stop);
		if (servicesReady(cfg.current)) return;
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
		const cfg = config(), stop = check(data[0],data[1],cfg), ready = servicesReady(cfg.current);
		const button = E('button', { 'class':'cbi-button cbi-button-action',
			'click':ui.createHandlerFn(this,stage), 'type':'button' }, 'Przygotuj ustawienia AP');
		button.disabled = !!stop || ready || !L.hasViewPermission();
		return E('div', {}, [
			E('h2', {}, 'Cudy P5 · Access Point'),
			E('p', {}, document.createTextNode('Adres LAN: '+(managementAddresses(cfg.ip).join(', ') || 'nieznany')+' · '+(cfg.device || '?'))),
			E('div', {'class':'alert-message '+(stop?'warning':'notice')},
				stop || (ready ? 'Usługi adresacji LAN są wyłączone w konfiguracji. Potwierdź dostęp do panelu i dzierżawy z głównego routera.' : 'Konfiguracja umożliwia przygotowanie trybu AP z zachowaniem zarządzania przez LAN.')),
			E('table', {'class':'table'}, [
				E('tr', {'class':'tr table-titles'}, [E('th', {'class':'th'}, 'Ustawienie LAN'), E('th', {'class':'th'}, 'Bieżąca wartość'), E('th', {'class':'th'}, 'Wymagana dla AP')]),
				...Object.keys(options).map(opt => E('tr', {'class':'tr'}, [
					E('td', {'class':'td'}, labels[opt]), E('td', {'class':'td'}, String(cfg.current[opt] || '(domyślna)')),
					E('td', {'class':'td'}, cfg.current[opt] === options[opt] ? 'Zgodne' : options[opt])
				]))
			]),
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
