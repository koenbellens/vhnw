#!/bin/bash
# Test-hulp (draait in de container vhnw-build, met /dev/kvm).
#   qemu-test.sh start <iso> [disk.img]   start QEMU met UEFI; iso als USB, disk als virtio-schijf
#   qemu-test.sh shot <naam>              schermafbeelding naar /srv/vhnw/out/<naam>.png
#   qemu-test.sh keys <tekst>             typ tekst (a-z, 0-9, spatie, - . / enter)
#   qemu-test.sh key <qemu-toets>         bijv. ret, ctrl-alt-f2
#   qemu-test.sh stop
set -e
O=/srv/vhnw/out
MON=/tmp/mon.sock
mon() { echo "$1" | socat - UNIX-CONNECT:$MON >/dev/null; }
case "$1" in
start)
	pkill qemu-system 2>/dev/null || true
	sleep 1
	cp /usr/share/OVMF/OVMF_VARS_4M.fd $O/OVMF_VARS.fd
	rm -f $MON $O/serial.log
	EXTRA=()
	if [ -n "$3" ]; then EXTRA=(-drive "if=virtio,format=qcow2,file=$3"); fi
	qemu-system-x86_64 -enable-kvm -cpu host -smp 2 -m 2048 -machine q35 \
		-drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
		-drive if=pflash,format=raw,file=$O/OVMF_VARS.fd \
		-device qemu-xhci -device usb-tablet -drive if=none,id=usb0,format=raw,readonly=on,file="$2" \
		-device usb-storage,drive=usb0,bootindex=1 "${EXTRA[@]}" \
		-nic user,model=virtio-net-pci,hostfwd=tcp::2222-:22,hostfwd=tcp::8420-:8420 \
		-audiodev none,id=snd0 -device intel-hda -device hda-duplex,audiodev=snd0 \
		-vga std -display none -monitor unix:$MON,server,nowait \
		-serial file:$O/serial.log -daemonize
	echo started
	;;
disk)
	# alleen vanaf de interne schijf starten (zonder USB), met dezelfde UEFI-variabelen
	pkill qemu-system 2>/dev/null || true
	sleep 1
	rm -f $MON $O/serial.log
	qemu-system-x86_64 -enable-kvm -cpu host -smp 2 -m 2048 -machine q35 \
		-drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
		-drive if=pflash,format=raw,file=$O/OVMF_VARS.fd \
		-drive if=virtio,format=qcow2,file="$2" \
		-nic user,model=virtio-net-pci,hostfwd=tcp::2222-:22,hostfwd=tcp::8420-:8420 \
		-vga std -display none -monitor unix:$MON,server,nowait \
		-serial file:$O/serial.log -daemonize
	echo started-disk
	;;
click)
	# klik op pixel X Y van het 1280x800 scherm (vereist -device usb-tablet)
	mon "mouse_move $(( $2 * 32767 / 1280 )) $(( $3 * 32767 / 800 ))"
	sleep 0.3
	mon "mouse_button 1"
	sleep 0.15
	mon "mouse_button 0"
	;;
shot)
	mon "screendump $O/$2.ppm"
	sleep 1
	python3 -c "from PIL import Image; Image.open('$O/$2.ppm').save('$O/$2.png')"
	rm -f "$O/$2.ppm"
	echo "$O/$2.png"
	;;
keys)
	s="$2"
	for ((i = 0; i < ${#s}; i++)); do
		c="${s:$i:1}"
		case "$c" in
		' ') k=spc ;;
		'-') k=minus ;;
		'.') k=dot ;;
		'/') k=slash ;;
		'_') k=shift-minus ;;
		[A-Z]) k="shift-$(echo "$c" | tr A-Z a-z)" ;;
		*) k="$c" ;;
		esac
		mon "sendkey $k"
		sleep 0.12
	done
	;;
key)
	mon "sendkey $2"
	;;
stop)
	pkill qemu-system || true
	;;
esac
