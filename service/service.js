// YEREL: uygulamanin sekmelerinden relay'i baslatip durdurmak icin kucuk Luna servisi.
var Service = require('webos-service');
var cp = require('child_process');
var fs = require('fs');
var path = require('path');

var service = new Service('com.tk.localai.service');
var APP = path.resolve(__dirname, '../../applications/com.tk.localai');
var PIDF = '/home/root/llm/relay.pid';
var TOKF = APP + '/admin.token';

// Kısıtlı (jail) çalışan bir servis uygulama klasörünü göremez. Homebrew Channel'ın elevate-service
// aracıyla bir kez yetki verilmesi gerekir; uygulama bu durumda komutu ekranda gösterir.
var ELEVATE = '/media/developer/apps/usr/palm/services/org.webosbrew.hbchannel.service/elevate-service com.tk.localai.service';

function elevated() { try { return fs.existsSync(APP + '/start.sh'); } catch (e) { return false; } }

function notElevated(m) {
  m.respond({ returnValue: false, errorCode: 'not_elevated', errorText: 'service is not elevated', elevateCmd: ELEVATE });
}

function adminToken() {
  try { return fs.readFileSync(TOKF, 'utf8').trim(); } catch (e) { return ''; }
}

function run(mode, port, cb) {
  cp.execFile('/bin/sh', [APP + '/start.sh', mode, String(port || 8884)], { timeout: 20000 }, function (err, out, errout) {
    cb(err, String(out || '') + String(errout || ''));
  });
}

function reply(m) {
  return function (err, out) {
    m.respond({ returnValue: !err, output: out, errorText: err ? String(err.message) : '' });
  };
}

function portOf(m) {
  var p = parseInt(m.payload && m.payload.port, 10);
  return p >= 1024 && p <= 65535 ? p : 8884;
}

service.register('start', function (m) { if (!elevated()) return notElevated(m); run('start', portOf(m), reply(m)); });
service.register('stop', function (m) { if (!elevated()) return notElevated(m); run('stop', 0, reply(m)); });
service.register('status', function (m) {
  var running = false;
  try {
    process.kill(parseInt(fs.readFileSync(PIDF, 'utf8'), 10), 0);
    running = true;
  } catch (e) {}
  m.respond({ returnValue: true, running: running, elevated: elevated(), elevateCmd: ELEVATE, app: APP, node: process.version, adminToken: running ? adminToken() : '' });
});
