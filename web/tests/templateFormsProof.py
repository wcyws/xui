"""Run the #2383 embedded Controller in a fresh directory with generated fixtures."""
import base64
import json
import os
from pathlib import Path
import secrets
import socket
import sqlite3
import subprocess
import sys
import time
import urllib.request

binary, output, playwright = (Path(arg).resolve() for arg in sys.argv[1:])
output.mkdir(mode=0o700)
with socket.socket() as listener:
    listener.bind(("127.0.0.1", 0))
    port = listener.getsockname()[1]
base = f"http://127.0.0.1:{port}"
database = output / "center.db"
env = {**os.environ, "XUI_CONTROLLER_DB_PATH": str(database),
       "XUI_CONTROLLER_SECRET_KEY": base64.b64encode(secrets.token_bytes(32)).decode(),
       "XUI_CONTROLLER_HTTP_BIND_ADDRESS": "127.0.0.1", "XUI_CONTROLLER_HTTP_PORT": str(port)}

def api(path, method="GET", data=None):
    request = urllib.request.Request(base + "/api/v1/" + path, method=method,
        data=None if data is None else json.dumps(data).encode(),
        headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(request) as response:
        return json.load(response)["data"]

def dump(name, value):
    (output / name).write_text(json.dumps(value, indent=2, ensure_ascii=False))

with (output / "controller.log").open("w") as log:
    server = subprocess.Popen([binary], cwd=output, env=env, stdout=log, stderr=log)
    try:
        for _ in range(100):
            if server.poll() is not None:
                raise RuntimeError("Controller exited")
            try:
                api("nodes")
                break
            except OSError:
                time.sleep(0.1)
        cred = api("credentials", "POST", dict(type="password", name="表单测试", username="fixture", secret=secrets.token_urlsafe()))["id"]
        fixtures = {}
        for n, key in enumerate(["river", "hill", "busy", "free", "empty"]):
            node = api("nodes", "POST", dict(alias=key, host=f"127.0.0.{120+n}", port=1, credential=cred))["ID"]
            fixtures[key] = node
            path = f"nodes/{node}/draft"
            api(path)
            if key == "empty":
                continue
            inbounds = [dict(id=f"{key}-{i}", tag=f"{key}-entry-{i}", protocol="vless",
                port=(38320 if key == "busy" else 38319+n)+i, listen="127.0.0.1",
                protocol_config={"decryption":"none"}, transport={"Kind":"raw","Raw":{}},
                security={"Kind":"none"}) for i in range(2 if key == "hill" else 1)]
            api(path, "PATCH", dict(inbounds=inbounds,
                outbounds=[dict(id="direct", tag=key+"-out", protocol="freedom", freedom={})],
                core=dict(core_type="xray", target_version="26.7.28", api_address=f"127.0.0.1:{43441 if key == 'free' else 41000+n}")))
        # Freeze an older inbound, then change only its saved source. Its former
        # port and its new live-source port must both be absent on an empty target.
        api("templates", "POST", dict(type="inbound", name="旧河岸", source_node_id=fixtures["river"], source_inbound_id="river-0"))
        path = f"nodes/{fixtures['river']}/draft"
        rows = api(path)["draft"]["document"]["inbounds"]
        rows[0].update(tag="changed-river", port=48222)
        api(path, "PATCH", {"inbounds": rows})
        # The target has a dangling dialer reference with the template's name.
        path = f"nodes/{fixtures['busy']}/draft"
        rows = api(path)["draft"]["document"]["outbounds"]
        rows[0]["sockopt"]["dialerProxy"] = "待保留"
        api(path, "PATCH", {"outbounds": rows})
        api("templates", "POST", dict(type="outbound", name="待保留", source_node_id=fixtures["hill"], source_outbound_id="direct"))
        dump("fixtures.json", fixtures)
        with sqlite3.connect(f"file:{database}?mode=ro", uri=True) as db:
            def read():
                return {k: [version, json.loads(document), applied] for k, version, document, applied
                        in db.execute("SELECT node_id,draft_version,document,last_applied_revision FROM node_drafts")}
            before = read()
            subprocess.run(["node", Path(__file__).with_suffix(".mjs").resolve(), base, output, playwright], check=True)
            after = read()
            dump("sqlite-readback.json", after)
            for width, key in [(1440, "free"), (390, "busy")]:
                node = fixtures[key]
                version, document, applied = after[node]
                old_version, old, old_applied = before[node]
                workspace = json.loads((output / f"{width}-workspace.json").read_text())
                assert workspace["target"] == node
                gated = workspace["gated"]
                added = 1 if gated else 2
                assert version == old_version + added and applied == old_applied == ""
                assert document["inbounds"][:-added] == old["inbounds"]
                expected_core = dict(old["core"])
                if gated:
                    readback = json.loads((output / f"{width}-target-get.json").read_text())
                    assert (readback["document"], readback["draft_version"]) == (document, version)
                else:
                    next_port = 42001+width
                    expected_core["api_address"] = f"127.0.0.1:{next_port + (width == 1440)}"
                    local = document["inbounds"][-1]
                    assert local["tag"] == "vless-in" and local["port"] == next_port + (width == 390)
                assert {**document, "inbounds": old["inbounds"]} == {**old, "core": expected_core}
                copied = document["inbounds"][-added]
                assert (copied["tag"], copied["port"], copied["default_outbound_id"]) == (f"copied-{width}", 42000+width, "direct")
                print(f"{width}px {key}: {workspace['observation']}；SQLite v{version}")
            for key in ["river", "hill", "empty"]:
                assert after[fixtures[key]] == before[fixtures[key]]
            assert db.execute("SELECT count(*) FROM tasks").fetchone()[0] == 0
            assert db.execute("SELECT count(*) FROM templates").fetchone()[0] == 6
        print("PASS — both embedded widths, template receipts and SQLite")
    finally:
        server.terminate()
        server.wait()
