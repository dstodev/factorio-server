# Config notes

## Updates

```bash
./mg.sh palworld stop -- backup

script/dev-shell.sh palworld

steamcmd \
	+@sSteamCmdForcePlatformType linux \
	+force_install_dir "$hot_dir" \
	+login anonymous \
	+app_update 2394010 validate \
	+quit

m1/py.sh -- -m cli palworld start
```
