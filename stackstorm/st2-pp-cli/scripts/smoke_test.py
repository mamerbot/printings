#!/usr/bin/env python3
import json
import os
import signal
import subprocess
import sys
import time


ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PORT = "19101"
BASE_ENV = {
    **os.environ,
    "ST2_API_URL": f"http://127.0.0.1:{PORT}/api/v1",
    "ST2_API_KEY": "smoke-test-key",
}


def run(cmd, env=None, check=True):
    print("+", " ".join(cmd), flush=True)
    proc = subprocess.run(cmd, cwd=ROOT, env=env, text=True, capture_output=True)
    if proc.stdout:
        print(proc.stdout, end="")
    if proc.stderr:
        print(proc.stderr, end="", file=sys.stderr)
    if check and proc.returncode != 0:
        raise SystemExit(proc.returncode)
    return proc


def parse_json_output(proc):
    try:
        return json.loads(proc.stdout)
    except json.JSONDecodeError as exc:
        print(proc.stdout)
        raise SystemExit(f"expected JSON output: {exc}")


def main():
    server = subprocess.Popen([sys.executable, "scripts/mock_stackstorm_api.py", "--port", PORT], cwd=ROOT)
    try:
        time.sleep(1)
        run(["go", "test", "./..."])
        run(["go", "build", "./cmd/st2-pp-cli"])
        run(["./st2-pp-cli", "--help"], env=BASE_ENV)

        doctor = parse_json_output(run(["./st2-pp-cli", "doctor", "--json"], env=BASE_ENV))
        assert doctor["api"] == "reachable", doctor

        actions = parse_json_output(run(["./st2-pp-cli", "actions", "list", "--agent"], env=BASE_ENV))
        assert actions[0]["ref"] == "core.local", actions

        executions = parse_json_output(run(["./st2-pp-cli", "executions", "list", "--agent", "--status", "succeeded"], env=BASE_ENV))
        assert len(executions) == 1 and executions[0]["status"] == "succeeded", executions

        started = parse_json_output(run(["./st2-pp-cli", "executions", "run", "--agent", "--action", "core.local", "--param", "cmd=echo hello"], env=BASE_ENV))
        assert started["action"] == "core.local", started

        packs = parse_json_output(run(["./st2-pp-cli", "packs", "--agent"], env=BASE_ENV))
        assert packs[0]["name"] == "core", packs
    finally:
        server.send_signal(signal.SIGTERM)
        try:
            server.wait(timeout=5)
        except subprocess.TimeoutExpired:
            server.kill()


if __name__ == "__main__":
    main()