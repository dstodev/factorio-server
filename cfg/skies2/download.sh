#!/bin/bash
set -euo pipefail

hot_dir="$1"

# https://www.curseforge.com/minecraft/modpacks/ftb-skies-2/files/all?
wget -O "$hot_dir/pack.zip" "https://www.curseforge.com/api/v1/mods/1294237/files/9141793/download"

unzip -o "$hot_dir/pack.zip" -d "$hot_dir"
rm "$hot_dir/pack.zip"

cd "$hot_dir"

chmod u+x "$hot_dir/install.sh"
"$hot_dir/install.sh"

find "$hot_dir" -type f -name 'ftb-server-installer*' -exec mv {} "$hot_dir/ftb-server-installer" \;

# https://github.com/FTBTeam/FTB-Server-Installer
chmod u+x "$hot_dir/ftb-server-installer"
./ftb-server-installer -pack '129' -dir "$hot_dir" -auto -validate

# chmod u+x "$hot_dir/startserver.sh"
