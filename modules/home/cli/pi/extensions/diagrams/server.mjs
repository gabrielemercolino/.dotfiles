/**
 * Static diagram server. Usage: node server.mjs <directory> <port>
 * Serves .drawio and .html files from <directory> on 127.0.0.1:<port>.
 */

import { createServer } from "node:http";
import { readFile, readdir } from "node:fs/promises";
import { extname, resolve, sep } from "node:path";

const directory = resolve(process.argv[2]);
const port = Number(process.argv[3]);
const viewer = "https://viewer.diagrams.net/js/viewer-static.min.js";

const TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".json": "application/json",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".drawio": "application/xml; charset=utf-8",
  ".xml": "application/xml; charset=utf-8",
  ".md": "text/plain; charset=utf-8",
};

const esc = (text) =>
  String(text).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);

async function names(pattern) {
  return (await readdir(directory).catch(() => []))
    .filter((name) => pattern.test(name))
    .sort();
}

async function indexPage() {
  const pages = await names(/\.html$/);
  const drawio = await names(/\.drawio$/);
  const parts = [
    "<!doctype html><meta charset='utf-8'>",
    "<title>Diagrams</title>",
    "<style>body{font-family:sans-serif;margin:1.5rem}article{margin-bottom:3rem}",
    ".mxgraph{width:100%;border:1px solid #ccc;min-height:200px}",
    "a{color:#0645ad}</style>",
    "<h1>Diagrams</h1>",
  ];
  if (pages.length) {
    parts.push("<h2>Interactive pages</h2><ul>");
    for (const name of pages) {
      const rel = encodeURIComponent(name);
      parts.push("<li><a href='" + rel + "'>" + esc(name) + "</a></li>");
    }
    parts.push("</ul>");
  }
  parts.push("<h2>Draw.io diagrams</h2>");
  if (!drawio.length) parts.push("<p>No .drawio files in " + esc(directory) + ".</p>");
  for (const name of drawio) {
    const rel = encodeURIComponent(name);
    const meta = esc(JSON.stringify({ url: rel, nav: true, resize: true }));
    parts.push(
      "<article><h2><a href='" + rel + "'>" + esc(name) + "</a></h2>" +
      "<div class='mxgraph' data-mxgraph='" + meta + "'></div></article>"
    );
  }
  if (drawio.length) parts.push("<script src='" + viewer + "'></script>");
  return parts.join("");
}

const server = createServer(async (request, response) => {
  try {
    const pathname = decodeURIComponent(new URL(request.url, "http://127.0.0.1").pathname);
    if (pathname === "/" || pathname === "/index.html") {
      const body = Buffer.from(await indexPage(), "utf8");
      response.writeHead(200, {
        "Content-Type": "text/html; charset=utf-8",
        "Content-Length": body.length,
        "Cache-Control": "no-store",
      });
      response.end(body);
      return;
    }
    const file = resolve(directory, "." + pathname);
    if (file !== directory && !file.startsWith(directory + sep)) {
      response.writeHead(403, { "Content-Type": "text/plain" });
      response.end("Forbidden");
      return;
    }
    const data = await readFile(file);
    response.writeHead(200, {
      "Content-Type": TYPES[extname(file).toLowerCase()] || "application/octet-stream",
      "Content-Length": data.length,
      "Cache-Control": "no-store",
    });
    response.end(data);
  } catch (error) {
    response.writeHead(error && error.code === "ENOENT" ? 404 : 500, { "Content-Type": "text/plain" });
    response.end(String((error && error.message) || error));
  }
});

server.listen(port, "127.0.0.1");
