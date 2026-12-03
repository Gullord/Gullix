"""Exercise a Gullix Docker release through its interactive terminal."""

import errno
import fcntl
import json
import os
import pty
import select
import struct
import subprocess
import sys
import termios
import time
import uuid


def docker(*args, check=True):
    return subprocess.run(
        ["docker", *args], capture_output=True, text=True, check=check, timeout=25
    )


def smoke(image, version):
    name = f"gullix-smoke-{uuid.uuid4().hex[:10]}"
    mount = ["-v", f"{name}:/data"]
    assert docker("run", "--rm", image, "--version").stdout.strip() == version
    docker("volume", "create", name)
    master, slave = pty.openpty()
    try:
        identity = docker("run", "--rm", *mount, image, "--init", "Docker-Smoke")
        key = json.loads(identity.stdout)["publicKey"]
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 28, 112, 0, 0))
        terminal = subprocess.Popen(
            ["docker", "run", "-it", "--name", name, *mount, image],
            stdin=slave,
            stdout=slave,
            stderr=slave,
        )
        try:
            def read_screen():
                if select.select([master], [], [], 0.2)[0]:
                    try:
                        return os.read(master, 65536)
                    except OSError as error:
                        if error.errno != errno.EIO:
                            raise
                return b""

            visible = b""
            deadline = time.monotonic() + 15
            while b"GULLIX" not in visible and time.monotonic() < deadline:
                visible = (visible + read_screen())[-65536:]
                if terminal.poll() is not None:
                    break
            if b"GULLIX" not in visible:
                raise RuntimeError(f"Terminal did not render: {visible[-2000:]!r}")

            def wait_for_core(online):
                deadline = time.monotonic() + 25
                while time.monotonic() < deadline:
                    read_screen()
                    status = docker("exec", name, "gullix-tui", "--status", check=False)
                    if status.returncode == 0 and online:
                        info = json.loads(status.stdout)
                        assert info["state"] == "online" and info["publicKey"] == key
                        return
                    if status.returncode != 0 and not online:
                        return
                    if terminal.poll() is not None:
                        break
                    time.sleep(0.4)
                raise RuntimeError(f"Core did not become {'online' if online else 'offline'}")

            os.write(master, b":start\r")
            wait_for_core(online=True)
            # Enter opens the stop confirmation, and the second Enter accepts it.
            os.write(master, b":stop\r\r")
            wait_for_core(online=False)
            os.write(master, b":start\r")
            wait_for_core(online=True)
            # The attached CLI needs its PTY drained while the TUI restores the screen.
            shutdown = subprocess.Popen(
                ["docker", "stop", "--time", "10", name],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True,
            )
            deadline = time.monotonic() + 18
            while (shutdown.poll() is None or terminal.poll() is None) and time.monotonic() < deadline:
                visible = (visible + read_screen())[-65536:]
            _, errors = shutdown.communicate(timeout=3)
            if shutdown.returncode != 0:
                raise RuntimeError(f"Docker stop failed: {errors}")
            exit_code = docker("inspect", "--format", "{{.State.ExitCode}}", name).stdout.strip()
            if exit_code != "0":
                raise RuntimeError(f"TUI container exited with status {exit_code}: {visible[-3000:]!r}")
        finally:
            docker("rm", "-f", name, check=False)
            if terminal.poll() is None:
                terminal.kill()
                terminal.wait()
    finally:
        os.close(slave)
        os.close(master)
        docker("volume", "rm", name)
    print(f"Verified Gullix TUI {version}: identity, interactive core start and stop, and container shutdown")


if __name__ == "__main__":
    smoke(*sys.argv[1:])
