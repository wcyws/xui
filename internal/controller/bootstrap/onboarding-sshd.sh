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
policy="$dir/00-xui-managed-key.conf"
unit="xui-ssh-rollback-$id"

check() {
 [ "$(id -u)" = 0 ]
 [ -d "$dir" ]
 systemctl is-active --quiet ssh.service
 /usr/sbin/sshd -t
}

case "$action" in
check)
 check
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
 systemctl reload ssh.service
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
