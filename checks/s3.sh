#!/bin/sh
# s3 (M3): solve from the CLI: the Wiki example's solution prints one
# line and replays (upper and lower case) to solved via --headless; a
# dead level prints no solution and exits 1; the solver is the
# program's own code (works with an empty PATH).
cd "$(dirname "$0")/.." || exit 1
status=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go build -o qwenban . || exit 1

printf '#####\n#@$.#\n#####\n' > "$tmp/l.xsb"
sol=$(./qwenban solve "$tmp/l.xsb")
[ "$sol" = R ] || { echo "s3: solution is $sol, want R"; status=1; }
for m in R r; do
	last=$(./qwenban --headless --file "$tmp/l.xsb" --level 1 --moves "$m" | tail -1)
	[ "$last" = solved ] || { echo "s3: replay $m gave $last, want solved"; status=1; }
done

# A level with no solution: one line, exit 1.
printf '#######\n#$@   #\n#    .#\n#     #\n#######\n' > "$tmp/dead.xsb"
out=$(./qwenban solve "$tmp/dead.xsb"; echo "exit=$?")
case "$out" in
*"no solution"*"exit=1") ;;
*) echo "s3: dead level gave: $out"; status=1 ;;
esac

# No external programs: the solver runs with an empty PATH.
out=$(env PATH= ./qwenban solve "$tmp/l.xsb"; echo "exit=$?")
[ "$out" = "R
exit=0" ] || { echo "s3: empty-PATH solve gave: $out"; status=1; }

rm -f qwenban
exit $status