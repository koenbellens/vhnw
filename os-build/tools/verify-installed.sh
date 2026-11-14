#!/bin/bash
# Controle van het geïnstalleerde systeem in QEMU (draait in de container; poorten 2222/8420 zijn doorgestuurd).
echo "--- SSH host-sleutel aanwezig?"
ssh-keyscan -T 5 -t ed25519 -p 2222 127.0.0.1 2>&1 | cut -c1-80
echo "--- login met wachtwoord als vhnw (moet geweigerd worden)"
ssh -o BatchMode=yes -o PreferredAuthentications=password -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -p 2222 vhnw@127.0.0.1 true 2>&1 | tail -1
echo "--- login als root zonder sleutel (moet geweigerd worden)"
ssh -o BatchMode=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -p 2222 root@127.0.0.1 true 2>&1 | tail -1
echo "--- agent"
curl -s -m 5 http://127.0.0.1:8420/api/status | head -c 160
echo
