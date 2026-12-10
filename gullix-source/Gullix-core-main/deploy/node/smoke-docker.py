"""Exercise simultaneous Gullix TUI containers and their managed cores."""

from contextlib import contextmanager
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


def read_screen(master):
    if select.select([master], [], [], 0.2)[0]:
        try:
            return os.read(master, 65536)
        except OSError as error:
            if error.errno != errno.EIO:
                raise
    return b""


@contextmanager
def terminal(image):
    name = f"gullix-smoke-{uuid.uuid4().hex[:10]}"
    mount = ["-v", f"{name}:/data"]
    docker("volume", "create", name)
    master, slave = pty.openpty()
    try:
        identity = docker("run", "--rm", *mount, image, "--init", name)
        key = json.loads(identity.stdout)["publicKey"]
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 28, 112, 0, 0))
        process = subprocess.Popen(
            ["docker", "run", "-it", "--name", name, "-p", "127.0.0.1::5502/udp", *mount, image],
            stdin=slave,
            stdout=slave,
            stderr=slave,
        )
        try:
            visible = b""
            deadline = time.monotonic() + 15
            while b"GULLIX" not in visible and time.monotonic() < deadline:
                visible = (visible + read_screen(master))[-65536:]
                if process.poll() is not None:
                    break
            if b"GULLIX" not in visible:
                raise RuntimeError(f"Terminal did not render: {visible[-2000:]!r}")
            yield name, key, master, process
        finally:
            docker("rm", "-f", name, check=False)
            if process.poll() is None:
                process.kill()
                process.wait()
    finally:
        os.close(slave)
        os.close(master)
        docker("volume", "rm", name)


def wait_for_core(instance, online):
    name, key, master, process = instance
    deadline = time.monotonic() + 25
    while time.monotonic() < deadline:
        read_screen(master)
        status = docker("exec", name, "gullix-tui", "--status", check=False)
        if status.returncode == 0 and online:
            info = json.loads(status.stdout)
            assert info["state"] == "online" and info["publicKey"] == key
            return
        if status.returncode != 0 and not online and process.poll() is None:
            return
        if process.poll() is not None:
            break
        time.sleep(0.4)
    raise RuntimeError(f"{name} core did not become {'online' if online else 'offline'}")


def shutdown(instance):
    name, _, master, process = instance
    # Drain the attached terminal while the workbench restores the screen.
    with subprocess.Popen(
        ["docker", "stop", "--time", "10", name], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True
    ) as stop:
        visible = b""
        deadline = time.monotonic() + 18
        while (stop.poll() is None or process.poll() is None) and time.monotonic() < deadline:
            visible = (visible + read_screen(master))[-65536:]
        _, errors = stop.communicate(timeout=3)
        if stop.returncode != 0:
            raise RuntimeError(f"Docker stop failed: {errors}")
    exit_code = docker("inspect", "--format", "{{.State.ExitCode}}", name).stdout.strip()
    if exit_code != "0":
        raise RuntimeError(f"TUI container exited with status {exit_code}: {visible[-3000:]!r}")


def smoke(image, version):
    assert docker("run", "--rm", image, "--version").stdout.strip() == version
    with terminal(image) as first, terminal(image) as second:
        assert first[1] != second[1], "Containers share a device identity"
        ports = [docker("port", instance[0], "5502/udp").stdout.strip() for instance in (first, second)]
        assert all(ports) and ports[0] != ports[1], f"Expected independent UDP ports: {ports}"
        for instance in (first, second):
            os.write(instance[2], b":start\r")
            wait_for_core(instance, online=True)
        # Enter opens the stop confirmation, and the second Enter accepts it.
        os.write(first[2], b":stop\r\r")
        wait_for_core(first, online=False)
        wait_for_core(second, online=True)
        os.write(first[2], b":start\r")
        wait_for_core(first, online=True)
        shutdown(first)
        wait_for_core(second, online=True)
        shutdown(second)
    print(f"Verified Gullix TUI {version}: concurrent identities, independent UDP ports, core lifecycle, and clean shutdown")


if __name__ == "__main__":
    smoke(*sys.argv[1:])
