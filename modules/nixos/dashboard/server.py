import json
import os
import re
import subprocess
import time
from pathlib import Path
from urllib.error import URLError
from urllib.request import Request, urlopen

import psutil
from flask import Flask, abort, jsonify, redirect, render_template, request
from mcstatus import JavaServer
from waitress import serve

settings = json.loads(Path(os.environ["DASHBOARD_CONFIG"]).read_text())
cards = settings["cards"]
widgets = {card["widget"] for card in cards}
app = Flask(__name__)
app.config["MAX_CONTENT_LENGTH"] = 1024


@app.after_request
def headers(response):
    response.headers["Cache-Control"] = "no-store"
    response.headers["Content-Security-Policy"] = (
        "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
    )
    response.headers["X-Content-Type-Options"] = "nosniff"
    return response


@app.get("/")
def home():
    return render_template("index.html", hostname=settings["hostname"], cards=cards)


def systemctl(*args):
    return subprocess.run(
        ["systemctl", "--no-ask-password", *args, "pumpkin.service"],
        capture_output=True,
        text=True,
        timeout=4,
        check=True,
    ).stdout.strip()


def minecraft_state():
    try:
        state = systemctl("show", "-p", "ActiveState", "--value")
    except (OSError, subprocess.SubprocessError):
        return {"state": "unknown"}
    if state == "active":
        try:
            status = JavaServer("127.0.0.1", 25565, timeout=1).status(tries=1)
            return {"state": "active", "players": status.players.online}
        except (OSError, ValueError, EOFError):
            # The unit may already be running while the world is loading.
            return {"state": "activating"}
    return {"state": state}


@app.get("/api/minecraft")
def minecraft():
    if "minecraft" not in widgets:
        abort(404)
    return jsonify(minecraft_state())


@app.get("/stats")
def stats():
    return render_template(
        "stats.html", hostname=settings["hostname"], pool=settings["pool"]
    )


@app.get("/admin/login")
def admin_login():
    target = request.args.get("next", "/")
    return redirect(target if target in ("/", "/stats") else "/", code=303)


def require_access():
    if not request.headers.get("Cf-Access-Jwt-Assertion"):
        abort(401)


def zfs_command(*args):
    return subprocess.run(
        args,
        capture_output=True,
        text=True,
        timeout=4,
        check=True,
        env={**os.environ, "LC_ALL": "C"},
    ).stdout


def zfs_pool():
    pool = settings["pool"]
    line = zfs_command(
        "zpool",
        "list",
        "-pH",
        "-o",
        "name,size,alloc,free,frag,cap,health,dedup",
        pool,
    ).strip()
    name, size, alloc, free, frag, cap, health, dedup = line.split("\t")
    vdevs = []
    scan = None
    errors = None
    in_config = False
    for raw in zfs_command("zpool", "status", "-p", pool).splitlines():
        if raw.startswith("  scan:"):
            scan = raw.split(":", 1)[1].strip() or None
        elif raw.startswith("errors:"):
            errors = raw.split(":", 1)[1].strip()
            in_config = False
        elif raw.strip() == "config:":
            in_config = True
        elif in_config and raw.strip():
            match = re.match(
                r"^\t( *)(\S+)\s+(\S+)\s+(\d+)\s+(\d+)\s+(\d+)", raw
            )
            if not match or raw.strip().startswith("NAME "):
                continue
            indent, device, state, read, write, cksum = match.groups()
            vdevs.append(
                {
                    "name": device,
                    "state": state,
                    "read": int(read),
                    "write": int(write),
                    "cksum": int(cksum),
                    "depth": len(indent) // 2,
                }
            )
    return {
        "name": name,
        "state": health,
        "size": int(size),
        "alloc": int(alloc),
        "free": int(free),
        "frag": int(frag),
        "cap": int(cap),
        "dedup": dedup,
        "scan": scan,
        "errors": errors,
        "vdevs": vdevs,
    }


def zfs_datasets():
    rows = []
    out = zfs_command(
        "zfs",
        "list",
        "-pH",
        "-o",
        "name,used,avail,refer,mountpoint",
        "-r",
        settings["pool"],
    )
    for line in out.splitlines():
        parts = line.split("\t")
        if len(parts) < 5 or not all(p.isdigit() for p in parts[1:4]):
            continue
        rows.append(
            {
                "name": parts[0],
                "used": int(parts[1]),
                "avail": int(parts[2]),
                "refer": int(parts[3]),
                "mountpoint": parts[4],
            }
        )
    children = dict.fromkeys((row["name"] for row in rows), 0)
    for row in rows:
        parent = row["name"].rsplit("/", 1)[0]
        if parent != row["name"] and parent in children:
            children[parent] += row["used"]
    for row in rows:
        row["owned"] = max(row["used"] - children[row["name"]], 0)
    return rows


