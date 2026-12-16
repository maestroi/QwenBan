#!/bin/sh
# M1: version and bad-input errors. --version prints one version line;
# --level 5 opens level 5; --level 0, --level 101 and an unknown flag
# each print one error line and exit 1, never a panic.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .

if out=$(./qwenban --version 2>&1); then rc=0; else rc=$?; fi
[ "$rc" -eq 0 ] || { echo "m1: --version exit $rc, want 0"; exit 1; }
[ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] || { echo "m1: --version not one line: $out"; exit 1; }
case "$out" in
*[0-9]*) ;;
*) echo "m1: --version prints no version: $out"; exit 1 ;;
esac

for arg in "--level 0" "--level 101" "--level abc" "--level" "--nope"; do
	if out=$(./qwenban $arg 2>&1); then rc=0; else rc=$?; fi
	[ "$rc" -eq 1 ] || { echo "m1: qwenban $arg exit $rc, want 1"; exit 1; }
	[ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] || { echo "m1: qwenban $arg not one line: $out"; exit 1; }
	case "$out" in
	*panic*) echo "m1: qwenban $arg panicked"; exit 1 ;;
	esac
	# The range class must fail on the level range, not on a terminal
	# ioctl (lead pty probe 2026-12-16: generic exit-1 hid the bug).
	case "$arg" in
	"--level 0"|"--level 101")
		case "$out" in
		*"out of range"*) ;;
		*) echo "m1: qwenban $arg: no range error: $out"; exit 1 ;;
		esac ;;
	esac
done

# --level 5 opens level 5 directly, and q leaves it cleanly.
openloop play -- ./qwenban --level 5 <<'EOF'
wait 10s Level 5/100  moves 0  pushes 0
expect ######.  #
expect arrows/WASD move  u undo  r restart  Esc list  q quit
key q
ended 10s 0
EOF

echo "m1: ok"