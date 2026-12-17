#!/bin/sh
# s1 (M1): the game is intact: build, tests and verify pass, the
# version is the goal's 0.2.0, the headless output is unchanged (level
# 1's known solution ends solved, a push changes the board).
cd "$(dirname "$0")/.." || exit 1
status=0

go build -o qwenban . || exit 1
go test ./... >/dev/null 2>&1 || { echo "s1: go test failed"; status=1; }
./verify.sh | grep -q '^verify: OK$' || { echo "s1: verify.sh did not print verify: OK"; status=1; }
go build -o qwenban . || exit 1 # verify.sh removes the binary on the way out

v=$(./qwenban --version)
[ "$v" = "qwenban 0.2.0" ] || { echo "s1: version is $v, want qwenban 0.2.0"; status=1; }

sol=UUUUdddrUUUURdrUlULLLdR
last=$(./qwenban --headless --level 1 --moves "$sol" | tail -1)
[ "$last" = solved ] || { echo "s1: headless solution gave $last, want solved"; status=1; }
row8=$(./qwenban --headless --level 1 --moves u | sed -n 8p)
[ "$row8" = '#####@ ###' ] || { echo "s1: board after one push is $row8"; status=1; }
last=$(./qwenban --headless --level 1 --moves x | tail -1 2>/dev/null)
err=$(./qwenban --headless --level 1 --moves x 2>&1 >/dev/null)
[ -z "$last" ] && echo "$err" | grep -q 'invalid move' || { echo "s1: invalid move not reported: $err"; status=1; }

rm -f qwenban
exit $status