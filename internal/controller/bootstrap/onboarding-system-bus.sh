#!/bin/sh
# Run after the ordinary onboarding preflight on the authenticated Debian Node.
set -eu

get_unit() {
    # PID 1 has loaded sysinit.target before the Node can accept SSH. Query
    # through the same system bus as the installed Xray runtime provider.
    unit=$(busctl --system --timeout=5s call org.freedesktop.systemd1 \
        /org/freedesktop/systemd1 org.freedesktop.systemd1.Manager GetUnit s sysinit.target) || return 1
    [ "$unit" = 'o "/org/freedesktop/systemd1/unit/sysinit_2etarget"' ] || return 1
    printf '%s\n' "$unit"
}

if get_unit; then
    exit 0
fi

if [ "$(dpkg-query -W -f='${db:Status-Status}' dbus 2>/dev/null)" != installed ]; then
    apt-get update >&2 || exit 43
    DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends dbus >&2 || exit 44
fi
systemctl start dbus.service >&2 || exit 45
get_unit || exit 46
