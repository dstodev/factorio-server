#!/bin/bash
set -euo pipefail

hot_dir="$1"
cd "$hot_dir"

# Terraria depots:
# https://steamdb.info/app/105600/depots/
# https://steamdb.info/app/105610/info/
# Depots aren't working. Use guide: https://terraria.wiki.gg/wiki/Server#How_to_(Linux)

wget https://terraria.org/api/download/pc-dedicated-server/terraria-server-1457.zip
unzip terraria-server-1457.zip
cd 1457/Linux
chmod u+x TerrariaServer.bin.x86*
ls -lah
