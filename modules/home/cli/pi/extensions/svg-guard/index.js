/**
 * svg-guard: keep `image/svg+xml` out of model requests.
 *
 * `show_image` (pi-data-agent) attaches whatever file it was given, SVG
 * included. Providers reject that mime type outright — DeepSeek answers
 * `400 ... You have uploaded an unsupported image` and the turn dies with an
 * empty assistant message. Rasterize every SVG image block to PNG instead, and
 * drop it with an explanation if that is not possible.
 */

const SVG_MIME = "image/svg+xml";
const MAX_SVG_BYTES = 8 * 1024 * 1024;

function headOf(base64, chars = 2048) {
  try {
    return Buffer.from(String(base64 ?? "").slice(0, chars), "base64")
      .toString("utf8")
      .trimStart()
      .toLowerCase();
  } catch {
    return "";
  }
}

/** True for an image content block whose payload is SVG, whatever its mimeType claims. */
export function isSvgImage(block) {
  if (!block || block.type !== "image" || typeof block.data !== "string") return false;
  if (block.mimeType === SVG_MIME) return true;
  if (!String(block.mimeType ?? "").startsWith("image/")) return false;
  const head = headOf(block.data);
  return head.startsWith("<svg") || (head.startsWith("<?xml") && head.includes("<svg"));
}

/** Rasterize SVG bytes to PNG bytes with rsvg-convert; undefined when it cannot. */
export async function svgToPng(svg, { signal } = {}) {
  if (svg.byteLength > MAX_SVG_BYTES) return undefined;
  const { spawn } = await import("node:child_process");
  const { mkdtemp, writeFile, readFile, rm } = await import("node:fs/promises");
  const { tmpdir } = await import("node:os");
  const { join } = await import("node:path");

  const dir = await mkdtemp(join(tmpdir(), "svg-guard-"));
  const source = join(dir, "in.svg");
  const target = join(dir, "out.png");
  try {
    await writeFile(source, svg);
    const ok = await new Promise((resolve) => {
      const child = spawn("rsvg-convert", ["-o", target, source], { stdio: "ignore" });
      const done = (value) => resolve(value);
      child.once("error", () => done(false));
      child.once("exit", (code) => done(code === 0));
      signal?.addEventListener("abort", () => child.kill(), { once: true });
    });
    if (!ok) return undefined;
    const png = await readFile(target);
    return png.byteLength > 0 ? png : undefined;
  } catch {
    return undefined;
  } finally {
    await rm(dir, { recursive: true, force: true }).catch(() => undefined);
  }
}

function failureNote(block, filePath) {
  const path = filePath ? ` ${filePath}` : "";
  return {
    type: "text",
    text:
      `[svg-guard] SVG image${path} was not sent: models do not accept image/svg+xml. ` +
      "Export a PNG instead (drawio_export with format png, or rsvg-convert -o out.png in.svg).",
  };
}

export default function (pi) {
  pi.on("tool_result", async (event) => {
    const content = event?.content;
    if (!Array.isArray(content) || !content.some(isSvgImage)) return;

    const filePath = typeof event.details?.filePath === "string" ? event.details.filePath : undefined;
    const patched = [];
    for (const block of content) {
      if (!isSvgImage(block)) {
        patched.push(block);
        continue;
      }
      const png = await svgToPng(Buffer.from(block.data, "base64"));
      patched.push(
        png
          ? { type: "image", data: png.toString("base64"), mimeType: "image/png" }
          : failureNote(block, filePath),
      );
    }
    return { content: patched };
  });
}
