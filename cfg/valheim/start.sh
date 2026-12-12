#!/bin/bash
set -euo pipefail

hot_dir="$1"
rcon_password="$2"

game_port=34800
rcon_port=34111

cd "$hot_dir" || exit 1

try_update() {
	rm -rfv "$hot_dir/steamapps"

	steamcmd \
		+@sSteamCmdForcePlatformType linux \
		+force_install_dir "$hot_dir" \
		+login anonymous \
		+app_update 896660 validate \
		+quit
}

try_update || {
	echo "Steam update failed!" >&2
	sleep 10
	exit 1
}

# ---
# Below includes content from `valheim/hot/start_server.sh` (sep 9, 2026)
# ---

LD_LIBRARY_PATH=${LD_LIBRARY_PATH:-}

export templdpath=$LD_LIBRARY_PATH
export LD_LIBRARY_PATH=./linux64:$LD_LIBRARY_PATH
export SteamAppId=892970

# NOTE: Minimum password length is 5 characters & Password cant be in the server name.
# NOTE: You need to make sure the ports 2456-2458 is being forwarded to your server through your local router & firewall.
./valheim_server.x86_64 \
	-name "Palheim" \
	-port "$game_port" \
	-world "Dedicated" \
	-password "121212" \
	-savedir "$hot_dir/saves" \
	-public 0 \
	-crossplay \
	-setkey playerevents \
	&
server_pid=$!

(
	# In a subshell, wait for the stopfile, then send SIGINT to the server process.
	while [ ! -f /tmp/stopfile ]; do
		sleep 1
	done
	kill -SIGINT "$server_pid"
) &

wait "$server_pid"

export LD_LIBRARY_PATH=$templdpath

# ---
# End of reference content from `valheim/hot/start_server.sh`
# ---

if [ ! -f /tmp/stopfile ]; then
	# If there is no stopfile, wait to prevent rapid restart loop if the server
	# is failing to start.
	sleep 10
fi
