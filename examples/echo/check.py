"""Run the same A1/A2 contract against two independently built binaries (Linux)."""
import http.client
import os
from pathlib import Path
import re
import socket
import subprocess
import sys
import tempfile
import time

LISTEN = "127.0.0.1:0"


def require(condition, message):
    if not condition:
        raise AssertionError(message)


def run_check(service, once, work):
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("ECHO_SERVICE_", "ECHO_ONCE_"))}
    env["HOME"] = str(work)
    config = work / "input.yaml"

    def finished(binary, args, code, reason="", extra=None):
        result = subprocess.run([binary, *args], cwd=work, env={**env, **(extra or {})},
                                capture_output=True, text=True, timeout=8)
        output = result.stdout + result.stderr
        require(result.returncode == code and reason in output and "LISTEN " not in output,
                f"{binary.name} {args} exited {result.returncode}: {output}")
        if code:
            require("once" not in result.stdout.splitlines(), f"unexpected success: {output}")
        print(f"A2 {binary.name} {' '.join(args)} exit={code} reason={reason!r}")
        return result.stdout

    def healthy(label, args=(), extra=None):
        # Separate files avoid a pipe deadlock if the app prints additional diagnostics.
        out, err = work / "stdout", work / "stderr"
        with out.open("w") as stdout, err.open("w") as stderr:
            p = subprocess.Popen([service, *args], cwd=work, env={**env, **(extra or {})},
                                 stdout=stdout, stderr=stderr)
            try:
                deadline = time.monotonic() + 8
                while True:
                    match = re.search(r"^LISTEN 127\.0\.0\.1:(\d+)\n", out.read_text(), re.M)
                    if match:
                        break
                    if p.poll() is not None or time.monotonic() >= deadline:
                        raise AssertionError(f"{label}: {out.read_text()} {err.read_text()}")
                    time.sleep(0.02)
                addr = ("127.0.0.1", int(match[1]))
                conn = http.client.HTTPConnection(*addr, timeout=3)
                try:
                    conn.request("GET", "/healthz")
                    response = conn.getresponse()
                    body = response.read().strip()
                    require((response.status, body) == (200, b"ok"), (response.status, body))
                finally:
                    conn.close()
                p.terminate()  # SIGTERM
                code = p.wait(timeout=8)
                require(code == 0, f"{label}: exit={code} {err.read_text()}")
                with socket.socket() as probe:
                    probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
                    probe.bind(addr)
                    probe.listen()
                print(f"{label} {match[0].strip()} GET /healthz=200 ok SIGTERM=0 rebind=ok")
            finally:
                if p.poll() is None:
                    p.kill()
                    p.wait()

    healthy("A1 default")
    config.write_text(f"listen: {LISTEN}\n")
    healthy("A1 file", ["--config", config.name])
    config.write_text("listen: bad\n")
    finished(service, ["--config", config.name], 1, "listen")
    healthy("A2 env>file", ["-c", config.name], {"ECHO_SERVICE_LISTEN": LISTEN})
    config.write_text(f"listen: {LISTEN}\n")
    healthy("A1 restored", ["--config", config.name])
    invalid = {"ECHO_SERVICE_LISTEN": "bad"}
    finished(service, ["-c", config.name], 1, "listen", invalid)
    healthy("A2 flag>env", ["-c", config.name, "--listen", LISTEN], invalid)
    finished(service, ["--listen", "bad"], 1, "listen")
    with socket.socket() as occupied:
        occupied.bind(("127.0.0.1", 0))
        occupied.listen()
        finished(service, ["--listen", f"127.0.0.1:{occupied.getsockname()[1]}"], 1, "listen")

    output = finished(once, [], 0)
    require(output.splitlines() == ["once"], f"expected one execution, got {output!r}")
    print("A2 stdout=once count=1")
    finished(once, ["--fail"], 1, "task failed")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit("usage: python3 check.py /path/to/echo-service /path/to/echo-once")
    with tempfile.TemporaryDirectory() as directory:
        run_check(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve(), Path(directory))
