#!/usr/bin/env bash
# OpenTerm 对此文件作了修改。
# Checks how the development launcher classifies a child's output without
# opening a window. Run through tools/dev_script_test.sh.
set -eu
cd "$(dirname "$0")/.."
. tools/dev_launch.sh

dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

write() {
	local name=$1 body=$2
	printf '#!/usr/bin/env bash\n%s\n' "$body" >"$dir/$name"
	chmod +x "$dir/$name"
}

write started 'echo "OpenTerm: started pid=$$"; exec sleep 30'
write legacy_started 'echo "OpenTerm: started pid=$$"; exec sleep 30'
write foreign_started 'echo "OpenTerm: started pid=0"; exec sleep 30'
write handoff "echo 'OpenTerm: launch handed to the running copy; this development build did not start.' >&2; echo 'OpenTerm: secondary launch handed off' >&2"
write failed "echo boom >&2; exit 7"
write silent 'exec sleep 30'
write chatter 'while :; do echo noise; sleep 0.2; done'
write authorized 'echo "OpenTerm-dev: keychain begin"; sleep 2; echo "OpenTerm-dev: keychain end"; echo "OpenTerm: started pid=$$"; exec sleep 30'
write silent_after_keychain 'echo "OpenTerm-dev: keychain begin"; sleep 2; echo "OpenTerm-dev: keychain end"; exec sleep 30'
write failed_in_keychain 'echo "OpenTerm-dev: keychain begin"; exit 7'

expect() {
	local binary=$1 want=$2 want_rc=$3
	set +e
	dev_launch "$dir/$binary" "$dir/$binary.log" 1 >/dev/null
	local rc=$?
	set -e
	if [ "$DEV_LAUNCH_RESULT" != "$want" ] || [ "$rc" -ne "$want_rc" ]; then
		printf '%s: result=%s rc=%s, want %s/%s\n' "$binary" "$DEV_LAUNCH_RESULT" "$rc" "$want" "$want_rc" >&2
		exit 1
	fi
	case "$want" in
	started)
		if [ -z "$DEV_LAUNCH_PID" ] || [ -z "$DEV_LAUNCH_DRAIN" ]; then
			printf '%s: started without a child and output drainer\n' "$binary" >&2
			exit 1
		fi
		;;
	handoff)
		if ! grep -q "OpenTerm: secondary launch handed off" "$dir/$binary.log"; then
			printf '%s: handoff was not logged\n' "$binary" >&2
			exit 1
		fi
		;;
	failed)
		if ! grep -q "startup failed with status 7" "$dir/$binary.log"; then
			printf '%s: failure was not logged\n' "$binary" >&2
			exit 1
		fi
		;;
	timeout)
		if ! grep -q "no window after 1s" "$dir/$binary.log"; then
			printf '%s: timeout was not logged\n' "$binary" >&2
			exit 1
		fi
		;;
	esac
	dev_launch_stop
}

expect started started 0
expect legacy_started started 0
expect foreign_started timeout 1
expect handoff handoff 0
expect failed failed 1
expect silent timeout 1
expect chatter timeout 1
expect authorized started 0
expect silent_after_keychain timeout 1
expect failed_in_keychain failed 1
printf 'launcher classifications passed\n'
