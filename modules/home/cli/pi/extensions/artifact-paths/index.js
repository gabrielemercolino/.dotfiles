/**
 * artifact-paths: keep generated artifacts out of the project tree.
 *
 * pi-data-agent defaults every output to `<cwd>/.pi-data-agent/output`, which
 * litters the repository with untracked files. Rewrite `output_path` for the
 * four tools that write artifacts so they land in
 * `/tmp/pi-data-agent/<workspace>/`, unless the caller already picked a path
 * outside the workspace. Paired with PI_DATA_AGENT_ALLOWED_PATHS=/tmp, so the
 * agent's own security check accepts the rewritten path.
 */

const ARTIFACT_TOOLS = new Set([
  "visualize",
  "export_result",
  "generate_report",
  "generate_session_report",
]);

const ROOT = "/tmp/pi-data-agent";

function slug(path) {
  return String(path ?? "").replace(/[^\w.-]+/g, "-").replace(/^-+|-+$/g, "") || "workspace";
}

function extensionFor(toolName, input) {
  if (toolName === "visualize") return ".png";
  if (toolName === "generate_report") return ".md";
  if (toolName === "generate_session_report") return ".html";
  const format = String(input?.format ?? "csv").toLowerCase();
  return format === "xlsx" ? ".xlsx" : format === "json" ? ".json" : format === "parquet" ? ".parquet" : ".csv";
}

function baseNameFor(toolName, input, requested) {
  if (requested) {
    const name = requested.split(/[\\/]/).pop();
    if (name) return name;
  }
  const stamp = new Date().toISOString().replace(/[-:]/g, "").replace(/\..*$/, "");
  const prefix = toolName === "generate_session_report" ? "session" : toolName === "visualize" ? "chart" : toolName;
  return `${prefix}_${stamp}${extensionFor(toolName, input)}`;
}

/** New output_path for a tool call, or undefined when the caller's path already leaves the workspace. */
export function rewriteOutputPath(toolName, input, cwd) {
  if (!ARTIFACT_TOOLS.has(toolName)) return undefined;
  const requested = typeof input?.output_path === "string" ? input.output_path.trim() : "";
  if (requested && requested.startsWith("/") && !isInside(requested, cwd)) return undefined;
  return `${ROOT}/${slug(cwd)}/${baseNameFor(toolName, input, requested)}`;
}

function isInside(target, root) {
  if (!root) return false;
  const normalizedRoot = String(root).replace(/\/+$/, "");
  return target === normalizedRoot || target.startsWith(`${normalizedRoot}/`);
}

export default function (pi) {
  pi.on("tool_call", async (event, ctx) => {
    const toolName = event?.toolName;
    if (!ARTIFACT_TOOLS.has(toolName) || !event.input) return;
    const cwd = ctx?.cwd ?? process.cwd();
    const next = rewriteOutputPath(toolName, event.input, cwd);
    if (!next) return;
    event.input.output_path = next;
    const { mkdirSync } = await import("node:fs");
    mkdirSync(next.slice(0, next.lastIndexOf("/")), { recursive: true });
  });
}