def zfs_arc():
    stats = {}
    lines = Path("/proc/spl/kstat/zfs/arcstats").read_text().splitlines()
    for line in lines[2:]:
        parts = line.split()
        if len(parts) == 3 and parts[2].isdigit():
            stats[parts[0]] = int(parts[2])
    hits = stats.get("hits", 0)
    misses = stats.get("misses", 0)
    total = hits + misses
    return {
        "size": stats.get("size"),
        "csize": stats.get("c"),
        "min": stats.get("c_min"),
        "max": stats.get("c_max"),
        "hits": hits,
        "misses": misses,
        "hit_ratio": hits / total * 100 if total else None,
    }


@app.get("/admin/api/zfs/pool")
def zfs_pool_api():
    require_access()
    try:
        return jsonify(zfs_pool())
    except (OSError, subprocess.SubprocessError, KeyError, ValueError):
        return jsonify(error="Stato ZFS non disponibile"), 503


@app.get("/admin/api/zfs/datasets")
def zfs_datasets_api():
    require_access()
    try:
        return jsonify(zfs_datasets())
    except (OSError, subprocess.SubprocessError):
        return jsonify(error="Dataset ZFS non disponibili"), 503


@app.get("/admin/api/zfs/arc")
def zfs_arc_api():
    require_access()
    try:
        return jsonify(zfs_arc())
    except (OSError, ValueError):
        return jsonify(error="Statistiche ARC non disponibili"), 503


def require_dashboard_origin():
    # Cloudflare Access authenticates requests at the tunnel. Browser mutations
    # must also originate on this dashboard (including when reached over localhost).
    if request.headers.get("Origin") != f"https://{settings['hostname']}":
        abort(403)


@app.post("/admin/api/system/reboot")
def reboot():
    require_dashboard_origin()
    # Access authenticates this path before forwarding to the loopback origin.
    if not request.headers.get("Cf-Access-Jwt-Assertion"):
        abort(401)
    try:
        subprocess.run(
            [
                "busctl",
                "--system",
                "call",
                "org.freedesktop.login1",
                "/org/freedesktop/login1",
                "org.freedesktop.login1.Manager",
                "Reboot",
                "b",
                "false",
            ],
            check=True,
            capture_output=True,
            timeout=4,
        )
    except (OSError, subprocess.SubprocessError):
        abort(503)
    return "", 202


@app.post("/admin/api/minecraft/<action>")
def control(action):
    if "minecraft" not in widgets or action not in ("start", "stop"):
        abort(404)
    require_dashboard_origin()
    try:
        systemctl("--no-block", action)
    except (OSError, subprocess.SubprocessError):
        abort(503)
    return "", 202


@app.get("/api/jellyfin")
def jellyfin():
    if "jellyfin" not in widgets:
        abort(404)
    try:
        key = (
            (Path(os.environ["CREDENTIALS_DIRECTORY"]) / "jellyfin-key")
            .read_text()
            .strip()
        )
        req = Request("http://127.0.0.1:8096/Sessions", headers={"X-Emby-Token": key})
        with urlopen(req, timeout=2) as response:
            sessions = json.load(response)
        playing = [
            s["NowPlayingItem"]["Name"] for s in sessions if s.get("NowPlayingItem")
        ]
        return jsonify(detail=", ".join(playing) or "Nessuna riproduzione")
    except (KeyError, OSError, URLError, ValueError):
        return jsonify(detail="Riproduzione non disponibile")


@app.get("/api/details")
def details():
    result = {}
    for card in cards:
        if path := card["detailFile"]:
            try:
                result[card["id"]] = Path(path).read_text().strip()
            except OSError:
                result[card["id"]] = "Stato non disponibile"
    return jsonify(result)


@app.get("/api/system")
def metrics():
    disks = {}
    for path in ("/", "/tank"):
        try:
            disks[path] = (
                psutil.disk_usage(path).percent if os.path.ismount(path) else None
            )
        except OSError:
            disks[path] = None
    sensors = psutil.sensors_temperatures()
    temperatures = [
        sensor.current
        for name in ("coretemp", "k10temp", "cpu_thermal")
        for sensor in sensors.get(name, [])
        if sensor.current is not None
    ]
    memory = psutil.virtual_memory()
    return jsonify(
        cpu=psutil.cpu_percent(interval=0.1),
        ram=(memory.total - memory.available) / 2**30,
        temperature=max(temperatures, default=None),
        disks=disks,
        uptime=int(time.time() - psutil.boot_time()),
    )


if __name__ == "__main__":
    serve(app, host="127.0.0.1", port=settings["port"])
