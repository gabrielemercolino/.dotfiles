/**
 * diagrams: serve .drawio and interactive .html diagrams written under
 * /tmp/diagrams as a local web page, and open the browser.
 */

import { spawn } from "node:child_process";
import { mkdir, readFile, readdir, unlink, writeFile } from "node:fs/promises";
import { createServer as createNetServer, connect } from "node:net";
import { fileURLToPath } from "node:url";

const DIR = "/tmp/diagrams";
const STATE = "/tmp/diagrams-pi-server.json";
const SERVER = fileURLToPath(new URL("./server.mjs", import.meta.url));

function alive(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

function listening(port, timeout = 500) {
  return new Promise((resolve) => {
    const socket = connect({ host: "127.0.0.1", port });
    const done = (value) => {
      socket.destroy();
      resolve(value);
    };
    socket.setTimeout(timeout, () => done(false));
    socket.once("connect", () => done(true));
    socket.once("error", () => done(false));
  });
}

function freePort() {
  return new Promise((resolve, reject) => {
    const server = createNetServer();
    server.once("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      server.close(() => resolve(port));
    });
  });
}

/** (pid, port) of the live server, if any. */
async function running() {
  let state;
  try {
    state = JSON.parse(await readFile(STATE, "utf8"));
    const pid = Number(state.pid);
    const port = Number(state.port);
    if (!alive(pid) || !(await listening(port))) throw new Error("stale");
    return { pid, port };
  } catch {
    return null;
  }
}

async function stop() {
  const found = await running();
  if (!found) {
    await unlink(STATE).catch(() => undefined);
    return false;
  }
  try {
    process.kill(found.pid, "SIGTERM");
  } catch {
    // already gone
  }
  await unlink(STATE).catch(() => undefined);
  return true;
}

async function start() {
  const found = await running();
  if (found) return found.port;
  await mkdir(DIR, { recursive: true });
  const port = await freePort();
  const proc = spawn(process.execPath, [SERVER, DIR, String(port)], {
    stdio: "ignore",
    detached: true,
  });
  proc.unref();
  const deadline = Date.now() + 5000;
  while (Date.now() < deadline) {
    if (proc.exitCode !== null) throw new Error(`Diagram server exited with code ${proc.exitCode}.`);
    if (await listening(port, 200)) {
      await writeFile(STATE, JSON.stringify({ pid: proc.pid, port }));
      return port;
    }
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  proc.kill();
  throw new Error("Diagram server did not start in time.");
}

function openUrl(url) {
  try {
    const opener = spawn("xdg-open", [url], { stdio: "ignore", detached: true });
    opener.on("error", () => undefined);
    opener.unref();
  } catch {
    // no browser opener available
  }
}

async function serve(file = "") {
  const port = await start();
  let page = "";
  if (file) {
    if (file.includes("/") || file === "." || file === "..")
      throw new Error(`No such diagram in ${DIR}: ${file}`);
    const files = await readdir(DIR);
    if (!files.includes(file)) throw new Error(`No such diagram in ${DIR}: ${file}`);
    page = encodeURIComponent(file);
  }
  const url = `http://127.0.0.1:${port}/` + page;
  openUrl(url);
  const files = (await readdir(DIR).catch(() => []))
    .filter((name) => /\.(html|drawio)$/.test(name))
    .sort();
  const listing = files.length ? files.join(", ") : "(no diagram files yet)";
  return `Diagrams: ${url}\nFiles in ${DIR}: ${listing}`;
}

export default function (pi) {
  pi.registerTool({
    name: "serve_diagrams",
    label: "Serve Diagrams",
    description:
      "Serve the .drawio and .html diagrams in /tmp/diagrams as a local web page and open the browser. " +
      "Pass file=<name> to open a specific diagram, or omit it for the index. Call it again after writing files.",
    parameters: {
      type: "object",
      properties: {
        file: { type: "string", description: "Optional file name inside /tmp/diagrams to open." },
      },
      required: [],
    },
    async execute(_toolCallId, params) {
      try {
        const result = await serve(params.file ?? "");
        return { content: [{ type: "text", text: result }], details: {} };
      } catch (error) {
        return { content: [{ type: "text", text: String(error?.message ?? error) }], details: {} };
      }
    },
  });

  pi.registerCommand("diagrams", {
    description: "Serve diagrams from /tmp/diagrams and open the browser; `/diagrams <file>` or `/diagrams stop`",
    handler: async (args, ctx) => {
      const argument = (args ?? "").trim();
      try {
        if (argument === "stop") {
          ctx.ui.notify((await stop()) ? "Diagram server stopped." : "No diagram server running.", "info");
          return;
        }
        ctx.ui.notify(await serve(argument), "info");
      } catch (error) {
        ctx.ui.notify(String(error?.message ?? error), "error");
      }
    },
  });

  pi.on("session_shutdown", async (event) => {
    if (event.reason === "quit") await stop();
  });
}
