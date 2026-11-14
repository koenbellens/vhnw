#!/bin/bash
# GUI-test in de container: Xvfb + openbox + Chromium + de echte agent (met mock-miner).
# Controleert: bureaublad onderaan de stapel, apps erboven met ruimte voor de taakbalk, venster-API.
set -u
O=/srv/vhnw/out
U=guitest
D=:99
export PATH=$PATH:/usr/local/go/bin

pkill -u $U 2>/dev/null; pkill Xvfb 2>/dev/null; pkill vhnw-agent 2>/dev/null; pkill agent-gui 2>/dev/null; pkill mockminer 2>/dev/null
sleep 1
id $U >/dev/null 2>&1 || useradd -m -s /bin/bash $U
mkdir -p /home/$U/.config/openbox && cp /srv/vhnw/assets/rc.xml /home/$U/.config/openbox/rc.xml && chown -R $U:$U /home/$U

# agent bouwen en starten (loopback-tests; GUI-gebruiker en display via omgevingsvariabelen)
cd /srv/vhnw/vhnw-src && CGO_ENABLED=0 go build -buildvcs=false -o /tmp/agent-gui ./cmd/vhnw-agent || { echo "BOUWFOUT"; exit 1; }
cp /srv/vhnw/out/vhnw-agent /srv/vhnw/out/vhnw-agent.prev 2>/dev/null
VHNW_GUI_USER=$U VHNW_GUI_DISPLAY=$D VHNW_GUI_XAUTH=/tmp/none nohup /tmp/agent-gui -config /tmp/t/config.json >/tmp/t/agent.log 2>&1 &
sleep 2

Xvfb $D -screen 0 1280x800x24 -ac >/tmp/xvfb.log 2>&1 &
sleep 2
run() { su - $U -c "DISPLAY=$D $*"; }
run "nohup openbox >/tmp/openbox.log 2>&1 &"
sleep 1
run "nohup chromium --app=http://localhost:8431/desktop --class=vhnw-desktop --user-data-dir=/home/$U/.config/vhnw-desktop --no-first-run --no-sandbox --disable-gpu --disable-dev-shm-usage --password-store=basic >/tmp/chrome-desktop.log 2>&1 &"
sleep 6
cat > /tmp/fixdesk.sh <<'EOS'
#!/bin/sh
set -- $(xdotool getdisplaygeometry)
id=$(wmctrl -lx | awk '/vhnw-desktop/ {print $1; exit}')
[ -n "$id" ] && wmctrl -i -r "$id" -e "0,0,0,$1,$2"
EOS
chmod 755 /tmp/fixdesk.sh
run "/tmp/fixdesk.sh"
sleep 2
echo "== vensters na start (alleen het bureaublad) =="
run "wmctrl -lx"
import -display $D -window root $O/gui1.png

echo "== app openen via de agent (loopback) =="
for app in forum internet; do
	curl -s -X POST -d "{\"app\":\"$app\"}" http://127.0.0.1:8431/api/apps/open; echo
	sleep 6
done
echo "== vensters na openen =="
run "wmctrl -lx"
echo "== API /api/windows =="
curl -s http://127.0.0.1:8431/api/windows; echo
import -display $D -window root $O/gui2.png
FID=$(curl -s http://127.0.0.1:8431/api/windows | python3 -c "import sys,json; w=[x for x in json.load(sys.stdin)['windows'] if 'VBNW' in x['title']]; print(w[0]['id'] if w else '')")
echo "forum-venster: $FID"
[ -n "$FID" ] && curl -s -X POST -d "{\"id\":\"$FID\",\"action\":\"focus\"}" http://127.0.0.1:8431/api/windows/action; echo
sleep 1
import -display $D -window root $O/gui3.png
[ -n "$FID" ] && curl -s -X POST -d "{\"id\":\"$FID\",\"action\":\"minimize\"}" http://127.0.0.1:8431/api/windows/action; echo
sleep 1
import -display $D -window root $O/gui4.png
echo "geometrie bureaublad:"; run "wmctrl -lG | grep -i desktop | awk '{print \$3, \$4, \$5, \$6}'"
run "wmctrl -lG | awk '{print \$1, \$3, \$4, \$5, \$6, \$7, \$8, \$9, \$10}'"
