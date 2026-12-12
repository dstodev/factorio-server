#!/bin/bash
set -euo pipefail

hot_dir="$1"

steam_depots=(
	896660 # Valheim Dedicated Server https://steamdb.info/app/896660/
	1007   # Steamworks SDK Redist https://steamdb.info/app/1007/
	228980 # Steamworks Common Redistributables https://steamdb.info/app/228980/
)

acquire_depots=()
for depot in "${steam_depots[@]}"; do
	acquire_depots+=(+app_update "$depot" validate)
done

retries=0
max_retries=1

while :; do
	status=0

	steamcmd \
		+@sSteamCmdForcePlatformType linux \
		+force_install_dir "$hot_dir" \
		+login anonymous \
		"${acquire_depots[@]}" \
		+quit || status=$?
	if [ "$status" -eq 0 ]; then
		break
	else
		echo "steamcmd failed with code: $status" >&2
		retries=$((retries + 1))
		if [ "$retries" -gt "$max_retries" ]; then
			echo "Reached maximum retries ($max_retries). Exiting." >&2
			exit 1
		fi
		sleep 5
	fi
done
