#!/bin/bash
set -euo pipefail

# m1/py.sh -- -m cli palworld start

hot_dir="$1"
rcon_password="$2"

game_port=34700
rcon_port=34111

cd "$hot_dir" || exit 1

try_update() {
	rm -rfv "$hot_dir/steamapps"

	steamcmd \
		+@sSteamCmdForcePlatformType linux \
		+force_install_dir "$hot_dir" \
		+login anonymous \
		+app_update 2394010 validate \
		+quit
}

try_update || {
	echo "Steam update failed!" >&2
	sleep 10
	exit 1
}

cfg_path='Pal/Saved/Config/LinuxServer/PalWorldSettings.ini'

# rm "$cfg_path"

if [ ! -f "$cfg_path" ]; then
	echo "Configuration file not found: $cfg_path" >&2
	mkdir --parents "$(dirname "$cfg_path")"
	cp --verbose DefaultPalWorldSettings.ini "$cfg_path"
fi

# https://docs.palworldgame.com/settings-and-operation/configuration
# server-files/palworld/hot/DefaultPalWorldSettings.ini
sed -i \
	-e 's/ServerName=[^,]\+/ServerName="Palhaven"/' \
	-e 's/RCONEnabled=False/RCONEnabled=True/' \
	-e 's/AdminPassword=[^,]\+/AdminPassword="'"$rcon_password"'"/' \
	-e 's/RCONPort=[^,]\+/RCONPort='"$rcon_port"'/' \
	-e 's/BaseCampMaxNumInGuild=[^,]\+/BaseCampMaxNumInGuild=10/' \
	-e 's/BaseCampWorkerMaxNum=[^,]\+/BaseCampWorkerMaxNum=18/' \
	"$cfg_path"

./PalServer.sh \
	-port="$game_port" \
	-players=16

if [ ! -f /tmp/stopfile ]; then
	# If there is no stopfile, wait to prevent rapid restart loop if the server
	# is failing to start.
	sleep 10
fi
