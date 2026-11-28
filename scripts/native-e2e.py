"""Verify a packaged, hidden native build through MyGo's automation socket."""

import base64
import json
import os
from pathlib import Path
import socket
import sqlite3
import subprocess
import sys
import tempfile
import time


profile = Path(tempfile.mkdtemp(prefix="caret-native-e2e-", dir="/tmp"))
print(f"Test artifacts: {profile}", flush=True)
(profile / "config.json").write_text(json.dumps({"showOnStartup": False, "autostart": False}))
sock = profile / "app.sock"
env = {**os.environ, "CARET_PROFILE": str(profile), "MYGO_AUTOMATION": str(sock)}


def wait_for(check, message):
    deadline = time.monotonic() + 10
    while time.monotonic() < deadline:
        if check():
            return
        time.sleep(0.04)
    raise AssertionError(message)


with (profile / "app.log").open("w") as log:
    app = subprocess.Popen([sys.argv[1]], env=env, stdout=log, stderr=log)
    try:
        wait_for(lambda: sock.exists() or app.poll() is not None, "automation socket unavailable")
        assert app.poll() is None, "application exited; see app.log"
        with socket.socket(socket.AF_UNIX) as client:
            client.settimeout(10)
            client.connect(str(sock))
            with client.makefile("r") as responses:
                def request(method, **params):
                    client.sendall((json.dumps({"id": 1, "method": method, "params": params}) + "\n").encode())
                    response = json.loads(responses.readline())
                    assert "error" not in response, response
                    return response["result"]

                def windows():
                    return request("windows")["windows"]

                def nodes(window):
                    return request("tree", window=window)["nodes"]

                wait_for(lambda: len(windows()) == 1, "expected only the quick panel on startup")
                pane = windows()[0]
                panel_id = pane["id"]
                search = next(node for node in nodes(panel_id) if node.get("label") == "Search snippets")
                request("act", window=panel_id, id=search["id"], action="setValue", text="today")
                results = nodes(panel_id)
                (profile / "search-results.json").write_text(json.dumps(results, indent=2, ensure_ascii=False))
                assert any(n.get("label") == "today" for n in results), "example search did not render"
                assert not any(n.get("label") == "email" for n in results), "irrelevant example remains"
                insert = next(node for node in results if node.get("label") == "Insert")
                assert "disabled" not in insert.get("states", []), "search result did not become insertable"
                request("idle", window=panel_id, timeout=2000)
                request("input", window=panel_id, events=[{"type": "key", "key": "Enter"}])
                with sqlite3.connect(profile / "caret.sqlite") as db:
                    wait_for(
                        lambda: db.execute("SELECT usageCount FROM phrases WHERE phrase='today'").fetchone() == (1,),
                        "inserting the example did not count usage",
                    )

                request("idle", window=panel_id, timeout=2000)
                request("input", window=panel_id, events=[{"type": "key", "key": "Cmd+,"}])
                wait_for(lambda: len(windows()) == 2, "manager did not open")
                manager = next(w for w in windows() if w["id"] != panel_id)
                manager_id = manager["id"]
                assert not any(n.get("label") == "Start at Login" for n in nodes(manager_id)), "Manage opened directly in Settings"
                request("idle", window=manager_id, timeout=2000)
                request("input", window=manager_id, events=[{"type": "key", "key": "Cmd+,"}])
                request("idle", window=manager_id, timeout=2000)
                settings_nodes = nodes(manager_id)
                labels = {node.get("label") for node in settings_nodes}
                expected = {"All phrases", "Settings", "Appearance", "Start at Login", "Quick panel footer style"}
                assert expected <= labels, f"settings or sidebar missing: {expected - labels}"
                for window in [pane, manager]:
                    tree = request("tree", window=window["id"])
                    assert window["kind"] == "content" and not window["visible"], window
                    assert all(node["role"] != "webView" for node in tree["nodes"]), window
                    (profile / f"window-{window['id']}.json").write_text(json.dumps(tree, indent=2, ensure_ascii=False))
                    capture = request("capture", window=window["id"])
                    (profile / f"window-{window['id']}.png").write_bytes(base64.b64decode(capture["png"]))
                print("Native windows, example search, insertion counter and settings passed.")
    finally:
        if app.poll() is None:
            app.terminate()
            app.wait(timeout=10)
