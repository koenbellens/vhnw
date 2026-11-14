#!/bin/bash
# Beveiligingstest van de agent (draait in de container; de agent luistert op 0.0.0.0:8431 met een mock-miner).
P=8431
LAN=$(hostname -I | awk '{print $1}')
ok=0; bad=0
t() { # naam verwacht-code commando...
	local name="$1" want="$2"; shift 2
	local got
	got=$("$@" 2>/dev/null)
	if [ "$got" = "$want" ]; then ok=$((ok+1)); echo "  ok    $name -> $got"; else bad=$((bad+1)); echo "  FOUT  $name -> $got (verwacht $want)"; fi
}
code() { curl -s -o /dev/null -w '%{http_code}' "$@"; }

echo "== vanaf het netwerk ($LAN) =="
t "status leesbaar"            200 code http://$LAN:$P/api/status
t "dashboard leesbaar"         200 code http://$LAN:$P/desktop
t "settings GEWEIGERD"         403 code http://$LAN:$P/api/settings
t "config GEWEIGERD (token)"   403 code http://$LAN:$P/api/config
t "stop GEWEIGERD"             403 code -X POST http://$LAN:$P/api/stop
t "start GEWEIGERD"            403 code -X POST http://$LAN:$P/api/start
t "power GEWEIGERD"            403 code -X POST -d '{"action":"poweroff"}' http://$LAN:$P/api/power
t "wifi GEWEIGERD"             403 code http://$LAN:$P/api/wifi/scan
t "install GEWEIGERD"          403 code -X POST -d '{}' http://$LAN:$P/api/install/start
t "debug bestaat niet meer"    404 code http://$LAN:$P/debug

echo "== vanaf de machine zelf =="
t "settings lokaal"            200 code http://127.0.0.1:$P/api/settings
t "geen token in settings"     0   bash -c "curl -s http://127.0.0.1:$P/api/settings | grep -c GEHEIM"
t "vreemde Host geweigerd"     403 code -H 'Host: evil.example' http://127.0.0.1:$P/api/settings
t "vreemde Origin geweigerd"   403 code -X POST -H 'Origin: http://evil.example' -d '{}' http://127.0.0.1:$P/api/stop
t "ongeldige pool afgewezen"   400 code -X POST -H 'Content-Type: application/json' -d '{"pool":"geen poort","wallet":"431o1Hr1AKCGBafx3AL4xwGeuB5XntzQE2DkPSYGTzaNb7pcvUSVUhtSSZ9vuNorPMSGWW4jSRUbqhr55iNfoqr26RJZtgv","worker":"x","threads":0}' http://127.0.0.1:$P/api/settings
t "ongeldige wallet afgewezen" 400 code -X POST -H 'Content-Type: application/json' -d '{"pool":"hash.vbnw.nl:3333","wallet":"abc","worker":"x","threads":0}' http://127.0.0.1:$P/api/settings
t "ongeldige power-actie"      400 code -X POST -d '{"action":"rm -rf"}' http://127.0.0.1:$P/api/power
t "installeren niet in live"   409 code -X POST -d '{"disk":"/dev/sda","confirm":"WISSEN"}' http://127.0.0.1:$P/api/install/start
t "installeren zonder WISSEN"  409 code -X POST -d '{"disk":"/dev/sda","confirm":"nee"}' http://127.0.0.1:$P/api/install/start
t "net zonder nmcli ok"        200 code http://127.0.0.1:$P/api/net
t "wifi-lijst zonder adapter"  200 code http://127.0.0.1:$P/api/wifi/scan
t "wifi ssid te lang"          400 code -X POST -d '{"ssid":"123456789012345678901234567890123"}' http://127.0.0.1:$P/api/wifi/connect

echo "== geldige wijziging bewaart het token =="
curl -s -X POST -H 'Content-Type: application/json' -d '{"pool":"hash.vbnw.nl:3333","tls":false,"wallet":"431o1Hr1AKCGBafx3AL4xwGeuB5XntzQE2DkPSYGTzaNb7pcvUSVUhtSSZ9vuNorPMSGWW4jSRUbqhr55iNfoqr26RJZtgv","worker":"nieuwe-naam","threads":1,"auto_start":true,"community_enabled":false,"device_name":"t","owner":"o"}' http://127.0.0.1:$P/api/settings; echo
sleep 1
grep -E '"worker"|"threads"|"token"|"device_id"' /tmp/t/config.json | sed 's/"token": ".*"/"token": "<aanwezig>"/'
echo
echo "resultaat: $ok goed, $bad fout"
