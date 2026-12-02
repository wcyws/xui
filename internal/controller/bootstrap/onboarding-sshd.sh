# Debian's packaged OpenSSH service. All changes are confined to a new
# drop-in. The original authenticated session and an independently armed
# systemd timer can each undo the change without authenticating again.
set -eu
umask 077
action=$1
id=$2
case "$id" in ''|*[!0-9a-f]*) exit 1;; esac
[ "${#id}" = 32 ]
dir=/etc/ssh/sshd_config.d
stage="$dir/.xui-onboard-$id"
# OpenSSH takes the first value. This product-owned name sorts before
# Debian nodes' 00-xui-admin.conf and our historical 00-xui-managed-key.conf.
policy="$dir/00-00-xui-managed-key.conf"
unit="xui-ssh-rollback-$id"

check() {
 [ "$(id -u)" = 0 ]
 [ -d "$dir" ]
 systemctl is-active --quiet ssh.service
 /usr/sbin/sshd -t
}

# Use the master service's actual socket, not a connection through a relay.
# /proc/net/tcp{,6} supplies LISTEN socket inodes; MainPID owns the listener.
listener_inode() {
 pid=$(systemctl show --property=MainPID --value ssh.service) || return 1
 case "$pid" in ''|0|*[!0-9]*) return 1;; esac
 set -- /proc/net/tcp
 if [ -r /proc/net/tcp6 ]; then set -- "$@" /proc/net/tcp6; fi
 sockets=$(awk -v port="$port_hex" '$4 == "0A" && $2 ~ (":" port "$") {print $10}' "$@") || return 1
 for fd in /proc/"$pid"/fd/*; do
  target=$(readlink "$fd") || continue
  for inode in $sockets; do
   if [ "$target" = "socket:[$inode]" ]; then printf '%s\n' "$inode"; fi
  done
 done
}

case "$action" in
check)
 check
 ;;
managed-state)
 check
 systemctl is-active --quiet xnode-agent.service
 cat /var/lib/xui/bootstrap-input.json
 ;;
policy-state)
 check
 [ ! -e "$stage" ] && [ ! -L "$stage" ] || exit 1
 [ ! -e "$policy" ] && [ ! -L "$policy" ] || exit 1
 set -- $SSH_CONNECTION
 effective=$(/usr/sbin/sshd -T -C "user=root,addr=$1,host=$1,laddr=$3,lport=$4")
 printf '%s\n' "$effective" | grep -Eq '^(passwordauthentication|kbdinteractiveauthentication) yes$'
 systemctl is-active --quiet xnode-agent.service
 systemctl is-active --quiet xray.service
 cat /var/lib/xui/bootstrap-input.json
 ;;
restrict)
 check
 [ ! -e "$policy" ]
 [ ! -L "$policy" ]
 mkdir "$stage"
 cat > "$stage/policy" <<'POLICY'
PasswordAuthentication no
KbdInteractiveAuthentication no
POLICY
 cat > "$stage/restore" <<'RESTORE'
set -eu
stage=$1
policy=$2
# Serialize with the confirming session. If it removed the staging directory
# after successful validation, the delayed timer has nothing left to undo.
[ -d "$stage" ] || exit 0
exec 9<"$stage"
flock -x 9
[ -d "$stage" ] || exit 0
if [ -e "$policy" ] || [ -L "$policy" ]; then
 [ "$policy" -ef "$stage/policy" ] || exit 1
 rm -- "$policy"
fi
/usr/sbin/sshd -t && systemctl reload ssh.service || exit 1
rm -- "$stage/policy" "$stage/restore"
rmdir "$stage"
RESTORE
 systemd-run --quiet --unit="$unit" --on-active=2min --timer-property=AccuracySec=1s /bin/sh "$stage/restore" "$stage" "$policy"
 exec 9<"$stage"
 flock -x 9
 systemctl is-active --quiet "$unit.timer"
 ln -- "$stage/policy" "$policy"
 /usr/sbin/sshd -t
 set -- $SSH_CONNECTION
 effective=$(/usr/sbin/sshd -T -C "user=root,addr=$1,host=$1,laddr=$3,lport=$4")
 printf '%s\n' "$effective" | grep -qx 'passwordauthentication no'
 printf '%s\n' "$effective" | grep -qx 'kbdinteractiveauthentication no'
 port_hex=$(printf '%04X' "$4")
 old=$(listener_inode)
 [ -n "$old" ]
 systemctl reload ssh.service
 # A HUP can return before sshd closes its old socket and binds a new one.
 # Never accept an old listener as proof. Keep the rollback timer armed.
 remaining=50
 while [ "$remaining" -gt 0 ]; do
  current=$(listener_inode) || current=
  for inode in $current; do
   if ! printf '%s\n' "$old" | grep -qxF "$inode"; then exit 0; fi
  done
  remaining=$((remaining-1))
  sleep 0.2
 done
 exit 44
 ;;
confirm)
 check
 exec 9<"$stage"
 flock -x 9
 [ "$policy" -ef "$stage/policy" ]
 systemctl is-active --quiet "$unit.timer"
 systemctl stop "$unit.timer"
 rm -- "$stage/policy" "$stage/restore"
 rmdir "$stage"
 ;;
restore)
 if [ -f "$stage/restore" ]; then
  /bin/sh "$stage/restore" "$stage" "$policy"
 elif [ -e "$stage" ] || [ -e "$policy" ] || [ -L "$policy" ]; then
  exit 1
 fi
 # A stage may have been restored by the remote timer before this call.
 check
 if systemctl is-active --quiet "$unit.timer"; then systemctl stop "$unit.timer"; fi
 ;;
*) exit 1;;
esac
