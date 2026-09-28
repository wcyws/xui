"""Explicit, isolated live test. Creates exactly three TEST threads, never XUI roles.

Run with a NEW --run directory. Existing directories are refused, including failures.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess
import sqlite3
import sys
import time

from rpc import RPC, snapshot


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--run", type=Path, required=True)
    parser.add_argument("--model", required=True)
    parser.add_argument("--effort", required=True)
    args = parser.parse_args()
    root = args.run.resolve()
    root.mkdir()  # No replacement run after an uncertain creation.
    db = root / "mail.sqlite3"
    contract = root / "contract.md"
    contract.write_text("独立 role-mailbox 测试。只写本目录；禁止 XUI 读写/角色派发。A 使用裁决值，B 不启动。\n")
    log = {"run": str(root), "threads": {}, "steps": []}

    def save():
        (root / "results.json").write_text(json.dumps(log, ensure_ascii=False, indent=2))

    # Operator client outside any managed Codex session; keep HOME/config/auth intact.
    operator_env = os.environ.copy()
    operator_env.pop("CODEX_THREAD_ID", None)
    cli = [sys.executable, str(Path(__file__).with_name("mailbox.py")), "--db", str(db)]

    def command(*params, allow_unverified=False):
        result = subprocess.run(cli + list(params), env=operator_env, text=True, capture_output=True)
        try:
            value = json.loads(result.stdout)
        except json.JSONDecodeError:
            raise RuntimeError(result.stdout + result.stderr)
        unverified = (allow_unverified and params and params[0] == "create" and result.returncode == 2
                      and value.get("stage") == "turn_started_unverified"
                      and value.get("thread_id") and value.get("turn_id"))
        if result.returncode and not unverified:
            raise RuntimeError(result.stdout + result.stderr)
        log["steps"].append({"command": list(params), "result": value, "exit_code": result.returncode})
        save()
        print(json.dumps({"command": params[0], "ok": not result.returncode,
                          "unverified": bool(unverified)}, ensure_ascii=False), flush=True)
        return value

    def wait_turn(thread_id):
        deadline = time.monotonic() + 120
        while time.monotonic() < deadline:
            with RPC() as rpc:
                info = snapshot(rpc, thread_id)
            if info["turn"] and info["turn"]["status"] != "inProgress":
                assert info["turn"]["status"] == "completed", info
                return info
            time.sleep(1)
        raise TimeoutError("TEST turn still pending; do not recreate")

    command("init")
    specs = (
        ("supervisor", "TEST-S", "Supervisor", None, "测试全局管理"),
        ("pm", "TEST-P", "PM", "TEST-S", "完成 A，B 暂不开始"),
        # The successor is a separate TEST Supervisor thread used only for takeover.
        ("successor", "TEST-S", "Supervisor", None, "测试接班管理"),
    )
    for name, role, kind, parent, goal in specs:
        cwd = root / name
        cwd.mkdir()
        log["creating"] = name
        save()
        request = {
            "role": role, "kind": kind, "goal": goal, "contract": str(contract),
            "create": {"cwd": str(cwd), "model": args.model,
                        "config": {"model_reasoning_effort": args.effort},
                        "approvalPolicy": "never", "sandbox": "danger-full-access"},
            "start": {"model": args.model, "effort": args.effort, "approvalPolicy": "never",
                       "sandboxPolicy": {"type": "dangerFullAccess"},
                       "input": [{"type": "text", "text":
                                  "这是独立 role-mailbox 测试 fixture，不是 XUI 工作。不要派角色、读写项目或调用工具，只回复 TEST READY 并结束。"}]},
        }
        if parent:
            request["parent"] = parent
        if name == "successor":
            request = {key: request[key] for key in ("role", "create", "start")}
        request_path = root / f"{name}-create.json"
        result_path = root / f"{name}-created.json"
        request_path.write_text(json.dumps(request, ensure_ascii=False, indent=2))
        created = command("create", *(["--successor"] if name == "successor" else []),
                          "--file", str(request_path), "--result", str(result_path),
                          allow_unverified=True)
        assert created["role"] == role and created["thread_id"] and created["turn_id"]
        assert created["stage"] in ("turn_started", "turn_started_unverified")
        actual = created["actual"]
        assert (actual["cwd"], actual["model"], actual["effort"], actual["approvalPolicy"],
                actual["sandbox"]["type"]) == (str(cwd), args.model, args.effort,
                                                  "never", "dangerFullAccess")
        tid = created["thread_id"]
        log["threads"][name] = {"id": tid, "cwd": str(cwd), "model": actual["model"],
                                 "effort": actual["effort"], "initial_turn": created["turn_id"],
                                 "role": role, "creation_result": str(result_path),
                                 "rollout_exists_at_create": created.get("rollout_exists")}
        save()
    log.pop("creating")
    for name, thread in log["threads"].items():
        log["threads"][name]["initial_result"] = wait_turn(thread["id"])
        created = json.loads(Path(thread["creation_result"]).read_text())
        assert Path(created["rollout_path"]).is_file(), created
        # A fresh connection must be able to restore the original persisted thread.
        with RPC() as rpc:
            rpc.call("thread/resume", {"threadId": thread["id"], "excludeTurns": True})
            assert rpc.call("thread/read", {"threadId": thread["id"], "includeTurns": False})["thread"]["id"] == thread["id"]
            rpc.call("thread/name/set", {"threadId": thread["id"], "name": "TEST role-mailbox " + name})
        thread["resume_after_first_turn"] = True
        save()
    manager = log["threads"]["supervisor"]["id"]
    pm = log["threads"]["pm"]["id"]
    successor = log["threads"]["successor"]["id"]
    first = root / "first.txt"
    first.write_text("独立通信测试，只允许本测试目录。先调用本消息给出的 ack handled 命令；再用 report status 记录 A 正在准备、B 尚未开始。"
                     "接着执行 sleep 20 保持本轮运行，供管理者发临时指令。之后报告 blocked：A 缺少测试值，B 未启动；结束本轮等待裁决，不报 delivered。不要派下级或读写 XUI。")
    sent = command("send", "--from", "TEST-S", "--to", "TEST-P", "--id", "start-A", "--file", str(first), "--model", args.model, "--effort", args.effort)
    assert sent["method"] == "turn/start" and sent["thread_id"] == pm
    deadline = time.monotonic() + 90
    while time.monotonic() < deadline:
        # Test harness waits for an actual role-produced receipt, not a mocked one.
        with sqlite3.connect(db) as conn:
            receipt = conn.execute("SELECT receipt FROM instructions WHERE id='start-A'").fetchone()[0]
        if receipt:
            break
        time.sleep(0.5)
    assert receipt == "handled"
    assert command("wait", "--role", "TEST-S", "--seconds", "0.5")["timed_out"]
    priority = root / "priority.txt"
    priority.write_text("优先完成 A，B 暂不开始。请明确回执：A 正在准备，B 尚未启动，已调整安排。"
                        "本条没有提供缺少的测试值；仍按原任务报告 blocked 并结束本轮等待裁决，不启动 B、不交付。")
    steered = command("send", "--from", "TEST-S", "--to", "TEST-P", "--id", "priority-A", "--file", str(priority))
    assert steered["method"] == "turn/steer" and steered["turn_id"] == sent["turn_id"]
    attention = command("wait", "--role", "TEST-S", "--seconds", "90")
    assert not attention["timed_out"] and attention["messages"][0]["kind"] == "blocked"
    blocked = attention["messages"][0]
    log["blocked_turn"] = wait_turn(pm)
    status = command("status", "--role", "TEST-P", "--viewer", "TEST-S", "--live")
    assert status["role"]["state"] == "blocked" and status["live"]["turn"]["status"] == "completed"
    # Every CLI invocation above has exited. Reconnect to the same durable mailbox.
    before = command("inbox", "--role", "TEST-S")
    assert any(m["id"] == blocked["id"] for m in before)
    outbox = command("outbox", "--role", "TEST-S")
    assert all(m["receipt"] == "handled" for m in outbox)
    # The public successor mode leaves the original binding intact until takeover.
    assert command("status", "--role", "TEST-S", "--viewer", "TEST-S")["role"]["thread_id"] == manager
    command("takeover", "--role", "TEST-S", "--thread", successor)
    assert command("status", "--role", "TEST-S", "--viewer", "TEST-S")["role"]["thread_id"] == successor
    assert command("status", "--role", "TEST-P", "--viewer", "TEST-S")["role"]["thread_id"] == pm
    log["successor_public_cli_only"] = True
    after = command("inbox", "--role", "TEST-S")
    assert before == after
    for message in after:
        command("handle", "--role", "TEST-S", "--message", str(message["id"]), "--note", "新管理者已接手；测试值定为 7")
    result_file = root / "pm" / "result.json"
    finish = root / "finish.txt"
    finish.write_text(f"裁决定为测试值 7。先回执 handled，然后在 {result_file} 写入 JSON {{\"A\":7,\"B\":\"not_started\"}}。"
                      "读取文件核实，再 report delivered，phase ready，summary A 已完成、B 未启动，--evidence 引用该文件。结束本轮，不自行验收。")
    resumed = command("send", "--from", "TEST-S", "--to", "TEST-P", "--id", "resolve-A", "--file", str(finish))
    assert resumed["method"] == "turn/start" and resumed["thread_id"] == pm and resumed["turn_id"] != sent["turn_id"]
    delivery = command("wait", "--role", "TEST-S", "--seconds", "90")["messages"][0]
    assert delivery["kind"] == "delivered"
    log["delivered_turn"] = wait_turn(pm)
    assert json.loads(result_file.read_text()) == {"A": 7, "B": "not_started"}
    assert command("status", "--role", "TEST-P", "--viewer", "TEST-S")["role"]["state"] == "delivered"
    review = root / "review.md"
    review.write_text("测试管理客户端实际读取 result.json，核 A=7、B=not_started；两个指令回执分别对应原 ID，PM threadId 未变。验收通过。\n")
    accepted = command("accept", "--from", "TEST-S", "--role", "TEST-P", "--delivery", str(delivery["id"]), "--evidence", str(review))
    assert accepted["state"] == "accepted"
    repeated = command("send", "--from", "TEST-S", "--to", "TEST-P", "--id", "resolve-A", "--file", str(finish))
    assert repeated["turn_id"] == resumed["turn_id"]
    with RPC() as rpc:
        assert snapshot(rpc, pm)["turn"]["id"] == resumed["turn_id"]
        for name in ("supervisor", "successor"):
            thread = log["threads"][name]
            assert snapshot(rpc, thread["id"])["turn"]["id"] == thread["initial_turn"]
        log["parents_not_awakened"] = True
        for thread in log["threads"].values():
            listing = rpc.call("thread/list", {"cwd": thread["cwd"], "sourceKinds": ["appServer", "vscode", "cli", "exec"], "limit": 100})
            assert [t["id"] for t in listing["data"]] == [thread["id"]]
            rpc.call("thread/archive", {"threadId": thread["id"]})
            listing = rpc.call("thread/list", {"cwd": thread["cwd"], "sourceKinds": ["appServer", "vscode", "cli", "exec"], "archived": True, "limit": 100})
            assert [t["id"] for t in listing["data"]] == [thread["id"]]
    # Fault injection changes only the TEST mailbox, then reads the real original input.
    with sqlite3.connect(db) as conn:
        conn.execute("UPDATE instructions SET transport='unknown',turn_id=NULL,error='TEST: simulated lost reply' WHERE id='resolve-A'")
    reconciled = command("reconcile", "--id", "resolve-A")
    assert reconciled["transport"] == "accepted" and reconciled["turn_id"] == resumed["turn_id"]
    log["passed"] = True
    log["test_threads_archived"] = True
    save()
    print(json.dumps({"passed": True, "evidence": str(root / "results.json")}), flush=True)


if __name__ == "__main__":
    main()
