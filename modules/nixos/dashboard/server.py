import json
import os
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


@app.get("/admin/login")
def admin_login():
    return redirect("/", code=303)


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
