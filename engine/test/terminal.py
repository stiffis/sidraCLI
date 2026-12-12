"""Drive the actual Go TUI through its native addon using a private test profile."""
import errno
import fcntl
import json
import os
from pathlib import Path
import pty
import re
import select
import shutil
import signal
import subprocess
import sys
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
        until(lambda: b"Chosen for you" in screen, "personal recommendations on Home")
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
        until(lambda: b"Dance Classics" in screen, "catalog search suggestions")
        key(b"\t")
        key(b"\r")
        until(lambda: b"Terminal Waltz" in screen, "search results")
        key(b"j")
        key(b"\r")
        until(lambda: logged("play"), "play from catalog")
        assert '"value":"725"' in log.read_text()
        key(b"g")
        key(b"a")
        until(lambda: b"Song actions" in screen, "song action menu")
        key(b"jjj")
        key(b"\r")
        until(lambda: b"Playlist name" in screen, "playlist name editor")
        key("Test Playlist 音".encode())
        key(b"\r")
        until(lambda: '"name":"Test Playlist 音"' in log.read_text(), "create playlist with selected song")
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
        key(b"/")
        key(b"Distant Waltz")
        key(b"\r")
        until(lambda: b"Distant Waltz" in screen, "find track beyond page two")
        start = len(screen)
        key(b"[")
        key(b"E")
        until(lambda: b"Track 0" in screen[start:] and logged("splice"), "show the new queue order after moving the distant selection")
        key(b"x")
        until(lambda: '"op":"remove","value":["9104"]' in log.read_text(), "remove the same distant occurrence after its move")
        key(b"u")
        until(lambda: log.read_text().count('"op":"splice"') >= 2, "undo the queue removal")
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
        key(b"\x17")
        key(b"l")
        before = log.read_text().count('"op":"seek","value":5')
        key(b"j")
        key(b"\r")
        until(lambda: log.read_text().count('"op":"seek","value":5') > before, "seek to selected verse")
        key(b":")
        key(b"set lyricslanguage=fr")
        key(b"\r")
        until(lambda: "Aube argentée".encode() in screen, "new translation on the open track")
        until(lambda: json.loads((config / "config.json").read_text()).get("lyrics", {}).get("language") == "fr", "saved translation language")
        key(b":")
        key(b"set lyricslanguage=ko")
        key(b"\r")
        until(lambda: b"Translation unavailable" in screen and b"ko" in screen, "missing translation notice")
        if "--private-bus" in sys.argv and shutil.which("playerctl"):
            def remote(*args):
                return subprocess.run(["playerctl", "--player=sidraCLI", *args], check=True,
                                      capture_output=True, text=True, timeout=5).stdout.strip()
            until(lambda: remote("metadata", "xesam:title") == "Terminal Waltz", "MPRIS metadata")
            remote("play")
            until(lambda: remote("status") == "Playing", "MPRIS play")
            remote("pause")
            until(lambda: remote("status") == "Paused", "MPRIS pause")
            remote("position", "15")
            until(lambda: '"op":"seek","value":15' in log.read_text(), "MPRIS set position")
            remote("position", "2+")
            until(lambda: '"op":"seek","value":17' in log.read_text(), "MPRIS relative seek")
            remote("volume", "0.72")
            until(lambda: abs(float(remote("volume")) - 0.72) < 0.001, "MPRIS volume")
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
    if "--private-bus" not in sys.argv:
        if shutil.which("dbus-run-session"):
            os.execvp("dbus-run-session", ["dbus-run-session", "--", sys.executable, __file__, "--private-bus"])
        os.environ["DBUS_SESSION_BUS_ADDRESS"] = "unix:path=/nonexistent/sidraCLI-test"
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp))
    print("Terminal OK · discovery, suggestions, playlists, queue search and move, lyrics language, verse seeking and playback")
    if "--private-bus" in sys.argv and shutil.which("playerctl"):
        print("MPRIS OK · playerctl metadata, play, pause, seek and volume on a private bus")
