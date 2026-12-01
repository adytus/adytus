"""Runs the embedded browser gateway and page reader beside the API.

The Railway image is one service, so Camoufox's gateway and renderer share the
container and talk over loopback. Neither browser port is reachable outside
it. Without BROWSER_WORKER_TOKEN only the API starts, leaving the page reader
off.
"""

import os
import signal
import subprocess
import sys
import time

BROWSER_DIR = "/app/browser"
STOP_TIMEOUT = 15


def stop(children):
    for child in children:
        if child.poll() is None:
            child.terminate()
    deadline = time.monotonic() + STOP_TIMEOUT
    for child in children:
        try:
            child.wait(max(0, deadline - time.monotonic()))
        except subprocess.TimeoutExpired:
            child.kill()


def main():
    children = []
    stopping = False

    def handle(_signum, _frame):
        nonlocal stopping
        stopping = True
        stop(children)

    signal.signal(signal.SIGTERM, handle)
    signal.signal(signal.SIGINT, handle)

    env = os.environ.copy()
    if env.get("BROWSER_WORKER_TOKEN"):
        renderer_port = env.get("BROWSER_RENDERER_PORT", "8767")
        env.setdefault("BROWSER_RENDERER_PORT", renderer_port)
        env.setdefault("BROWSER_WORKER_HOST", "127.0.0.1")
        env.setdefault("BROWSER_RENDERER_URL", f"http://127.0.0.1:{renderer_port}")
        env.setdefault("BROWSER_EGRESS_URL", "http://127.0.0.1:8766")
        env.setdefault("BROWSER_WORKER_URL", "http://127.0.0.1:8765")
        children.append(subprocess.Popen([sys.executable, f"{BROWSER_DIR}/gateway.py"], env=env))
        children.append(subprocess.Popen([sys.executable, f"{BROWSER_DIR}/renderer.py"], env=env))

    children.append(subprocess.Popen(["/app/api"], env=env))

    while True:
        for child in children:
            code = child.poll()
            if code is not None:
                if not stopping:
                    print(f"{child.args[0]} exited with status {code}", flush=True)
                    stop(children)
                return code
        if stopping:
            return 0
        time.sleep(0.25)


if __name__ == "__main__":
    sys.exit(main())
