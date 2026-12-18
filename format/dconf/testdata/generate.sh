#!/bin/sh
# Generate dconf test databases using the real dconf tools (dconf-cli 0.40.0,
# dconf-service and dbus-run-session for the user databases).
# Run from this directory: ./generate.sh
set -eu

dconf compile types.db keyfiles/types.d
dconf compile many.db keyfiles/many.d

# dconf compile of an empty directory writes a root "/" item whose type byte
# and value pointer (offsets 0x32-0x3b) are left uninitialized, so the output
# differs between runs. Only create it if missing to keep the test stable.
[ -e empty.db ] || dconf compile empty.db keyfiles/empty.d

# Run dconf commands against a throwaway user database through dconf-service
# on a private D-Bus session, then copy the resulting file to $1.
user_db() {
	out=$1
	shift
	tmp=$(mktemp -d)
	mkdir -m 700 "$tmp/run"
	HOME=$tmp XDG_CONFIG_HOME=$tmp/config XDG_RUNTIME_DIR=$tmp/run \
		dbus-run-session -- sh -c "$*" 2>/dev/null
	cp "$tmp/config/dconf/user" "$out"
	rm -rf "$tmp"
}

# Typical user database, includes a key that is written and then reset.
user_db user "
	dconf write /org/gnome/desktop/interface/color-scheme \"'prefer-dark'\"
	dconf write /org/gnome/desktop/interface/text-scaling-factor 1.25
	dconf write /org/gnome/shell/favorite-apps \"['a.desktop', 'b.desktop']\"
	dconf write /org/example/counter 'uint32 3'
	dconf write /org/example/removed true
	dconf reset /org/example/removed
"

# User database where everything was reset, no root item at all.
user_db user-empty "
	dconf write /org/example/key true
	dconf reset -f /
"
