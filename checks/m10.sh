#!/bin/sh
# M10: quitting from a level leaves the pre-launch screen (alternate
# screen exited, shell usable); resizing mid-level redraws the board
# and status in place. openloop play has no resize step, so the resize
# half drives the binary over a pty, resizing the window and checking
# the redraw bytes.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 1 <<SCRIPT || { echo "m10: openloop play failed"; exit 1; }
wait Level 1/100  moves 0  pushes 0
key q
ended 0
screen $tmp/after-quit.txt
SCRIPT
if grep -Eq 'Level 1/100|#####@####' "$tmp/after-quit.txt"; then
    echo "m10: board still on screen after quit"; cat "$tmp/after-quit.txt"; exit 1
fi
grep -q 'play-exit-0' "$tmp/after-quit.txt" || { echo "m10: shell not usable after quit"; exit 1; }
QB="$tmp/qwenban" python3 - <<'PY' || { echo "m10: resize/redraw failed"; exit 1; }
import fcntl, os, pty, select, struct, sys, termios, time
pid, fd = pty.fork()
if pid == 0:
    os.execv(os.environ["QB"], ["qwenban", "--level", "1"])
def setwinsz(rows, cols):
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", rows, cols, 0, 0))
def drain(timeout=0.6):
    out = b""; end = time.time() + timeout
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.1)
        if r:
            try: chunk = os.read(fd, 65536)
            except OSError: break
            if not chunk: break
            out += chunk; end = time.time() + 0.3
    return out
setwinsz(24, 80)
first = drain()
assert b"\x1b[?1049h" in first and b"##########" in first and b"Level 1/100  moves 0" in first, "initial draw missing"
setwinsz(16, 60)
redraw = drain()
assert b"\x1b[H" in redraw and b"##########" in redraw and b"Level 1/100  moves 0" in redraw, "resize did not redraw board+status"
os.write(fd, b"q")
quit_out = drain(1.0)
assert b"\x1b[?1049l" in quit_out and b"\x1b[?25h" in quit_out, "quit did not exit alternate screen / show cursor"
_, status = os.waitpid(pid, 0)
assert os.waitstatus_to_exitcode(status) == 0, "non-zero exit after q"
print("resize redraw and terminal restore OK")
PY
echo "m10: OK"
