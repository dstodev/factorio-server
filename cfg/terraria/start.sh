#!/bin/bash
set -euo pipefail

# m1/py.sh -- -m cli palworld start

hot_dir="$1"
rcon_password="$2"

game_port=35020
rcon_port=34111

cd "$hot_dir" || exit 1

# https://terraria.wiki.gg/wiki/Server#Server_config_file

server_bin="$hot_dir/1457/Linux/TerrariaServer.bin.x86_64"

# https://terraria.wiki.gg/wiki/Server#Command-line_parameters

world_dir="$hot_dir/worlds"

mkdir -p "$world_dir"

cat >"$world_dir/serverconfig.txt" <<-EOF
	worldpath=$world_dir
	world=$world_dir/nerdhaven.wld
	worldname=Nerdhaven
	seed=nerdhaven
	autocreate=3
	difficulty=2
	port=$game_port
	maxplayers=8
	secure=1
	upnp=0
	npcstream=60
EOF

"$server_bin" \
	-config "$world_dir/serverconfig.txt" \
	-pass 12

if [ ! -f /tmp/stopfile ]; then
	# If there is no stopfile, wait to prevent rapid restart loop if the server
	# is failing to start.
	sleep 10
fi
