#!/usr/bin/env bash
# OpenTerm 对此文件作了修改。
# Build, sign and launch one OpenTerm development build. The default watch mode
# rebuilds and restarts it whenever a Go file here or in ../viva changes.
set -u
cd "$(dirname "$0")/.."
. tools/dev_launch.sh
. tools/macos_dev_signing.sh

bin=${MOTTY_DEV_BIN:-$PWD/build/dev/OpenTerm}
launch_log=${MOTTY_DEV_LOG:-$PWD/build/dev/OpenTerm.log}

# Colour only a terminal: a redirected log or NO_COLOR stays plain.
use_color=0
if [ -t 1 ] && [ -z "${NO_COLOR+x}" ] && [ "${TERM:-}" != dumb ]; then
	use_color=1
fi

say() {
	local tone=$1
	shift
	local mark='==>' text="$*"
	if [ "$use_color" -eq 1 ]; then
		local prefix='' reset=$'\033[0m'
		case "$tone" in
		building) prefix=$'\033[1;34m' ;; # blue
		ok) prefix=$'\033[1;32m' ;;       # green
		wait) prefix=$'\033[1;33m' ;;     # yellow
		change) prefix=$'\033[1;36m' ;;   # cyan
		fail) prefix=$'\033[1;31m' ;;     # red
		dim) prefix=$'\033[2m' ;;         # dim
		esac
		mark="${prefix}==>${reset}"
		text="${prefix}${text}${reset}"
	fi
	printf '%s %s\n' "$mark" "$text"
}

stop() {
	dev_launch_stop
}

# Keep a compatible sibling checkout for joint development. Otherwise fetch the
# known-good revision into an ignored cache and override Viva only for this build.
prepare_viva() {
	local workspace=$1 flags=$2
	case " $flags " in
	*' -modfile='*|*' -modfile '*) return 0 ;;
	esac
	if [ "$workspace" != off ] && [ -n "$workspace" ]; then
		return 0
	fi
	local ref cache viva checkout
	ref=$(awk '$1 == "VIVA_REF:" { print $2; exit }' .github/workflows/tests.yml)
	if [[ ! $ref =~ ^[0-9a-f]{40}$ ]]; then
		say fail "cannot read the pinned Viva revision from .github/workflows/tests.yml" >&2
		return 1
	fi
	if [ -f ../viva/go.mod ] && [ -e ../viva/.git ] &&
		git -C ../viva merge-base --is-ancestor "$ref" HEAD 2>/dev/null; then
		return 0
	fi
	cache=$PWD/build/dev/deps
	viva=$cache/viva-$ref
	if [ ! -f "$viva/go.mod" ]; then
		say wait "fetching Viva ${ref:0:8} for this development build"
		mkdir -p "$cache" || return 1
		checkout=$(mktemp -d "$cache/checkout.XXXXXXXX") || return 1
		if ! (git -C "$checkout" init -q &&
			git -C "$checkout" fetch -q --depth=1 https://github.com/vivaui/viva.git "$ref" &&
			git -C "$checkout" checkout -q --detach "$ref"); then
			rm -rf -- "$checkout"
			return 1
		fi
		# Publish the finished checkout only; simultaneous runs may share it.
		if ! ln -sn "${checkout##*/}" "$viva" 2>/dev/null; then
			rm -rf -- "$checkout"
			[ -f "$viva/go.mod" ] || return 1
		fi
	fi
	say dim "using pinned Viva ${ref:0:8} without changing ../viva"
	viva_workdir=$(mktemp -d) || return 1
	local workfile=$viva_workdir/go.work
	# Run Go from the app module so its Go version still selects the toolchain.
	awk '$1 == "go" { print; exit }' go.mod >"$workfile" && [ -s "$workfile" ] || return 1
	GOWORK=off GOFLAGS= go work edit -use="$PWD" -replace="github.com/vivaui/viva=$viva" "$workfile" || return 1
	export GOWORK="$workfile"
}

build_dev() (
	local viva_workdir='' workspace flags
	trap '[ -z "$viva_workdir" ] || rm -rf -- "$viva_workdir"' EXIT
	if [ "${MOTTY_DEV_USE_LOCAL_VIVA:-0}" != 1 ]; then
		workspace=$(go env GOWORK) || return 1
		flags=$(go env GOFLAGS) || return 1
		if ! prepare_viva "$workspace" "$flags"; then
			say fail "could not prepare Viva; check network access or update ../viva to the CI revision" >&2
			return 1
		fi
	fi
	go build -tags dev -o "$bin" ./cmd/OpenTerm
)

build_sign_launch() {
	say building "building OpenTerm from $PWD"
	if ! mkdir -p "$(dirname "$bin")" "$(dirname "$launch_log")"; then
		say fail "cannot create the development output directory" >&2
		return 1
	fi
	SECONDS=0
	if ! build_dev; then {
		say fail "build failed" >&2
		return 1
	}; fi
	say ok "build finished in ${SECONDS}s"
	if ! macos_dev_signing_sign "$bin" "${MOTTY_DEV_SIGN_IDENTITY:-}"; then {
		say fail "development signing failed; the build was not launched" >&2
		return 1
	}; fi
	: >"$launch_log"
	dev_launch "$bin" "$launch_log"
	case "$DEV_LAUNCH_RESULT" in
	started)
		if [ -n "${MOTTY_DATA_DIR:-}" ]; then
			say ok "OpenTerm reported a window; pid $DEV_LAUNCH_PID (data: $MOTTY_DATA_DIR)"
		else
			say ok "OpenTerm reported a window; pid $DEV_LAUNCH_PID (data: default)"
		fi
		;;
	handoff)
		say wait "launch handed to the running copy; this development build did not start"
		say dim "quit the running copy before retrying"
		;;
	*)
		say fail "OpenTerm failed to start; see $launch_log" >&2
		return 1
		;;
	esac
}

one_shot() {
	trap 'stop; exit 0' INT TERM
	if ! build_sign_launch; then {
		return 1
	}; fi
	if [ "$DEV_LAUNCH_RESULT" = started ] && [ -n "$DEV_LAUNCH_PID" ]; then {
		local status=0 pid=$DEV_LAUNCH_PID drain=$DEV_LAUNCH_DRAIN
		wait "$pid"
		status=$?
		DEV_LAUNCH_PID=
		[ -z "$drain" ] || wait "$drain" 2>/dev/null || true
		DEV_LAUNCH_DRAIN=
		return "$status"
	}; fi
}

watch() {
	command -v fswatch >/dev/null 2>&1 || {
		say fail "watch mode needs fswatch (brew install fswatch)" >&2
		return 2
	}
	trap 'stop; exit 0' INT TERM
	build_sign_launch
	local paths=(.)
	if [ -d ../viva ]; then
		paths+=(../viva)
	fi
	say dim "watching ${paths[*]} for Go changes (Ctrl-C to stop)"
	while read -r _; do
		say change "change detected; restarting"
		stop
		build_sign_launch
	done < <(fswatch -o -l 0.3 -e '.*' -i '\.go$' -i 'go\.(mod|sum)$' "${paths[@]}")
}

case "${1:-}" in
"")
	watch
	;;
--once)
	one_shot
	;;
*)
	printf 'usage: %s [--once]\n' "$0" >&2
	exit 2
	;;
esac
