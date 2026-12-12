"""Drive the actual Go TUI through its native addon using a private test profile."""
import errno
import fcntl
import json
import os
from pathlib import Path
import pty
import re
import select
import signal
import struct
import termios
import tempfile
import time


def exercise(root):
    config = root / "sidraCLI"
    config.mkdir(mode=0o700)
    providers = [{"id": name, "enabled": name == "backend"} for name in ("backend", "lrclib", "lyricsovh")]
    (config / "config.json").write_text(json.dumps({"version": 1, "lyrics": {"providers": providers}}))
    (config / "config.json").chmod(0o600)
    log = root / "calls"
    log.touch()
    pid, fd = pty.fork()
    if pid == 0:
        fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", 42, 120, 0, 0))
        os.environ.update(HOME=str(root), XDG_CONFIG_HOME=str(root), XDG_CACHE_HOME=str(root),
                          TERM="xterm-256color", SIDRACLI_TERM_PROBE="off", SIDRACLI_LANG="en",
                          SIDRACLI_BACKEND="sidra", SIDRACLI_ARTWORK="off")
        os.execvp("node", ["node", str(Path(__file__).with_suffix(".cjs")), str(log)])

    screen = bytearray()

    def pump():
        if select.select([fd], [], [], 0.05)[0]:
            try:
                screen.extend(os.read(fd, 65536))
            except OSError as e:
                if e.errno != errno.EIO:
                    raise

    def until(predicate, label):
        deadline = time.monotonic() + 8
        while not predicate():
            if time.monotonic() > deadline:
                raise AssertionError(f"Timed out waiting for {label}: {screen[-1200:]!r}, calls={log.read_text()}")
            pump()

    def key(seq):
        os.write(fd, seq)
        pump()

    def logged(op):
        return f'"op":"{op}"' in log.read_text()

    def active_since(start, verse):
        plain = re.sub(rb"\x1b\[[0-9;:]*m", b"", screen[start:])
        return ("› " + verse).encode() in plain

    reaped = False
    try:
        until(lambda: b"No Song Playing" in screen, "initial player frame")
        until(lambda: b"Morning Mix" in screen and b"Another Mix" in screen, "both library pages in sidebar")
        key(b"\x17")
        time.sleep(0.1)
        key(b"h")
        key(b"\r")
        until(lambda: b"Library Waltz" in screen, "selected playlist tracks")
        key(b"R")
        until(lambda: log.read_text().count('"op":"playlists"') >= 4, "refresh library")
        until(lambda: log.read_text().count('"op":"tracks"') >= 2, "refresh open playlist")
        key(b"g")
        time.sleep(0.10)
        key(b"/")
        time.sleep(0.10)
        key(b"waltz")
        key(b"\r")
        until(lambda: b"Terminal Waltz" in screen, "search results")
        key(b"j")
        key(b"\r")
        until(lambda: logged("play"), "play from catalog")
        assert '"value":"725"' in log.read_text()
        key(b"a")
        until(lambda: logged("playNext"), "enqueue search result")
        key(b"A")
        until(lambda: logged("playLater"), "append search result")
        key(b" ")
        until(lambda: logged("pause"), "pause")
        key(b"4")
        key(b"j")
        key(b"\r")
        until(lambda: logged("resource") and '"value":"albums/621/tracks"' in log.read_text(), "album details from search")
        for section, route in (("songs", "songs"), ("artists", "artists"), ("albums", "albums"), ("recent", "recently-added")):
            key(b":")
            key(("edit " + section).encode())
            key(b"\r")
            until(lambda: '"value":"' + route + '"' in log.read_text(), "library " + section)
        key(b"\x17")
        key(b"l")
        key(b"x")
        until(lambda: logged("remove"), "remove the highlighted queue occurrence")
        key(b"u")
        until(lambda: logged("splice"), "undo the queue removal")
        key(b"g")
        key(b"l")
        until(lambda: "銀の朝".encode() in screen, "original Apple Music lyrics")
        assert b"Amanecer de plata" not in screen and b"Gin no asa" not in screen
        key(b"t")
        until(lambda: b"Amanecer de plata" in screen, "translated verse")
        key(b"p")
        until(lambda: b"Gin no asa" in screen, "pronunciation")
        start = len(screen)
        key(b"]")
        key(b"s")
        until(lambda: active_since(start, "青い空"), "second verse after seeking forward while paused")
        key(b"g")
        key(b"l")
        key(b"[")
        key(b"s")
        until(lambda: '"op":"seek","value":0' in log.read_text(), "backward seek with lyrics closed")
        start = len(screen)
        key(b"g")
        key(b"l")
        until(lambda: active_since(start, "銀の朝"), "first verse after reopening lyrics")
        key(b"\x03")
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            pump()
            child, status = os.waitpid(pid, os.WNOHANG)
            if child:
                reaped = True
                assert os.waitstatus_to_exitcode(status) == 0, status
                break
        assert reaped, "TUI did not exit"
        assert b"\x1b[?1049l" in screen, "TUI did not restore the terminal"
    finally:
        if not reaped:
            os.kill(pid, signal.SIGKILL)
            os.waitpid(pid, 0)
        os.close(fd)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp))
    print("Terminal OK · playlists, tracks, refresh, search, play, enqueue, pause, album details, library sections, queue removal and undo, original lyrics, translation, pronunciation, quit")
