"""Serve draw.io and interactive HTML diagrams written under /tmp/a0lite-diagrams as a local web page."""

import json
import os
import shutil
import signal
import socket
import subprocess
import sys
import time
import urllib.parse
from pathlib import Path

from core import ui
from core.commands import command
from core.extensions import Call, after

from .tools import Result, tool

DIR = Path("/tmp/a0lite-diagrams")
STATE = Path("/tmp/a0lite-diagrams-server.json")

SERVER = r'''
import html, json, os, sys
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import quote, unquote, urlparse

directory = Path(sys.argv[1])
port = int(sys.argv[2])
viewer = "https://viewer.diagrams.net/js/viewer-static.min.js"

class Handler(SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=str(directory), **kwargs)

    def do_GET(self):
        if urlparse(self.path).path in ("/", "/index.html"):
            drawio = sorted(directory.glob("*.drawio"))
            pages = sorted(directory.glob("*.html"))
            parts = [
                "<!doctype html><meta charset='utf-8'>",
                "<title>Diagrams</title>",
                "<style>body{font-family:sans-serif;margin:1.5rem}article{margin-bottom:3rem}"
                ".mxgraph{width:100%;border:1px solid #ccc;min-height:200px}"
                "a{color:#0645ad}</style>",
                "<h1>Diagrams</h1>",
            ]
            if pages:
                parts.append("<h2>Interactive pages</h2><ul>")
                for file in pages:
                    rel = quote(file.name)
                    parts.append("<li><a href='" + rel + "'>" + html.escape(file.name) + "</a></li>")
                parts.append("</ul>")
            parts.append("<h2>Draw.io diagrams</h2>")
            if not drawio:
                parts.append("<p>No .drawio files in " + html.escape(str(directory)) + ".</p>")
            for file in drawio:
                rel = quote(file.name)
                meta = html.escape(json.dumps({"url": rel, "nav": True, "resize": True}), quote=True)
                parts.append(
                    "<article><h2><a href='" + rel + "'>" + html.escape(file.name) + "</a></h2>"
                    "<div class='mxgraph' data-mxgraph='" + meta + "'></div></article>"
                )
            if drawio:
                parts.append("<script src='" + viewer + "'></script>")
            body = "".join(parts).encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return
        return super().do_GET()

    def log_message(self, fmt, *args):
        pass

ThreadingHTTPServer(("127.0.0.1", port), Handler).serve_forever()
'''


def running() -> tuple[int, int] | None:
    """(pid, port) of the live server, if any."""
    try:
        state = json.loads(STATE.read_text())
        pid, port = int(state["pid"]), int(state["port"])
        os.kill(pid, 0)
    except (OSError, ValueError, KeyError, TypeError, json.JSONDecodeError):
        return None
    with socket.socket() as sock:
        sock.settimeout(0.5)
        if sock.connect_ex(("127.0.0.1", port)) != 0:
            return None
    return pid, port


def stop() -> bool:
    found = running()
    if not found:
        STATE.unlink(missing_ok=True)
        return False
    pid, _ = found
    try:
        os.kill(pid, signal.SIGTERM)
    except OSError:
        pass
    STATE.unlink(missing_ok=True)
    return True


def start() -> int:
    found = running()
    if found:
        return found[1]
    DIR.mkdir(parents=True, exist_ok=True)
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    python = shutil.which("python3") or sys.executable
    proc = subprocess.Popen(
        [python, "-c", SERVER, str(DIR), str(port)],
        stdin=subprocess.DEVNULL,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        start_new_session=True,
        env=os.environ | {"PYTHONUNBUFFERED": "1"},
    )
    deadline = time.monotonic() + 5
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            raise RuntimeError(f"Diagram server exited with code {proc.returncode}.")
        with socket.socket() as sock:
            sock.settimeout(0.2)
            if sock.connect_ex(("127.0.0.1", port)) == 0:
                STATE.write_text(json.dumps({"pid": proc.pid, "port": port}))
                return port
        time.sleep(0.1)
    proc.terminate()
    raise RuntimeError("Diagram server did not start in time.")


@after("extensions.commands.shutdown")
def stop_on_exit(call: Call) -> None:
    """Stop the diagram server when A0 Lite exits; on reload leave it serving."""
    if not call.args[0]:
        stop()


def open_url(url: str) -> None:
    opener = shutil.which("xdg-open")
    if not opener:
        return
    try:
        subprocess.Popen(
            [opener, url],
            stdin=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            start_new_session=True,
        )
    except OSError:
        pass


def serve(file: str = "") -> str:
    """Start the server, open the browser on the index or `file`, and describe where things are."""
    port = start()
    page = ""
    if file:
        if Path(file).name != file or not (DIR / file).is_file():
            raise ValueError(f"No such diagram in {DIR}: {file}")
        page = file
    url = f"http://127.0.0.1:{port}/" + urllib.parse.quote(page) if page else f"http://127.0.0.1:{port}/"
    open_url(url)
    files = sorted([*DIR.glob("*.html"), *DIR.glob("*.drawio")])
    listing = ", ".join(f.name for f in files) if files else "(no diagram files yet)"
    return f"Diagrams: {url}\nFiles in {DIR}: {listing}"


@tool(
    "serve_diagrams",
    "Serve the .drawio and .html diagrams in /tmp/a0lite-diagrams as a local web page and open the browser. "
    "Pass file=<name> to open a specific diagram, or omit it for the index. Call it again after writing files.",
    {
        "type": "object",
        "properties": {
            "file": {"type": "string", "description": "Optional file name inside /tmp/a0lite-diagrams to open."},
        },
        "required": [],
    },
)
async def serve_diagrams(file: str = "") -> str | Result:
    try:
        return serve(file)
    except (OSError, RuntimeError, ValueError) as error:
        return Result(str(error), False)


@command("diagrams", "Serve diagrams from /tmp/a0lite-diagrams and open the browser; `diagrams <file>` or `diagrams stop`")
def diagrams(args: str = "") -> None:
    args = args.strip()
    if args == "stop":
        ui.write("Diagram server stopped." if stop() else "No diagram server running.")
        return
    try:
        ui.write(serve(args))
    except (OSError, RuntimeError, ValueError) as error:
        ui.write(str(error))
